package internal

import (
	"bytes"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/antihax/optional"
	"github.com/phrase/phrase-cli/cmd/internal/paths"
	"github.com/phrase/phrase-cli/cmd/internal/placeholders"
	"github.com/phrase/phrase-cli/cmd/internal/shared"
	"github.com/phrase/phrase-go/v4"
	"github.com/spf13/viper"
)

type Targets []*Target

func (targets Targets) GetAllLocalesCacheKeys() []LocalesCacheKey {
	localesCacheKeys := []LocalesCacheKey{}
	for _, target := range targets {
		localesCacheKeys = append(localesCacheKeys, LocalesCacheKey{target.ProjectID, target.GetBranch()})
	}
	return localesCacheKeys
}

type Target struct {
	File          string      `json:"file"`
	ProjectID     string      `json:"project_id"`
	AccessToken   string      `json:"access_token"`
	FileFormat    string      `json:"file_format"`
	Params        *PullParams `json:"params" mapstructure:"omittable-nested,omitempty"`
	LocaleMapping map[string]string
	RemoteLocales []*phrase.Locale
}

func (target *Target) GetBranch() string {
	if target.Params != nil {
		return target.Params.Branch.Value()
	}
	return ""
}

func (target *Target) CheckPreconditions() error {
	if err := paths.Validate(target.File, target.FileFormat, ""); err != nil {
		return err
	}

	preconditions := []func(*Target) error{
		containsStars,
		containsDuplicatePlaceholders,
		containsAmbiguousLocaleInformation,
		containsInvalidTagInformation,
		containsInvalidSlots,
	}

	for _, precondition := range preconditions {
		if err := precondition(target); err != nil {
			return err
		}
	}

	return nil
}

func containsStars(target *Target) error {
	if strings.Contains(target.File, "*") {
		return fmt.Errorf("File pattern for 'pull' cannot include any 'stars' *. Please specify direct and valid paths with file name!\n %s#targets", shared.DocsConfigUrl)
	}
	return nil
}

func containsDuplicatePlaceholders(target *Target) error {
	duplicatedPlaceholders := []string{}
	for _, name := range []string{"<locale_name>", "<locale_code>", "<tag>"} {
		if strings.Count(target.File, name) > 1 {
			duplicatedPlaceholders = append(duplicatedPlaceholders, name)
		}
	}

	if len(duplicatedPlaceholders) > 0 {
		dups := strings.Join(duplicatedPlaceholders, ", ")
		return fmt.Errorf("The following placeholders occur more than once (no duplicates allowed):\n%s", dups)
	}

	return nil
}

func containsAmbiguousLocaleInformation(target *Target) error {
	if target.GetLocaleID() == "" && !placeholders.ContainsLocalePlaceholder(target.File) {
		// need more locale information
		return fmt.Errorf("Could not find any locale information. Please specify a 'locale_id' in your params or provide a placeholder (<locale_code|locale_name>)")
	} else if target.GetLocaleID() != "" && placeholders.ContainsLocalePlaceholder(target.File) {
		// ambiguous (too many information)
		return fmt.Errorf("Found 'locale_id' in params and a (<locale_code|locale_name>) placeholder. Please only select one per file pattern.")
	}

	return nil
}

func containsInvalidTagInformation(target *Target) error {
	if len(target.GetTags()) == 0 && placeholders.ContainsTagPlaceholder(target.File) {
		// tag provided but no params
		return fmt.Errorf("Using <tag> placeholder but no tags were provided. Please specify 'tags: \"my_tag\"' in the params section.")
	}
	return nil
}

func containsInvalidSlots(target *Target) error {
	return placeholders.ValidateSlots(target.File)
}

func (target *Target) localeForRemote() (*phrase.Locale, error) {
	for _, locale := range target.RemoteLocales {
		if locale.Id == target.GetLocaleID() || locale.Name == target.GetLocaleID() {
			return locale, nil
		}
	}
	return nil, fmt.Errorf("Provided locale_id %q but did not match any remote locales in project %q", target.GetLocaleID(), target.ProjectID)
}

func (target *Target) ReplacePlaceholders(localeFile *LocaleFile) (string, error) {
	file := target.File
	if placeholders.ContainsSlots(file) {
		values, err := placeholders.SlotsFromTag(localeFile.Tag, file)
		if err != nil {
			return "", err
		}
		file = placeholders.FillSlots(file, values)
	}

	absPath, err := filepath.Abs(file)
	if err != nil {
		return "", err
	}

	path := strings.Replace(absPath, "<locale_name>", ApplyLocaleMapping(target.LocaleMapping, localeFile.Name), -1)
	path = strings.Replace(path, "<locale_code>", localeFile.Code, -1)
	path = strings.Replace(path, "<tag>", localeFile.Tag, -1)
	path = filepath.Clean(path)

	// remote names (tags, locales) must not move the file out of the pattern's static directory
	staticDirectory, err := filepath.Abs(placeholders.StaticPrefix(target.File))
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(path, strings.TrimSuffix(staticDirectory, string(filepath.Separator))+string(filepath.Separator)) {
		return "", fmt.Errorf("refusing to write %q: it is outside of %q", path, staticDirectory)
	}

	return path, nil
}

func (t *Target) GetFormat() string {
	if t.Params != nil && t.Params.FileFormat.Value() != "" {
		return t.Params.FileFormat.Value()
	}
	if t.FileFormat != "" {
		return t.FileFormat
	}
	return ""
}

func (t *Target) GetLocaleID() string {
	if t.Params != nil {
		return t.Params.LocaleID
	}
	return ""
}

func (t *Target) GetTags() []string {
	tagList := []string{}
	var tagsParam string
	if t.Params != nil && t.Params.Tags.Value() != "" {
		tagsParam = t.Params.Tags.Value()
	} else if t.Params != nil && t.Params.Tag.Value() != "" {
		tagsParam = t.Params.Tag.Value()
	}

	if tagsParam != "" {
		tagsParam = strings.Replace(tagsParam, " ", "", -1)
		tagList = strings.Split(tagsParam, ",")
	}

	return tagList
}

func TargetsFromConfig(config phrase.Config) (Targets, error) {
	if config.Pull == nil || len(config.Pull) == 0 {
		return nil, fmt.Errorf("no targets for download specified")
	}

	tmp := struct {
		Targets Targets
	}{}

	targets := viper.New()
	targets.SetConfigType("yaml")
	err := targets.ReadConfig(bytes.NewReader(config.Pull))

	if err != nil {
		return nil, err
	}

	err = targets.UnmarshalExact(&tmp, ViperStructTag())
	if err != nil {
		return nil, err
	}

	tgts := tmp.Targets

	projectId := config.DefaultProjectID
	fileFormat := config.DefaultFileFormat

	validTargets := []*Target{}
	for _, target := range tgts {
		if target == nil {
			continue
		}
		if target.ProjectID == "" {
			target.ProjectID = projectId
		}
		if target.FileFormat == "" {
			target.FileFormat = fileFormat
		}
		target.LocaleMapping = config.LocaleMapping
		validTargets = append(validTargets, target)
	}

	if len(validTargets) <= 0 {
		return nil, fmt.Errorf("no targets could be identified! Refine the targets list in your config")
	}

	return validTargets, nil
}

// expandWildcardTags replaces tag entries containing "*" by the matching tags of the
// project: tags: "*" is all tags, tags: "FILE.Auth__*" only those starting with FILE.Auth__.
// With {slot} placeholders in the file pattern, omitting tags means all tags that
// fit the slots (tags start with FILE.). Both need a <tag> or {slot} placeholder in the file pattern to know
// where to write each tag. With slots, tags without the FILE. prefix or with the wrong slot count are left out.
func (target *Target) expandWildcardTags(client *phrase.APIClient) error {
	hasSlots := placeholders.ContainsSlots(target.File)
	entries := target.GetTags()
	switch {
	case hasSlots && len(entries) == 0:
		entries = []string{"*"}
	case strings.Contains(strings.Join(entries, ","), "*"):
	default:
		return nil
	}
	if !placeholders.ContainsTagPlaceholder(target.File) && !hasSlots {
		return fmt.Errorf("tags with \"*\" require a <tag> or {slot} placeholder in the file pattern %q", target.File)
	}

	// every tag derived from slots starts with the tag prefix, so the server can filter by it
	prefix := ""
	if hasSlots {
		prefix = placeholders.TagPrefix
	}
	names, err := RemoteTagNames(client, target.ProjectID, target.GetBranch(), prefix)
	if err != nil {
		return err
	}

	expanded := []string{}
	seen := map[string]bool{}
	add := func(name string) {
		if !seen[name] {
			seen[name] = true
			expanded = append(expanded, name)
		}
	}
	for _, entry := range entries {
		if !strings.Contains(entry, "*") {
			add(entry)
			continue
		}
		glob := regexp.MustCompile("^" + strings.ReplaceAll(regexp.QuoteMeta(entry), `\*`, ".*") + "$")
		for _, name := range names {
			if glob.MatchString(name) && target.tagFitsPattern(name) {
				add(name)
			}
		}
	}
	if len(expanded) == 0 {
		return fmt.Errorf("could not find any tags in project %q that match %q and fit the file pattern %q", target.ProjectID, strings.Join(entries, ","), target.File)
	}

	if target.Params == nil {
		target.Params = &PullParams{}
	}
	target.Params.Tags = optional.NewString(strings.Join(expanded, ","))
	target.Params.Tag = optional.EmptyString()
	return nil
}

func (target *Target) tagFitsPattern(tag string) bool {
	if !placeholders.ContainsSlots(target.File) {
		return true
	}
	_, err := placeholders.SlotsFromTag(tag, target.File)
	return err == nil
}
