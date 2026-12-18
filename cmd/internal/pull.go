package internal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/phrase/phrase-cli/cmd/internal/paths"
	"github.com/phrase/phrase-cli/cmd/internal/placeholders"
	"github.com/phrase/phrase-cli/cmd/internal/print"
	"github.com/phrase/phrase-cli/cmd/internal/shared"

	"github.com/antihax/optional"
	"github.com/phrase/phrase-go/v4"
	"golang.org/x/sync/errgroup"
)

// idleTimeout aborts a pull when no download has finished for this long. It is not a limit on the total
// duration, so pulls of thousands of files may take as long as they keep making progress.
var idleTimeout = 30 * time.Minute

const (
	asyncWaitTime   = 5 * time.Second
	asyncRetryCount = 360 // 30 minutes
)

// defaultParallelDownloads matches the Phrase API's default global concurrency limit.
// Override per run with --concurrency (e.g. when a higher limit is set for the account).
const defaultParallelDownloads = 8

func parallelDownloadLimit(concurrency int) int {
	if concurrency <= 0 {
		return defaultParallelDownloads
	}
	return concurrency
}

var (
	Config         *phrase.Config
	errNotModified = errors.New("not modified")
)

type PullCommand struct {
	phrase.Config
	Branch             string
	UseLocalBranchName bool
	Async              bool
	Cache              bool
	Parallel           bool
	Concurrency        int
}

var Auth context.Context

func (cmd *PullCommand) Run(config *phrase.Config) error {
	Config = config

	if Config.Debug {
		// suppresses content output
		Config.Debug = false
		Debug = true
	}
	client := newClient()

	targets, err := TargetsFromConfig(*Config)
	if err != nil {
		return err
	}

	branchName, err := usedBranchName(cmd.UseLocalBranchName, cmd.Branch)
	if err != nil {
		return err
	}
	cmd.Branch = branchName

	localesCache, err := GetLocalesCache(client, targets, cmd.Branch)
	if err != nil {
		return err
	}

	for _, target := range targets {
		if cmd.Branch != "" {
			if target.Params == nil {
				target.Params = &PullParams{}
			}
			target.Params.Branch = optional.NewString(cmd.Branch)
		}

		val, ok := localesCache[LocalesCacheKey{target.ProjectID, target.GetBranch()}]
		if !ok || len(val) == 0 {
			if cmd.Branch != "" {
				return fmt.Errorf("Branch '%s' does not exist in project '%s'", cmd.Branch, target.ProjectID)
			}
			return fmt.Errorf("Could not find any locales for project %q", target.ProjectID)
		}
		target.RemoteLocales = val

		if err := target.expandWildcardTags(client); err != nil {
			return err
		}
	}

	var cache *DownloadCache
	if cmd.Cache {
		if cmd.Async {
			print.Warn("--cache is not supported with --async, ignoring cache")
		} else {
			cache = LoadDownloadCache()
			defer func() {
				if err := cache.Save(); err != nil {
					print.Warn("Failed to save download cache: %s. Check directory permissions.", err)
				}
			}()
		}
	}

	if cmd.Concurrency < 0 {
		return fmt.Errorf("--concurrency must be a positive number, got %d", cmd.Concurrency)
	}
	if cmd.Parallel && cmd.Async {
		print.Warn("--parallel is not supported with --async, ignoring parallel")
	}
	for _, target := range targets {
		var err error
		if cmd.Parallel && !cmd.Async {
			err = target.PullParallel(client, cache, cmd.Concurrency)
		} else {
			err = target.Pull(client, cmd.Async, cache)
		}
		if err != nil {
			return err
		}
	}

	return nil
}

func newClient() *phrase.APIClient {
	platformAuth, err := shared.PlatformContext(Config.Credentials.Host, Config.Credentials.Token)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if platformAuth != nil {
		Auth = platformAuth
	} else {
		Auth = context.WithValue(context.Background(), phrase.ContextAPIKey, phrase.APIKey{
			Key:    Config.Credentials.Token,
			Prefix: "token",
		})
	}

	cfg := phrase.NewConfiguration()
	cfg.SetUserAgent(Config.UserAgent)
	if Config.Credentials.Host != "" {
		cfg.BasePath = Config.Credentials.Host
	}
	cfg.HTTPClient = &http.Client{Transport: rateLimitTransport{http.DefaultTransport}}
	return phrase.NewAPIClient(cfg)
}

type PullParams struct {
	phrase.LocaleDownloadOpts `json:",squash" mapstructure:",squash"`
	LocaleID                  string `json:"locale_id"`
}

func (target *Target) Pull(client *phrase.APIClient, async bool, cache *DownloadCache) error {
	if err := target.CheckPreconditions(); err != nil {
		return err
	}

	localeFiles, err := target.LocaleFiles()
	if err != nil {
		return err
	}

	lastProgress := time.Now()
	for _, localeFile := range localeFiles {
		if time.Since(lastProgress) >= idleTimeout {
			return fmt.Errorf("no download finished within %s", idleTimeout)
		}

		err := createFile(localeFile.Path)
		if err != nil {
			return err
		}

		err = target.DownloadAndWriteToFile(client, localeFile, async, cache)
		if errors.Is(err, errNotModified) {
			print.Success("Not modified %s", localeFile.RelPath())
		} else if err != nil {
			if openapiError, ok := err.(phrase.GenericOpenAPIError); ok {
				print.Warn("API response: %s", openapiError.Body())
			}
			return fmt.Errorf("%s for %s", err, localeFile.Path)
		} else {
			print.Success("Downloaded %s to %s", localeFile.Message(), localeFile.RelPath())
		}
		debugFprintln(strings.Repeat("-", 10))
		lastProgress = time.Now()
	}

	return nil
}

// printMu keeps the output of concurrent workers from interleaving.
var printMu sync.Mutex

type downloadResult struct {
	message     string
	path        string
	errMsg      string
	notModified bool
}

func (r downloadResult) print() {
	printMu.Lock()
	defer printMu.Unlock()
	switch {
	case r.notModified && r.path != "":
		print.Success("Not modified %s", r.path)
	case r.path != "":
		print.Success("Downloaded %s to %s", r.message, r.path)
	case r.errMsg != "":
		print.Failure("Failed %s", r.errMsg)
	}
}

func (target *Target) DownloadAndWriteToFile(client *phrase.APIClient, localeFile *LocaleFile, async bool, cache *DownloadCache) error {
	localVarOptionals, err := target.buildDownloadOpts(localeFile)
	if err != nil {
		return err
	}

	debugFprintln("Target file pattern:", target.File)
	debugFprintln("Actual file path", localeFile.Path)
	debugFprintln("LocaleID", localeFile.ID)
	debugFprintln("ProjectID", target.ProjectID)
	debugFprintln("FileFormat", localVarOptionals.FileFormat)
	debugFprintln("ConvertEmoji", localVarOptionals.ConvertEmoji)
	debugFprintln("IncludeEmptyTranslations", localVarOptionals.IncludeEmptyTranslations)
	debugFprintln("KeepNotranslateTags", localVarOptionals.KeepNotranslateTags)
	debugFprintln("Tags", localVarOptionals.Tags)
	debugFprintln("Branch", localVarOptionals.Branch)
	debugFprintln("FormatOptions", localVarOptionals.FormatOptions)
	debugFprintln("TranslationKeyPrefix", localVarOptionals.TranslationKeyPrefix)

	if async {
		return target.downloadAsynchronously(client, localeFile, localVarOptionals)
	}
	return target.downloadSynchronously(client, localeFile, localVarOptionals, cache)
}

func (target *Target) PullParallel(client *phrase.APIClient, cache *DownloadCache, concurrency int) error {
	if err := target.CheckPreconditions(); err != nil {
		return err
	}

	localeFiles, err := target.LocaleFiles()
	if err != nil {
		return err
	}

	// Ensure all destination files/dirs exist before parallel downloads
	for _, lf := range localeFiles {
		if err := createFile(lf.Path); err != nil {
			return err
		}
	}

	results := make([]downloadResult, len(localeFiles))

	timeout := idleTimeout
	// unix nanoseconds of the last finished download, see idleTimeout
	var lastProgress atomic.Int64
	lastProgress.Store(time.Now().UnixNano())

	parent, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)
	g, ctx := errgroup.WithContext(parent)
	g.SetLimit(parallelDownloadLimit(concurrency))

	// stops starting new downloads once none has finished for idleTimeout
	go func() {
		ticker := time.NewTicker(max(timeout/10, time.Millisecond))
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if time.Since(time.Unix(0, lastProgress.Load())) >= timeout {
					cancel(fmt.Errorf("no download finished within %s", timeout))
					return
				}
			}
		}
	}()

	for i, lf := range localeFiles {
		g.Go(func() error {
			if ctx.Err() != nil {
				return context.Cause(ctx)
			}
			// report each file as soon as it is done, so long runs show progress
			defer func() { results[i].print() }()
			defer func() { lastProgress.Store(time.Now().UnixNano()) }()

			opts, err := target.buildDownloadOpts(lf)
			if err != nil {
				err = fmt.Errorf("%s for %s", err, lf.Path)
				results[i] = downloadResult{errMsg: err.Error()}
				return err
			}

			var cacheKey string
			if cache != nil {
				cacheKey = CacheKey(target.ProjectID, lf.ID, opts)
				applyCacheHeaders(cache, cacheKey, &opts)
			}

			file, response, dlErr := downloadLocale(client, target.ProjectID, lf.ID, &opts)

			if response != nil && response.StatusCode == 304 {
				debugFprintln("Not modified (304), skipping", lf.Path)
				results[i] = downloadResult{message: lf.Message(), path: lf.RelPath(), notModified: true}
				return nil
			}

			if dlErr != nil {
				if openapiError, ok := dlErr.(phrase.GenericOpenAPIError); ok {
					print.Warn("API response: %s", openapiError.Body())
				}
				dlErr = fmt.Errorf("%s for %s", dlErr, lf.Path)
				results[i] = downloadResult{errMsg: dlErr.Error()}
				return dlErr
			}

			if err := copyToDestination(file, lf.Path); err != nil {
				err = fmt.Errorf("%s for %s", err, lf.Path)
				results[i] = downloadResult{errMsg: err.Error()}
				return err
			}

			if cache != nil {
				updateCache(cache, cacheKey, response)
			}

			results[i] = downloadResult{
				message: lf.Message(),
				path:    lf.RelPath(),
			}
			return nil
		})
	}

	return g.Wait()
}

// downloadLocale calls the locale download endpoint and retries transport
// errors, e.g. an HTTP/2 stream reset by an intermediary while reading the
// body, and gateway errors (502, 503, 504). Other API errors, including 304
// and rate limiting, are returned to the caller unchanged.
func downloadLocale(client *phrase.APIClient, projectID string, localeID string, opts *phrase.LocaleDownloadOpts) (*os.File, *phrase.APIResponse, error) {
	var file *os.File
	var response *phrase.APIResponse
	err := retryTransient(func() (bool, error) {
		var err error
		file, response, err = client.LocalesApi.LocaleDownload(Auth, projectID, localeID, opts)
		var apiErr phrase.GenericOpenAPIError
		if errors.As(err, &apiErr) {
			return response != nil && isGatewayError(response.StatusCode), err
		}
		return true, err
	})
	return file, response, err
}

// buildDownloadOpts prepares the LocaleDownloadOpts for a locale file download.
func (target *Target) buildDownloadOpts(localeFile *LocaleFile) (phrase.LocaleDownloadOpts, error) {
	opts := phrase.LocaleDownloadOpts{}

	if target.Params != nil {
		opts = target.Params.LocaleDownloadOpts
		translationKeyPrefix, err := placeholders.ResolveTranslationKeyPrefix(target.Params.TranslationKeyPrefix, localeFile.Path)
		if err != nil {
			return opts, err
		}
		opts.TranslationKeyPrefix = translationKeyPrefix
	}

	if opts.FileFormat.Value() == "" {
		opts.FileFormat = optional.NewString(localeFile.FileFormat)
	}

	if localeFile.Tag != "" {
		opts.Tags = optional.NewString(localeFile.Tag)
		opts.Tag = optional.EmptyString()
	}

	return opts, nil
}

func (target *Target) downloadAsynchronously(client *phrase.APIClient, localeFile *LocaleFile, downloadOpts phrase.LocaleDownloadOpts) error {
	localeDownloadCreateParams := asyncDownloadParams(downloadOpts)

	localVarOptionals := phrase.LocaleDownloadCreateOpts{}
	debugFprintln("Initiating async download...")
	asyncDownload, _, err := client.LocaleDownloadsApi.LocaleDownloadCreate(Auth, target.ProjectID, localeFile.ID, localeDownloadCreateParams, &localVarOptionals)
	if err != nil {
		return err
	}

	for i := 0; asyncDownload.Status == "processing" && i <= asyncRetryCount; i++ {
		debugFprintln("Waiting for the files to be exported...")
		time.Sleep(asyncWaitTime)
		debugFprintln("Checking if the download is ready...")
		localVarOptionals := phrase.LocaleDownloadShowOpts{}
		asyncDownload, _, err = client.LocaleDownloadsApi.LocaleDownloadShow(Auth, target.ProjectID, localeFile.ID, asyncDownload.Id, &localVarOptionals)
		if err != nil {
			return err
		}
	}
	if asyncDownload.Status == "processing" {
		return fmt.Errorf("download is taking too long")
	}
	if asyncDownload.Status == "completed" {
		return downloadExportedLocale(asyncDownload.Result.Url, localeFile.Path)
	}
	return fmt.Errorf("download failed: %s", asyncDownload.Error)
}

func applyCacheHeaders(cache *DownloadCache, cacheKey string, opts *phrase.LocaleDownloadOpts) {
	if entry, ok := cache.Get(cacheKey); ok {
		debugFprintln("Cache hit for", cacheKey, "- sending conditional request")
		if entry.ETag != "" {
			opts.IfNoneMatch = optional.NewString(entry.ETag)
		}
		if entry.LastModified != "" {
			opts.IfModifiedSince = optional.NewString(entry.LastModified)
		}
	} else {
		debugFprintln("Cache miss for", cacheKey)
	}
}

func updateCache(cache *DownloadCache, cacheKey string, response *phrase.APIResponse) {
	if response == nil {
		return
	}
	etag, lastMod := response.Header.Get("ETag"), response.Header.Get("Last-Modified")
	if etag != "" || lastMod != "" {
		cache.Set(cacheKey, CacheEntry{ETag: etag, LastModified: lastMod})
	}
}

func (target *Target) downloadSynchronously(client *phrase.APIClient, localeFile *LocaleFile, downloadOpts phrase.LocaleDownloadOpts, cache *DownloadCache) error {
	var cacheKey string
	if cache != nil {
		cacheKey = CacheKey(target.ProjectID, localeFile.ID, downloadOpts)
		applyCacheHeaders(cache, cacheKey, &downloadOpts)
	}

	file, response, err := downloadLocale(client, target.ProjectID, localeFile.ID, &downloadOpts)
	if err != nil {
		if response != nil && response.StatusCode == 304 {
			debugFprintln("Not modified (304), skipping", localeFile.Path)
			return errNotModified
		}
		return err
	}

	if err := copyToDestination(file, localeFile.Path); err != nil {
		return err
	}

	if cache != nil {
		updateCache(cache, cacheKey, response)
	}

	return nil
}

func copyToDestination(file *os.File, path string) error {
	destFile, err := os.Create(path)
	if err != nil {
		return err
	}
	defer destFile.Close()

	// The API returns a 200 with an empty body when a filter (e.g. --tags)
	// matches no translations; decode() then leaves file nil with no error.
	// That's a valid empty export, not a failed download, so write an empty
	// file rather than treating it as an error.
	if file == nil {
		return nil
	}
	defer file.Close()
	_, err = io.Copy(destFile, file)
	return err
}

func downloadExportedLocale(url string, localName string) error {
	debugFprintln("Downloading file from ", url)
	request, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	bearer := Config.Credentials.Token
	if jwt, ok := Auth.Value(phrase.ContextAccessToken).(string); ok {
		bearer = jwt
	}
	request.Header.Set("Authorization", "Bearer "+bearer)
	return retryTransient(func() (bool, error) {
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			return true, err
		}
		defer response.Body.Close()
		if response.StatusCode >= 300 {
			return isGatewayError(response.StatusCode), fmt.Errorf("downloading exported file failed: %s", response.Status)
		}
		// Read the whole body first so a failed attempt never leaves a partial file.
		data, err := io.ReadAll(response.Body)
		if err != nil {
			return true, err
		}
		return false, os.WriteFile(localName, data, 0o666)
	})
}

// asyncDownloadParams converts the optional parameters from the Pull command into a LocaleDownloadCreateParameters struct.
// It uses reflection to match the fields of the optional parameters with the fields of the LocaleDownloadCreateParameters struct.
func asyncDownloadParams(localVarOptionals phrase.LocaleDownloadOpts) phrase.LocaleDownloadCreateParameters {
	sourceFields := reflect.VisibleFields(reflect.TypeOf(localVarOptionals))
	localeDownloadCreateParams := phrase.LocaleDownloadCreateParameters{}
	targetFields := reflect.VisibleFields(reflect.TypeOf(localeDownloadCreateParams))

	for i, targetField := range targetFields {
		for _, sourceField := range sourceFields {
			if targetField.Name == sourceField.Name {
				sourceValue := reflect.ValueOf(localVarOptionals).FieldByName(sourceField.Name)
				targetValue := reflect.ValueOf(&localeDownloadCreateParams).Elem().Field(i)
				// handle slices
				if sourceValue.Kind() == reflect.Slice {
					if sourceValue.Len() > 0 {
						targetValue.Set(reflect.MakeSlice(targetValue.Type(), sourceValue.Len(), sourceValue.Len()))
						for j := 0; j < sourceValue.Len(); j++ {
							sourceElem := sourceValue.Index(j)
							if sourceElem.IsValid() {
								targetElem := targetValue.Index(j)
								if targetElem.CanSet() {
									targetElem.Set(sourceElem)
								}
							}
						}
					}
				} else if sourceValue.MethodByName("IsSet").Call([]reflect.Value{})[0].Interface().(bool) {
					sourceOptionalValue := sourceValue.MethodByName("Value").Call([]reflect.Value{})[0]
					switch sourceField.Type {
					case reflect.TypeOf((*optional.String)(nil)).Elem():
						targetValue.Set(sourceOptionalValue)
					case reflect.TypeOf((*optional.Bool)(nil)).Elem():
						boolValue := sourceOptionalValue.Interface().(bool)
						targetValue.Set(reflect.ValueOf(&boolValue))
					case reflect.TypeOf((*optional.Interface)(nil)).Elem():
						jsonValue, _ := json.Marshal(sourceOptionalValue.Interface())
						json.Unmarshal(jsonValue, targetValue.Addr().Interface())
					}
				}
				break
			}
		}
	}
	return localeDownloadCreateParams
}

func (target *Target) LocaleFiles() (LocaleFiles, error) {
	files := []*LocaleFile{}

	if target.GetLocaleID() != "" {
		// a specific locale was requested
		remoteLocale, err := target.localeForRemote()
		if err != nil {
			return nil, err
		}

		localeFiles, err := target.createLocaleFiles(remoteLocale)
		if err != nil {
			return nil, err
		}

		files = append(files, localeFiles...)
	} else if placeholders.ContainsLocalePlaceholder(target.File) {
		// multiple locales were requested
		for _, remoteLocale := range target.RemoteLocales {
			localesFiles, err := target.createLocaleFiles(remoteLocale)
			if err != nil {
				return nil, err
			}

			files = append(files, localesFiles...)
		}
	} else {
		// no local files match remote locale
		return nil, fmt.Errorf("could not find any files on your system that matches the locales for project %q", target.ProjectID)
	}

	return files, nil
}

func (target *Target) createLocaleFiles(remoteLocale *phrase.Locale) (LocaleFiles, error) {
	files := []*LocaleFile{}
	tags := target.GetTags()
	if len(tags) > 0 && (placeholders.ContainsTagPlaceholder(target.File) || placeholders.ContainsSlots(target.File)) {
		for _, tag := range tags {
			localeFile, err := createLocaleFile(target, remoteLocale, tag)
			if err != nil {
				return nil, err
			}

			files = append(files, localeFile)
		}
	} else {
		localeFile, err := createLocaleFile(target, remoteLocale, "")
		if err != nil {
			return nil, err
		}

		files = append(files, localeFile)
	}
	return files, nil
}

func createLocaleFile(target *Target, remoteLocale *phrase.Locale, tag string) (*LocaleFile, error) {
	localeFile := &LocaleFile{
		Name:       remoteLocale.Name,
		ID:         remoteLocale.Id,
		Code:       remoteLocale.Code,
		Tag:        tag,
		FileFormat: target.GetFormat(),
		Path:       target.File,
	}

	absPath, err := target.ReplacePlaceholders(localeFile)
	if err != nil {
		return nil, err
	}

	localeFile.Path = absPath
	return localeFile, nil
}

func createFile(path string) error {
	err := paths.Exists(path)
	if err != nil {
		absDir := filepath.Dir(path)
		err := paths.Exists(absDir)
		if err != nil {
			_ = os.MkdirAll(absDir, 0755)
		}

		f, err := os.Create(path)
		if err != nil {
			return err
		}
		defer f.Close()
	}

	return nil
}

func debugFprintln(a ...any) {
	if Debug {
		fmt.Fprintln(os.Stderr, a...)
	}
}
