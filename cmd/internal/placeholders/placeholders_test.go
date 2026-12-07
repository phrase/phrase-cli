package placeholders

import (
	"reflect"
	"testing"
)

func TestResolve(t *testing.T) {
	tests := map[struct {
		path    string
		pattern string
	}]map[string]string{
		{
			"english-en_foo.yml",
			"<locale_name>-<locale_code>_<tag>.yml",
		}: {
			"locale_name": "english",
			"locale_code": "en",
			"tag":         "foo",
		},
		{
			"asd-bla.json",
			"*-<tag>*.json",
		}: {
			"tag": "bla",
		},
		{
			"config/locales/en.yml",
			"config/locales/<locale_code>.yml",
		}: {
			"locale_code": "en",
		},
		{
			"abc/defg/en.lproj/Localizable.strings",
			"./abc/defg/<locale_code>.lproj/Localizable.strings",
		}: {
			"locale_code": "en",
		},
		{
			"config/german/de.yml",
			"config/<locale_name>/<locale_code>.yml",
		}: {
			"locale_name": "german",
			"locale_code": "de",
		},
		{
			"config/german/de/de.yml",
			"config/<locale_name>/<locale_code>/*.yml",
		}: {
			"locale_name": "german",
			"locale_code": "de",
		},
		{
			"abc/en.lproj/MyStoryboard.strings",
			"./abc/<locale_code>.lproj/<tag>.strings",
		}: {
			"locale_code": "en",
			"tag":         "MyStoryboard",
		},
		{
			"no_tag/abc/play.en",
			"*/<tag>/<locale_name>.<locale_code>",
		}: {
			"locale_name": "play",
			"locale_code": "en",
			"tag":         "abc",
		},
	}

	for input, expected := range tests {
		result, err := Resolve(input.path, input.pattern)
		if err != nil {
			t.Error(err)
		}

		if !areEqual(result, expected) {
			t.Errorf("got %v, but want %v", result, expected)
		}
	}
}

func TestToGlobbing(t *testing.T) {
	tests := []struct {
		path    string
		pattern string
	}{
		{
			path:    "abc/*.lproj/*.strings",
			pattern: "abc/<locale_code>.lproj/.strings",
		}, {
			path:    "abc/defg/*.lproj/*.strings",
			pattern: "abc/defg/<locale_code>.lproj/.strings",
		}, {
			path:    "abc/defg/*.lproj/Localizable.strings",
			pattern: "abc/defg/<locale_code>.lproj/Localizable.strings",
		},
	}
	for _, test := range tests {
		result := ToGlobbingPattern(test.pattern)

		if result != test.path {
			t.Errorf("expected result to be %q, but got %q", test.path, result)
		}
	}
}

func TestResolve_errorPlaceholderReuse(t *testing.T) {
	tests := []struct {
		path    string
		pattern string
		err     string
	}{
		{
			path:    "en_foo.yml",
			pattern: "<locale_code>_<locale_code>.yml",
			err:     `string "en_foo.yml" does not match pattern "(?P<locale_code>[^/]+)_(?P<locale_code>[^/]+)\\.yml": placeholder "locale_code" is used twice with different values`,
		},
	}

	for _, test := range tests {
		result, err := Resolve(test.path, test.pattern)

		if result != nil {
			t.Errorf("expected result to be <nil>, but got %v", result)
		}

		if err.Error() != test.err {
			t.Errorf("expected error to be %q, but got %q", test.err, err)
		}
	}
}

func areEqual(got, want map[string]string) bool {
	for kw, vw := range want {
		vg, ok := got[kw]

		if !ok || vg != vw {
			return false
		}
	}

	return true
}

func TestSlotsRoundTrip(t *testing.T) {
	tests := []struct {
		path, pattern, tag string
		slots              []string
	}{
		{
			"Modules/Auth/Passkey/Resources/Strings/en.lproj/Passkey.strings",
			"./Modules/{module}/Resources/Strings/<locale_name>.lproj/{name}.strings",
			"FILE.Auth__Passkey__Passkey", []string{"Auth/Passkey", "Passkey"},
		},
		{
			"locales/something/a/en.lang/data.json",
			"./locales/{path}/<locale_name>.lang/data.json",
			"FILE.something__a", []string{"something/a"},
		},
		{
			"locales/another/structure/de.lang/data.json",
			"./locales/{path}/<locale_name>.lang/data.json",
			"FILE.another__structure", []string{"another/structure"},
		},
		{
			"app/values-fr/Widget_Item.xml",
			"app/values-<locale_code>/{name}.xml",
			"FILE.Widget_Item", []string{"Widget_Item"},
		},
	}
	for _, test := range tests {
		match, err := MatchSlots(test.path, test.pattern)
		if err != nil {
			t.Fatalf("%s: %v", test.path, err)
		}
		if !reflect.DeepEqual(match.Slots, test.slots) {
			t.Errorf("%s: slots = %v, want %v", test.path, match.Slots, test.slots)
		}
		tag, err := match.Tag()
		if err != nil || tag != test.tag {
			t.Errorf("%s: tag = %q (%v), want %q", test.path, tag, err, test.tag)
		}
		values, err := SlotsFromTag(tag, test.pattern)
		if err != nil || !reflect.DeepEqual(values, test.slots) {
			t.Errorf("%s: SlotsFromTag = %v (%v), want %v", test.path, values, err, test.slots)
		}
	}
}

func TestMatchSlotsLocalePlaceholders(t *testing.T) {
	match, err := MatchSlots("Modules/Auth/Strings/de.lproj/X.strings", "./Modules/{module}/Strings/<locale_name>.lproj/{name}.strings")
	if err != nil {
		t.Fatal(err)
	}
	if match.Placeholders["locale_name"] != "de" {
		t.Errorf("placeholders = %v", match.Placeholders)
	}
	if _, err := MatchSlots("Other/x.strings", "./Modules/{module}/{name}.strings"); err == nil {
		t.Error("a path outside the pattern must not match")
	}
}

func TestSlotsFromTagRejectsNonFittingTags(t *testing.T) {
	pattern := "./{module}/<locale_name>/{name}.json"
	for _, tag := range []string{"FILE.single", "FILE.", "FILE.a____b", "a__b__c", "Other.a__b__c"} {
		if _, err := SlotsFromTag(tag, pattern); err == nil {
			t.Errorf("tag %q should not fit", tag)
		}
	}
	if values, err := SlotsFromTag("FILE.a__b__c__d", pattern); err != nil || !reflect.DeepEqual(values, []string{"a/b/c", "d"}) {
		t.Errorf("values = %v, %v", values, err)
	}
}

func TestTagRejectsSeparatorInValues(t *testing.T) {
	match, err := MatchSlots("a__b/en.json", "{name}/<locale_name>.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := match.Tag(); err == nil {
		t.Error("a value containing __ cannot be turned back from a tag")
	}
}

func TestValidateSlots(t *testing.T) {
	valid := []string{"./a/{x}/en.json", "./{x}/<locale_name>/{y}.json", "./plain/<locale_name>.json"}
	invalid := map[string]string{
		"./{x}/{x}.json":   "duplicate",
		"./{a}/{b}/x.json": "two spanning slots",
		"./{a}{b}.json":    "adjacent slots",
		"./{a}/<tag>.json": "tag placeholder",
		"./{a}/**/x.json":  "double star",
	}
	for _, pattern := range valid {
		if err := ValidateSlots(pattern); err != nil {
			t.Errorf("%s: %v", pattern, err)
		}
	}
	for pattern, reason := range invalid {
		if err := ValidateSlots(pattern); err == nil {
			t.Errorf("%s should be invalid (%s)", pattern, reason)
		}
	}
}

func TestToGlobbingPatternWithSlots(t *testing.T) {
	got := ToGlobbingPattern("./Modules/{module}/Strings/<locale_name>.lproj/{name}.strings")
	if want := "./Modules/**/Strings/*.lproj/*.strings"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestFillSlots(t *testing.T) {
	got := FillSlots("./Modules/{module}/{name}.strings", []string{"Auth/Passkey", "Passkey"})
	if want := "./Modules/Auth/Passkey/Passkey.strings"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSlotsFromTagRejectsPathTraversal(t *testing.T) {
	pattern := "./Modules/{module}/Strings/<locale_name>.lproj/{name}.strings"
	for _, tag := range []string{"FILE...__..__x", "FILE.a__.__x", "FILE.a/b__c", `FILE.a\b__c`, "FILE.a__..", "FILE...__x"} {
		if values, err := SlotsFromTag(tag, pattern); err == nil {
			t.Errorf("tag %q must be rejected, got %v", tag, values)
		}
	}
	if _, err := SlotsFromTag("FILE.a.b__c", pattern); err != nil {
		t.Errorf("dots inside a name are fine: %v", err)
	}
}

func TestTagRejectsUnderscoreNextToSeparator(t *testing.T) {
	pattern := "./Modules/{module}/Strings/<locale_name>.lproj/{name}.strings"
	rejected := []string{
		"Modules/Auth_/Passkey/Strings/en.lproj/X.strings", // Auth___Passkey would split as Auth, _Passkey
		"Modules/Auth/_Passkey/Strings/en.lproj/X.strings",
		"Modules/Auth/Passkey_/Strings/en.lproj/X.strings",
		"Modules/Auth/Strings/en.lproj/_X.strings",
	}
	for _, path := range rejected {
		match, err := MatchSlots(path, pattern)
		if err != nil {
			t.Fatal(err)
		}
		if tag, err := match.Tag(); err == nil {
			t.Errorf("%s must be rejected, got tag %q", path, tag)
		}
	}

	allowed := map[string][]string{
		"Modules/_Auth/Strings/en.lproj/X.strings":     {"_Auth", "X"},
		"Modules/Auth/Strings/en.lproj/X_.strings":     {"Auth", "X_"},
		"Modules/A_b/C_d/Strings/en.lproj/E_f.strings": {"A_b/C_d", "E_f"},
	}
	for path, slots := range allowed {
		match, err := MatchSlots(path, pattern)
		if err != nil {
			t.Fatal(err)
		}
		tag, err := match.Tag()
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		values, err := SlotsFromTag(tag, pattern)
		if err != nil || !reflect.DeepEqual(values, slots) {
			t.Errorf("%s: round trip via %q gave %v (%v), want %v", path, tag, values, err, slots)
		}
	}
}

func TestStaticPrefix(t *testing.T) {
	tests := map[string]string{
		"./Modules/{module}/x.json":         "./Modules/",
		"{module}/x.json":                   ".",
		"./<locale_name>.json":              "./",
		"/abs/dir/{x}/<locale_name>.json":   "/abs/dir/",
		"./Strings/<locale_name>.lproj/x.s": "./Strings/",
		"locales/en.json":                   "locales",
	}
	for pattern, want := range tests {
		if got := StaticPrefix(pattern); got != want {
			t.Errorf("StaticPrefix(%q) = %q, want %q", pattern, got, want)
		}
	}
}

func TestTagRejectsCharactersTheServerRewrites(t *testing.T) {
	pattern := "./Modules/{module}/Strings/<locale_name>.lproj/{name}.strings"
	for _, path := range []string{
		"Modules/My Module/Strings/en.lproj/X.strings",
		"Modules/Auth/Strings/en.lproj/Auth&.strings",
		"Modules/Modül/Strings/en.lproj/X.strings",
		"Modules/Auth/Strings/en.lproj/Ünï.strings",
	} {
		match, err := MatchSlots(path, pattern)
		if err != nil {
			t.Fatal(err)
		}
		if tag, err := match.Tag(); err == nil {
			t.Errorf("%s must be rejected, got tag %q", path, tag)
		}
	}
	match, err := MatchSlots("Modules/Au-th.v2/Strings/en.lproj/X_y.strings", pattern)
	if err != nil {
		t.Fatal(err)
	}
	if tag, err := match.Tag(); err != nil || tag != "FILE.Au-th.v2__X_y" {
		t.Errorf("tag = %q, %v", tag, err)
	}
}

func TestMatchSlotsDottedNameNextToLocale(t *testing.T) {
	pattern := "./i18n/{name}.<locale_code>.json"
	for path, want := range map[string][2]string{
		"i18n/my.page.en.json":  {"my.page", "en"},
		"i18n/my.other.de.json": {"my.other", "de"},
		"i18n/plain.en.json":    {"plain", "en"},
	} {
		match, err := MatchSlots(path, pattern)
		if err != nil {
			t.Fatal(err)
		}
		tag, err := match.Tag()
		if err != nil || tag != "FILE."+want[0] || match.Placeholders["locale_code"] != want[1] {
			t.Errorf("%s: tag %q, locale %q, %v", path, tag, match.Placeholders["locale_code"], err)
		}
	}
}

func TestPinnedSlots(t *testing.T) {
	stringsPattern := "./Modules/{module}/Strings/<locale_name>.lproj/{name}.{extension=strings}"
	dictPattern := "./Modules/{module}/Strings/<locale_name>.lproj/{name}.{extension=stringsdict}"

	for _, pattern := range []string{stringsPattern, dictPattern} {
		if err := ValidateSlots(pattern); err != nil {
			t.Errorf("%s: %v", pattern, err)
		}
	}

	tags := map[string]string{}
	for path, pattern := range map[string]string{
		"Modules/A/B/Strings/en.lproj/Localizable.strings":     stringsPattern,
		"Modules/A/B/Strings/en.lproj/Localizable.stringsdict": dictPattern,
	} {
		match, err := MatchSlots(path, pattern)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		tag, err := match.Tag()
		if err != nil {
			t.Fatal(err)
		}
		tags[path] = tag
	}
	if tags["Modules/A/B/Strings/en.lproj/Localizable.strings"] != "FILE.A__B__Localizable__strings" ||
		tags["Modules/A/B/Strings/en.lproj/Localizable.stringsdict"] != "FILE.A__B__Localizable__stringsdict" {
		t.Errorf("tags = %v", tags)
	}

	// a pinned slot only matches its own extension
	if _, err := MatchSlots("Modules/A/Strings/en.lproj/X.stringsdict", stringsPattern); err == nil {
		t.Error("the strings pattern must not match a stringsdict file")
	}
	if _, err := MatchSlots("Modules/A/Strings/en.lproj/X.strings", dictPattern); err == nil {
		t.Error("the stringsdict pattern must not match a strings file")
	}

	// on pull every pattern only fits its own tags, although {module} spans folders
	for tag, fits := range map[string][2]bool{ // {fits strings pattern, fits stringsdict pattern}
		"FILE.A__B__Localizable__strings":     {true, false},
		"FILE.A__B__Localizable__stringsdict": {false, true},
		"FILE.A__Localizable__strings":        {true, false},
		"FILE.A__Localizable":                 {false, false},
	} {
		for i, pattern := range []string{stringsPattern, dictPattern} {
			_, err := SlotsFromTag(tag, pattern)
			if (err == nil) != fits[i] {
				t.Errorf("tag %q, pattern %q: fits = %v, want %v", tag, pattern, err == nil, fits[i])
			}
		}
	}
	values, err := SlotsFromTag("FILE.A__B__Localizable__stringsdict", dictPattern)
	if err != nil || FillSlots(dictPattern, values) != "./Modules/A/B/Strings/<locale_name>.lproj/Localizable.stringsdict" {
		t.Errorf("filled = %q, %v", FillSlots(dictPattern, values), err)
	}

	if got := ToGlobbingPattern(dictPattern); got != "./Modules/**/Strings/*.lproj/*.stringsdict" {
		t.Errorf("glob = %q", got)
	}

	for _, invalid := range []string{
		"./{name}.{extension=a__b}",
		"./{name}.{extension=a b}",
		"./{name}.{extension=_a}",
	} {
		if err := ValidateSlots(invalid); err == nil {
			t.Errorf("%s must be rejected", invalid)
		}
	}
}
