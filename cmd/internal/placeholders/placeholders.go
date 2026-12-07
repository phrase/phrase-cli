package placeholders

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/antihax/optional"
	"github.com/phrase/phrase-cli/cmd/internal/stringz"
)

var (
	anyPlaceholderRegexp = regexp.MustCompile("<(locale_name|tag|locale_code)>")
	localePlaceholder    = regexp.MustCompile("<(locale_name|locale_code)>")
	tagPlaceholder       = regexp.MustCompile("<(tag)>")
)

func ContainsAnyPlaceholders(s string) bool {
	return anyPlaceholderRegexp.MatchString(s)
}

func ContainsLocalePlaceholder(s string) bool {
	return localePlaceholder.MatchString(s)
}

func ContainsTagPlaceholder(s string) bool {
	return tagPlaceholder.MatchString(s)
}

func ToGlobbingPattern(s string) string {
	s = replaceSlotsWithGlob(s)
	path := anyPlaceholderRegexp.ReplaceAllString(s, "*")
	baseName := filepath.Base(s)
	extension := filepath.Ext(s)
	if baseName == extension {
		return strings.Replace(path, baseName, "*"+baseName, 1)
	}
	return path
}

// Resolve matches s against pattern and maps placeholders in pattern to
// substrings of s.
// Resolve handles '*' wildcards in the pattern, but will return an error
// if the pattern contains '**'.
func Resolve(s, pattern string) (map[string]string, error) {
	s = filepath.Clean(s)
	pattern = filepath.Clean(pattern)

	if strings.Contains(pattern, "**") {
		return map[string]string{}, fmt.Errorf("'**' wildcard not allowed in pattern")
	}

	placeholders := anyPlaceholderRegexp.FindAllString(pattern, -1)
	if len(placeholders) <= 0 {
		return map[string]string{}, nil
	}

	patternRE := regexp.QuoteMeta(pattern)
	patternRE = strings.Replace(patternRE, "\\*", ".*", -1)

	for _, placeholder := range stringz.RemoveDuplicates(placeholders) {
		placeholder = regexp.QuoteMeta(placeholder)
		placeholderRE := fmt.Sprintf("(?P%s[^/]+)", placeholder) // build named subexpression (capturing group) from placeholder
		patternRE = strings.Replace(patternRE, placeholder, placeholderRE, -1)
	}

	patternRegex, err := regexp.Compile(patternRE)
	if err != nil {
		return nil, err
	}

	matchNames := patternRegex.SubexpNames()
	matches := patternRegex.FindStringSubmatch(s)

	if len(matches) < len(placeholders)+1 || matches[0] != s {
		return nil, fmt.Errorf("string %q does not match pattern %q", s, patternRE)
	}

	// drop first element, which is the entire string s wich match name ""
	matches, matchNames = matches[1:], matchNames[1:]

	values := map[string]string{}
	for i, match := range matches {
		placeholder := matchNames[i]
		if value, ok := values[placeholder]; ok {
			if match != value {
				return nil, fmt.Errorf("string %q does not match pattern %q: placeholder %q is used twice with different values", s, patternRE, placeholder)
			}
		}

		values[placeholder] = match
	}

	return values, nil
}

func ResolveTranslationKeyPrefix(translationKeyPrefix optional.String, filePath string) (optional.String, error) {
	if strings.Contains(translationKeyPrefix.Value(), "<file_path>") {
		currentDir, err := os.Getwd()
		if err != nil {
			return optional.EmptyString(), err
		}

		filePath, err := filepath.Rel(currentDir, filePath)
		if err != nil {
			return optional.EmptyString(), err
		}

		resolvedKeyPrefix := strings.Replace(translationKeyPrefix.Value(), "<file_path>", filePath, 1)
		return optional.NewString(resolvedKeyPrefix), nil
	}

	return translationKeyPrefix, nil
}

const (
	// TagPrefix marks tags that were derived from file paths, so they can be told
	// apart from tags that were created by hand.
	TagPrefix    = "FILE."
	tagSeparator = "__"
)

var (
	slotRegexp         = regexp.MustCompile(`\{([A-Za-z_][A-Za-z0-9_]*)(?:=([^{}/*<>=]+))?\}`)
	patternTokenRegexp = regexp.MustCompile(`<locale_name>|<locale_code>|<tag>|\{[A-Za-z_][A-Za-z0-9_]*(?:=[^{}/*<>=]+)?\}|\*\*|\*`)
)

// A slot is a named part of a file pattern, written {name}. On push the values
// of all slots of a file are joined with "__" into one tag; on pull the tag is
// split again and the values are filled into the same pattern. A slot that is a
// whole path segment ({module} in ./Modules/{module}/en.lproj/…) spans one or
// more folders; any other slot ({name} in {name}.strings) stays within a segment.
//
// A slot can be pinned to one value, {extension=stringsdict}. It still becomes
// a part of the tag, but it only matches that value: the pattern
// {name}.{extension=stringsdict} only matches *.stringsdict files and, on pull,
// only tags ending in "stringsdict".
type slot struct {
	name       string
	value      string // pinned value, empty if the slot matches anything
	start, end int
	spansPath  bool
}

func ContainsSlots(s string) bool {
	return slotRegexp.MatchString(s)
}

func slotsOf(pattern string) []slot {
	slots := []slot{}
	for _, match := range slotRegexp.FindAllStringSubmatchIndex(pattern, -1) {
		start, end := match[0], match[1]
		value := ""
		if match[4] >= 0 {
			value = pattern[match[4]:match[5]]
		}
		slots = append(slots, slot{
			name:  pattern[match[2]:match[3]],
			value: value,
			start: start,
			end:   end,
			// a pinned slot is a single value and never spans folders
			spansPath: value == "" && (start == 0 || pattern[start-1] == '/') && (end == len(pattern) || pattern[end] == '/'),
		})
	}
	return slots
}

// ValidateSlots checks that the slots of a pattern can be turned into a tag and back.
func ValidateSlots(pattern string) error {
	slots := slotsOf(pattern)
	if len(slots) == 0 {
		return nil
	}
	if ContainsTagPlaceholder(pattern) {
		return fmt.Errorf("<tag> cannot be combined with {slot} placeholders in %q", pattern)
	}
	if strings.Contains(pattern, "**") {
		return fmt.Errorf("** cannot be combined with {slot} placeholders in %q", pattern)
	}

	names := map[string]bool{}
	spanning := 0
	for i, current := range slots {
		if names[current.name] {
			return fmt.Errorf("{%s} can only occur once in a file pattern!", current.name)
		}
		names[current.name] = true
		if current.value != "" {
			if err := validateTagPart(current.value); err != nil {
				return fmt.Errorf("{%s=%s} cannot be part of a tag: %s", current.name, current.value, err)
			}
			if strings.HasPrefix(current.value, "_") || strings.HasSuffix(current.value, "_") {
				return fmt.Errorf("{%s=%s} cannot start or end with an underscore, it is next to the %q separator of a tag", current.name, current.value, tagSeparator)
			}
		}
		if current.spansPath {
			spanning++
		}
		if i > 0 && slots[i-1].end == current.start {
			return fmt.Errorf("{%s}{%s} are ambiguous, separate slots by other characters", slots[i-1].name, current.name)
		}
	}
	if spanning > 1 {
		return fmt.Errorf("only one {slot} per pattern may be a whole folder segment (spanning folders): %q", pattern)
	}
	return nil
}

// replaceSlots swaps every slot for "**" (spanning folders) or "*".
func replaceSlotsWithGlob(pattern string) string {
	slots := slotsOf(pattern)
	for i := len(slots) - 1; i >= 0; i-- {
		replacement := "*"
		if slots[i].spansPath {
			replacement = "**"
		} else if slots[i].value != "" {
			replacement = slots[i].value
		}
		pattern = pattern[:slots[i].start] + replacement + pattern[slots[i].end:]
	}
	return pattern
}

// SlotMatch is the result of matching a path against a pattern with slots.
type SlotMatch struct {
	// Placeholders holds locale_name, locale_code and tag values found in the path.
	Placeholders map[string]string
	// Slots holds the slot values in the order of the pattern.
	Slots []string
}

// Tag joins the slot values into a tag: Auth/Login + Widget becomes FILE.Auth__Login__Widget.
var tagPartRegexp = regexp.MustCompile(`^[a-zA-Z0-9_\-.]+$`)

// validateTagPart checks the rules that hold for every part of a tag.
func validateTagPart(part string) error {
	// the server turns every other character of a tag name into "_", which would break the round trip
	if !tagPartRegexp.MatchString(part) {
		return fmt.Errorf("%q contains characters other than letters, digits, \"_\", \"-\" and \".\", which tag names cannot hold", part)
	}
	if strings.Contains(part, tagSeparator) {
		return fmt.Errorf("%q contains %q, which separates the parts of a tag", part, tagSeparator)
	}
	return nil
}

func (match SlotMatch) Tag() (string, error) {
	parts := []string{}
	for _, value := range match.Slots {
		parts = append(parts, strings.Split(value, "/")...)
	}
	for i, part := range parts {
		if err := validateTagPart(part); err != nil {
			return "", err
		}
		// an underscore next to the separator would make "___" ambiguous when the tag is split again
		if (i > 0 && strings.HasPrefix(part, "_")) || (i < len(parts)-1 && strings.HasSuffix(part, "_")) {
			return "", fmt.Errorf("%q starts or ends with an underscore next to the %q separator of a tag", part, tagSeparator)
		}
	}
	return TagPrefix + strings.Join(parts, tagSeparator), nil
}

// MatchSlots matches path against pattern, which may contain slots,
// <locale_name>, <locale_code>, <tag> and the * and ** globs.
func MatchSlots(path, pattern string) (SlotMatch, error) {
	path = filepath.ToSlash(filepath.Clean(path))
	pattern = filepath.ToSlash(filepath.Clean(pattern))
	slots := slotsOf(pattern)

	var expression strings.Builder
	expression.WriteString("^")
	last := 0
	for _, token := range patternTokenRegexp.FindAllStringIndex(pattern, -1) {
		expression.WriteString(regexp.QuoteMeta(pattern[last:token[0]]))
		text := pattern[token[0]:token[1]]
		switch {
		case text == "<locale_name>" || text == "<locale_code>":
			// no dots, otherwise the greedy locale swallows the dotted tail of a neighbouring slot ("my.page.en.json")
			fmt.Fprintf(&expression, "(?P<%s>[^/.]+)", text[1:len(text)-1])
		case text == "<tag>":
			expression.WriteString("(?P<tag>[^/]+)")
		case text == "**":
			expression.WriteString(".*")
		case text == "*":
			expression.WriteString("[^/]*")
		default:
			for _, current := range slots {
				if current.start == token[0] {
					if current.value != "" {
						fmt.Fprintf(&expression, "(?P<slot_%s>%s)", current.name, regexp.QuoteMeta(current.value))
					} else if current.spansPath {
						fmt.Fprintf(&expression, "(?P<slot_%s>[^/]+(?:/[^/]+)*?)", current.name)
					} else {
						fmt.Fprintf(&expression, "(?P<slot_%s>[^/]+?)", current.name)
					}
				}
			}
		}
		last = token[1]
	}
	expression.WriteString(regexp.QuoteMeta(pattern[last:]) + "$")

	compiled, err := regexp.Compile(expression.String())
	if err != nil {
		return SlotMatch{}, err
	}
	submatches := compiled.FindStringSubmatch(path)
	if submatches == nil {
		return SlotMatch{}, fmt.Errorf("string %q does not match pattern %q", path, pattern)
	}

	match := SlotMatch{Placeholders: map[string]string{}}
	values := map[string]string{}
	for i, name := range compiled.SubexpNames() {
		switch {
		case strings.HasPrefix(name, "slot_"):
			values[strings.TrimPrefix(name, "slot_")] = submatches[i]
		case name != "":
			match.Placeholders[name] = submatches[i]
		}
	}
	for _, current := range slots {
		match.Slots = append(match.Slots, values[current.name])
	}
	return match, nil
}

// SlotsFromTag splits a tag into slot values for pattern, the inverse of SlotMatch.Tag.
func SlotsFromTag(tag, pattern string) ([]string, error) {
	pattern = filepath.ToSlash(filepath.Clean(pattern))
	slots := slotsOf(pattern)
	if !strings.HasPrefix(tag, TagPrefix) {
		return nil, fmt.Errorf("tag %q does not start with %q", tag, TagPrefix)
	}
	parts := strings.Split(strings.TrimPrefix(tag, TagPrefix), tagSeparator)
	for _, part := range parts {
		if part == "" {
			return nil, fmt.Errorf("tag %q does not fit pattern %q", tag, pattern)
		}
		// tag names come from the server and end up in file paths
		if part == "." || part == ".." || strings.ContainsAny(part, `/\`) {
			return nil, fmt.Errorf("tag %q contains a part (%q) that is not allowed in a file path", tag, part)
		}
	}

	spanningIndex := -1
	for i, current := range slots {
		if current.spansPath {
			spanningIndex = i
		}
	}
	if len(parts) < len(slots) || (spanningIndex < 0 && len(parts) != len(slots)) {
		return nil, fmt.Errorf("tag %q does not fit pattern %q", tag, pattern)
	}

	values := make([]string, len(slots))
	for i := range slots {
		switch {
		case spanningIndex < 0 || i < spanningIndex:
			values[i] = parts[i]
		case i == spanningIndex:
			values[i] = strings.Join(parts[i:len(parts)-(len(slots)-1-i)], "/")
		default:
			values[i] = parts[len(parts)-(len(slots)-i)]
		}
		if slots[i].value != "" && values[i] != slots[i].value {
			return nil, fmt.Errorf("tag %q does not fit pattern %q", tag, pattern)
		}
	}
	return values, nil
}

// StaticPrefix returns the directory of pattern that comes before its first
// placeholder, slot or glob: ./Modules/{module}/x.json gives ./Modules.
func StaticPrefix(pattern string) string {
	pattern = filepath.ToSlash(pattern)
	if token := patternTokenRegexp.FindStringIndex(pattern); token != nil {
		pattern = pattern[:token[0]]
	} else {
		pattern = filepath.ToSlash(filepath.Dir(pattern))
		return filepath.FromSlash(pattern)
	}
	if slash := strings.LastIndex(pattern, "/"); slash >= 0 {
		return filepath.FromSlash(pattern[:slash+1])
	}
	return "."
}

// FillSlots replaces the slots of pattern by values, in order.
func FillSlots(pattern string, values []string) string {
	index := 0
	return slotRegexp.ReplaceAllStringFunc(pattern, func(string) string {
		value := values[index]
		index++
		return value
	})
}
