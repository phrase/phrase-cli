package internal

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/antihax/optional"
	ct "github.com/daviddengcn/go-colortext"
	"github.com/jpillora/backoff"
	"github.com/phrase/phrase-cli/cmd/internal/paths"
	"github.com/phrase/phrase-cli/cmd/internal/placeholders"
	"github.com/phrase/phrase-cli/cmd/internal/print"
	"github.com/phrase/phrase-cli/cmd/internal/shared"
	"github.com/phrase/phrase-cli/cmd/internal/spinner"
	"github.com/phrase/phrase-go/v4"
	"golang.org/x/sync/errgroup"
)

type PushCommand struct {
	phrase.Config
	Wait               bool
	Cleanup            bool
	Branch             string
	UseLocalBranchName bool
	Tag                string
	Parallel           bool
	Concurrency        int
}

type PushResult struct {
	ProjectID string
	Branch    string
	UploadIDs []string
}

func (cmd *PushCommand) Run() error {
	if cmd.Concurrency < 0 {
		return fmt.Errorf("--concurrency must be a positive number, got %d", cmd.Concurrency)
	}

	if cmd.Config.Debug {
		// suppresses content output
		cmd.Config.Debug = false
		Debug = true
	}

	Config = &cmd.Config

	client := newClient()

	sources, deleteUnmentionedKeys, skipEmpty, err := SourcesFromConfig(cmd.Config)
	if err != nil {
		return err
	}

	// Use delete_unmentioned_keys from config if Cleanup wasn't explicitly set via command line
	if deleteUnmentionedKeys && !cmd.Cleanup {
		cmd.Cleanup = deleteUnmentionedKeys
	}

	if err := sources.Validate(); err != nil {
		return err
	}

	formatMap, err := formatsByApiName(client)
	if err != nil {
		return fmt.Errorf("Error retrieving format list from Phrase: %s", err)
	}

	for _, source := range sources {
		formatName := source.GetFileFormat()
		if val, ok := formatMap[formatName]; ok {
			source.Format = val
		}

		if source.Format == nil {
			return fmt.Errorf("Format %q of source %q is not supported by Phrase!", formatName, source.File)
		}
	}

	projectsAffected := map[string]bool{}
	for _, source := range sources {
		projectsAffected[source.ProjectID] = true
	}

	branchName, err := usedBranchName(cmd.UseLocalBranchName, cmd.Branch)
	if err != nil {
		return err
	}
	cmd.Branch = branchName

	if cmd.Branch != "" {
		for projectId := range projectsAffected {
			_, _, err := client.BranchesApi.BranchShow(Auth, projectId, cmd.Branch, nil)
			if err != nil {
				if useLocalBranchName(cmd.UseLocalBranchName) {
					if shared.BatchMode {
						return nil
					}
					printCreateBranchQuestion(cmd.Branch)
					text, _ := bufio.NewReader(os.Stdin).ReadString('\n')

					if !isYes(strings.TrimSpace(text)) {
						return nil
					}
				}

				branchParams := &phrase.BranchCreateParameters{Name: cmd.Branch}
				branch, _, err := client.BranchesApi.BranchCreate(Auth, projectId, *branchParams, nil)
				if err != nil {
					return err
				}

				fmt.Println()

				taskResult := make(chan string, 1)
				taskErr := make(chan error, 1)

				print.NonBatchPrintf("Waiting for branch %s is created!", branch.Name)
				spinner.While(func() {
					branchCreateResult, err := getBranchCreateResult(client, projectId, &branch)
					taskResult <- branchCreateResult
					taskErr <- err
				})
				fmt.Println()

				if err := <-taskErr; err != nil {
					return err
				}

				switch <-taskResult {
				case "success":
					print.Success("Successfully created branch %s", branch.Name)
				case "error":
					print.Failure("There was an error creating branch %s.", branch.Name)
				}
			}
		}
	}

	localesCache, err := GetLocalesCache(client, sources, cmd.Branch)
	if err != nil {
		return err
	}
	for _, source := range sources {
		val, ok := localesCache[LocalesCacheKey{source.ProjectID, cmd.Branch}]
		if ok {
			source.RemoteLocales = val
		}
	}

	var sourceResults []*PushResult
	if cmd.Parallel {
		sourceResults, err = sources.PushParallel(client, cmd.Wait, cmd.Branch, cmd.Tag, skipEmpty, cmd.Concurrency)
		if err != nil {
			return err
		}
	} else {
		for _, source := range sources {
			pushResult, err := source.Push(client, cmd.Wait, cmd.Branch, cmd.Tag, skipEmpty)
			if err != nil {
				return err
			}
			sourceResults = append(sourceResults, pushResult)
		}
	}

	// collect all upload ids by project and branch for batch creation (cleanup depends on cmd.Cleanup)
	pushResults := []*PushResult{}
	for _, pushResult := range sourceResults {
		found := false
		for _, result := range pushResults {
			if result.ProjectID == pushResult.ProjectID && result.Branch == pushResult.Branch {
				result.UploadIDs = append(result.UploadIDs, pushResult.UploadIDs...)
				found = true
				break
			}
		}
		if !found {
			pushResults = append(pushResults, pushResult)
		}
	}
	for _, pushResult := range pushResults {
		if len(pushResult.UploadIDs) == 0 {
			continue
		}
		CreateUploadBatch(client, true, pushResult.UploadIDs, pushResult.Branch, pushResult.ProjectID, cmd.Cleanup)
	}

	return nil
}

func (source *Source) newPushResult(branch string) *PushResult {
	pushResult := &PushResult{
		ProjectID: source.ProjectID,
		Branch:    source.Params.Branch.Value(),
		UploadIDs: []string{},
	}
	if branch != "" {
		pushResult.Branch = branch
	}
	return pushResult
}

// skipEmptyLocaleFile reports whether localeFile is left out of the push
// because skipEmpty is set and the file is empty.
func skipEmptyLocaleFile(localeFile *LocaleFile, skipEmpty bool) (bool, error) {
	if !skipEmpty {
		return false, nil
	}
	info, err := os.Stat(localeFile.Path)
	if err != nil {
		return false, err
	}
	if info.Size() != 0 {
		return false, nil
	}
	print.NonBatchPrintf("Skipping %s (empty file)\n", localeFile.RelPath())
	return true, nil
}

// ensureLocale creates the remote locale of localeFile when it is missing and
// copies the created locale's details onto the file.
func (source *Source) ensureLocale(client *phrase.APIClient, localeFile *LocaleFile, branch string) error {
	if !localeFile.shouldCreateLocale(source, branch) {
		return nil
	}
	localeDetails, err := source.createLocale(client, localeFile, branch)
	if err != nil {
		return err
	}
	localeFile.ID = localeDetails.Id
	localeFile.Code = localeDetails.Code
	localeFile.Name = localeDetails.Name
	return nil
}

func (source *Source) Push(client *phrase.APIClient, waitForResults bool, branch string, tag string, skipEmpty bool) (*PushResult, error) {
	localeFiles, err := source.LocaleFiles()
	if err != nil {
		return nil, err
	}

	noErrors := true
	pushResult := source.newPushResult(branch)

	for _, localeFile := range localeFiles {
		skip, err := skipEmptyLocaleFile(localeFile, skipEmpty)
		if err != nil {
			return nil, err
		}
		if skip {
			continue
		}

		print.NonBatchPrintf("Uploading %s... ", localeFile.RelPath())

		if err := source.ensureLocale(client, localeFile, branch); err != nil {
			print.NonBatchPrintf("failed to create locale: %s\n", err)
			continue
		}

		upload, err := source.uploadFile(client, localeFile, branch, tag)
		if err != nil {
			if openapiError, ok := err.(phrase.GenericOpenAPIError); ok {
				print.Warn("\nAPI response: %s", openapiError.Body())
			}
			return nil, err
		}
		pushResult.UploadIDs = append(pushResult.UploadIDs, upload.Id)

		if waitForResults {
			print.NonBatchPrintf("\n")

			taskResult := make(chan string, 1)
			taskErr := make(chan error, 1)

			print.NonBatchPrintf("Upload Id: %s, filename: %s succeeded. Waiting for your file to be processed... ", upload.Id, upload.Filename)
			spinner.While(func() {
				result, err := getUploadResult(client, source.ProjectID, upload, branch)
				taskResult <- result
				taskErr <- err
			})
			print.NonBatchPrintf("\n")

			if err := <-taskErr; err != nil {
				return nil, err
			}

			switch <-taskResult {
			case "success":
				print.Success("Successfully uploaded and processed %s.", localeFile.RelPath())
			case "error":
				print.Failure("There was an error processing %s. Your changes were not saved online.", localeFile.RelPath())
				print.NonBatchPrintf("More info at: %s\n", upload.Url)
				noErrors = false
			}
		} else {
			outputUpload(upload)
		}

		if Debug {
			fmt.Fprintln(os.Stderr, strings.Repeat("-", 10))
		}
	}
	if noErrors {
		return pushResult, nil
	} else {
		return nil, errors.New("not all files were uploaded successfully")
	}
}

type uploadOutcome struct {
	source     *Source
	localeFile *LocaleFile
	upload     *phrase.Upload
	state      string
	errMsg     string
}

// PushParallel uploads the locale files of all sources concurrently, limited
// to concurrency uploads at a time across all sources. Missing locales are
// created sequentially first to avoid duplicate-creation races. With
// waitForResults every upload is polled by its own worker. All uploads are
// attempted; failures are reported in source and file order once everything
// finished. It returns one PushResult per source, in order.
func (sources Sources) PushParallel(client *phrase.APIClient, waitForResults bool, branch string, tag string, skipEmpty bool, concurrency int) ([]*PushResult, error) {
	pushResults := make([]*PushResult, len(sources))
	outcomes := []*uploadOutcome{}
	for i, source := range sources {
		pushResults[i] = source.newPushResult(branch)

		localeFiles, err := source.LocaleFiles()
		if err != nil {
			return nil, err
		}
		for _, localeFile := range localeFiles {
			skip, err := skipEmptyLocaleFile(localeFile, skipEmpty)
			if err != nil {
				return nil, err
			}
			if skip {
				continue
			}

			if err := source.ensureLocale(client, localeFile, branch); err != nil {
				print.NonBatchPrintf("Uploading %s... failed to create locale: %s\n", localeFile.RelPath(), err)
				continue
			}
			outcomes = append(outcomes, &uploadOutcome{source: source, localeFile: localeFile})
		}
	}

	var group errgroup.Group
	group.SetLimit(parallelDownloadLimit(concurrency))
	for _, outcome := range outcomes {
		group.Go(func() error {
			// report each file as soon as it is done, so long runs show progress
			defer func() { outcome.print(waitForResults) }()

			upload, err := outcome.source.uploadFile(client, outcome.localeFile, branch, tag)
			if err != nil {
				outcome.errMsg = err.Error()
				if openapiError, ok := err.(phrase.GenericOpenAPIError); ok {
					outcome.errMsg += fmt.Sprintf(" (API response: %s)", openapiError.Body())
				}
				return nil
			}
			outcome.upload = upload

			if waitForResults {
				state, err := getUploadResult(client, outcome.source.ProjectID, upload, branch)
				if err != nil {
					outcome.errMsg = err.Error()
					return nil
				}
				outcome.state = state
			}
			return nil
		})
	}
	group.Wait()

	sourceIndexes := map[*Source]int{}
	for i, source := range sources {
		sourceIndexes[source] = i
	}

	noErrors := true
	for _, outcome := range outcomes {
		if outcome.errMsg != "" || (waitForResults && outcome.state != "success") {
			noErrors = false
		}
		if outcome.upload != nil {
			pushResult := pushResults[sourceIndexes[outcome.source]]
			pushResult.UploadIDs = append(pushResult.UploadIDs, outcome.upload.Id)
		}
	}

	if !noErrors {
		return nil, errors.New("not all files were uploaded successfully")
	}
	return pushResults, nil
}

func (o *uploadOutcome) print(waitForResults bool) {
	printMu.Lock()
	defer printMu.Unlock()
	relPath := o.localeFile.RelPath()
	switch {
	case o.errMsg != "":
		print.Failure("Failed to upload %s: %s", relPath, o.errMsg)
	case !waitForResults:
		print.NonBatchPrintf("Uploading %s... ", relPath)
		outputUpload(o.upload)
	case o.state == "success":
		print.Success("Successfully uploaded and processed %s.", relPath)
	case o.state == "error":
		print.Failure("There was an error processing %s. Your changes were not saved online.", relPath)
		print.NonBatchPrintf("More info at: %s\n", o.upload.Url)
	default:
		print.Failure("Unexpected upload state %q for %s.", o.state, relPath)
		print.NonBatchPrintf("More info at: %s\n", o.upload.Url)
	}
}

func outputUpload(upload *phrase.Upload) {
	if shared.BatchMode {
		jsonBuf, jsonErr := json.MarshalIndent(upload, "", " ")
		if jsonErr != nil {
			print.Error(jsonErr)
		}
		fmt.Printf("%s\n", string(jsonBuf))
	} else {
		fmt.Printf("done!\nCheck upload Id: %s, filename: %s for information about processing results: %s\n", upload.Id, upload.Filename, upload.Url)
	}
}

func formatsByApiName(client *phrase.APIClient) (map[string]*phrase.Format, error) {
	formats, _, err := client.FormatsApi.FormatsList(Auth)
	if err != nil {
		return nil, err
	}
	formatMap := map[string]*phrase.Format{}
	for _, format := range formats {
		formatMap[format.ApiName] = &format
	}
	return formatMap, nil
}

// Return all locale files from disk that match the source pattern.
func (source *Source) LocaleFiles() (LocaleFiles, error) {
	sourcePattern := toOsSeparator(source.File)
	filePaths, err := paths.Glob(placeholders.ToGlobbingPattern(sourcePattern))
	if err != nil {
		return nil, err
	}

	var localeFiles LocaleFiles
	for _, path := range filePaths {
		if paths.IsPhraseAppYmlConfig(path) {
			continue
		}

		localeFile := new(LocaleFile)
		if placeholders.ContainsSlots(sourcePattern) {
			match, err := placeholders.MatchSlots(path, sourcePattern)
			if err != nil {
				// e.g. ** matched no folder at all
				continue
			}
			tag, err := match.Tag()
			if err != nil {
				return nil, fmt.Errorf("%s: %w", path, err)
			}
			localeFile.Tag = tag
			localeFile.Name = match.Placeholders["locale_name"]
			localeFile.Code = match.Placeholders["locale_code"]
		} else {
			localeFile.fillFromPath(path, sourcePattern)
		}

		// Apply reverse locale mapping (local → remote) if configured
		localeFile.Name = ApplyLocaleMapping(source.LocaleMapping, localeFile.Name)

		localeFile.Path, err = filepath.Abs(path)
		if err != nil {
			return nil, err
		}

		locale := source.getRemoteLocaleForLocaleFile(localeFile)
		// TODO: sinnvoll?
		if locale != nil {
			localeFile.ExistsRemote = true
			localeFile.Code = locale.Code
			localeFile.Name = locale.Name
			localeFile.ID = locale.Id
		}

		if Debug {
			fmt.Printf(
				"Code:%q, Name:%q, Id:%q, Tag:%q\n",
				localeFile.Code, localeFile.Name, localeFile.ID, localeFile.Tag,
			)
		}

		localeFiles = append(localeFiles, localeFile)
	}

	if len(localeFiles) == 0 {
		abs, err := filepath.Abs(source.File)
		if err != nil {
			abs = source.File
		}
		return nil, fmt.Errorf("Could not find any files on your system that matches: '%s'", abs)
	}

	return localeFiles, nil
}

func (source *Source) getRemoteLocaleForLocaleFile(localeFile *LocaleFile) *phrase.Locale {
	candidates := source.RemoteLocales

	filterApplied := false

	filter := func(cands []*phrase.Locale, preCond string, pred func(cand *phrase.Locale) bool) []*phrase.Locale {
		if preCond == "" {
			return cands
		}
		filterApplied = true
		tmpCands := []*phrase.Locale{}
		for _, cand := range cands {
			if pred(cand) {
				tmpCands = append(tmpCands, cand)
			}
		}
		return tmpCands
	}

	localeName := source.replacePlaceholderInParams(localeFile)
	if localeName != "" {
		// This means the name can contain the value specified in LocaleId, with
		// `<locale_code>` being substituted by the value of the currently handled
		// localeFile (like push only locales with name `en-US`).
		candidates = filter(candidates, localeName, func(cand *phrase.Locale) bool {
			return strings.Contains(cand.Name, localeName)
		})
	} else {
		localeId := source.GetLocaleID()
		candidates = filter(candidates, localeId, func(cand *phrase.Locale) bool {
			return cand.Name == localeId || cand.Id == localeId
		})
	}

	candidates = filter(candidates, localeFile.Name, func(cand *phrase.Locale) bool {
		return cand.Name == localeFile.Name
	})

	candidates = filter(candidates, localeFile.Code, func(cand *phrase.Locale) bool {
		return cand.Code == localeFile.Code
	})

	// If no filter was applied the candidates list still contains all remote
	// locales, while actually nothing matches.
	if !filterApplied {
		return nil
	}

	switch len(candidates) {
	case 0:
		return nil
	case 1:
		return candidates[0]
	default:
		// TODO I guess this should return an error, as this is a problem.
		return candidates[0]
	}
}

func toOsSeparator(pattern string) string {
	if filepath.Separator == '/' {
		return strings.ReplaceAll(pattern, "\\", "/")
	} else {
		return filepath.FromSlash(pattern)
	}
}

func (localeFile *LocaleFile) fillFromPath(path, pattern string) {
	pathStart, patternStart, pathEnd, patternEnd, err := paths.SplitAtDirGlobOperator(path, pattern)
	if err != nil {
		print.Error(err)
		return
	}

	fillFrom := func(path, pattern string) {
		params, err := placeholders.Resolve(path, pattern)
		if err != nil {
			print.Error(err)
			return
		}

		for placeholder, value := range params {
			switch placeholder {
			case "locale_code":
				localeFile.Code = value
			case "locale_name":
				localeFile.Name = value
			case "tag":
				localeFile.Tag = value
			}
		}
	}

	fillFrom(pathStart, patternStart)
	fillFrom(pathEnd, patternEnd)
}

func (localeFile *LocaleFile) shouldCreateLocale(source *Source, branch string) bool {
	if localeFile.ExistsRemote {
		return false
	}

	if *source.Format.IncludesLocaleInformation {
		return false
	}

	// we could not find an existing locale in Phrase
	// if a locale_name or locale_code was provided by the placeholder logic
	// we assume that it should be created
	// every other source should be uploaded and validated in uploads#create
	return (localeFile.Name != "" || localeFile.Code != "")
}

func getUploadResult(client *phrase.APIClient, projectId string, upload *phrase.Upload, branch string) (result string, err error) {
	b := &backoff.Backoff{
		Min:    500 * time.Millisecond,
		Max:    10 * time.Second,
		Factor: 2,
		Jitter: true,
	}

	for ; result != "success" && result != "error"; result = upload.State {
		time.Sleep(b.Duration())
		uploadShowOpts := phrase.UploadShowOpts{
			Branch: optional.NewString(branch),
		}
		var uploadDetails phrase.Upload
		uploadDetails, _, err = client.UploadsApi.UploadShow(Auth, projectId, upload.Id, &uploadShowOpts)
		if err != nil {
			return "", err
		}
		upload = &uploadDetails
	}

	return
}

func getBranchCreateResult(client *phrase.APIClient, projectId string, branch *phrase.Branch) (result string, err error) {
	b := &backoff.Backoff{
		Min:    500 * time.Millisecond,
		Max:    10 * time.Second,
		Factor: 2,
		Jitter: true,
	}

	for ; result != "success" && result != "error"; result = branch.State {
		time.Sleep(b.Duration())
		branchDetails, _, err := client.BranchesApi.BranchShow(Auth, projectId, branch.Name, nil)
		branch = &branchDetails
		if err != nil {
			break
		}
	}

	return
}

func printCreateBranchQuestion(branch string) {
	fmt.Printf("\nYou have currently checked out the branch '")
	ct.ChangeColor(ct.Green, false, ct.None, false)
	fmt.Printf("%s", branch)
	ct.ResetColor()
	fmt.Printf("'.\nThere currently is no branch in Phrase Strings with this name.\n\n")
	fmt.Printf("Should we create a new branch in Phrase Strings with the same name and push to it? [y/N]: ")
}

func isYes(text string) bool {
	return text == "y" ||
		text == "Y" ||
		text == "yes" ||
		text == "Yes" ||
		text == "YES"
}
