package internal

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/antihax/optional"
	"github.com/phrase/phrase-go/v4"
)

func TestExpandWildcardTags(t *testing.T) {
	const totalTags, perPage = 305, 100
	var queries []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		queries = append(queries, r.URL.RawQuery)
		w.Header().Set("Content-Type", "application/json")
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		first, last := (page-1)*perPage, min(page*perPage, totalTags)
		if last < totalTags {
			w.Header().Set("Link", fmt.Sprintf("<http://%s/projects/proj1/tags?page=%d>; rel=next", r.Host, page+1))
		}
		items := []string{}
		if page == 1 {
			// tags created by hand, they must never be treated as file tags
			items = append(items, `{"name":"release"}`, `{"name":"a__b"}`)
		}
		for i := first; i < last; i++ {
			items = append(items, fmt.Sprintf(`{"name":"FILE.Tag__%d"}`, i))
		}
		fmt.Fprintf(w, "[%s]", strings.Join(items, ","))
	}))
	defer srv.Close()

	previousAuth := Auth
	Auth = context.Background()
	t.Cleanup(func() { Auth = previousAuth })

	cfg := phrase.NewConfiguration()
	cfg.BasePath = srv.URL
	client := phrase.NewAPIClient(cfg)

	newTarget := func(file, tags string) *Target {
		params := &PullParams{}
		params.Tags = optional.NewString(tags)
		return &Target{File: file, ProjectID: "proj1", Params: params}
	}

	target := newTarget("./{group}/{name}.json", "*")
	if err := target.expandWildcardTags(client); err != nil {
		t.Fatal(err)
	}
	names := strings.Split(target.Params.Tags.Value(), ",")
	if len(names) != totalTags || names[0] != "FILE.Tag__0" || names[totalTags-1] != "FILE.Tag__304" {
		t.Errorf("got %d tags (%v ... %v), want %d", len(names), names[0], names[len(names)-1], totalTags)
	}
	if len(queries) != 4 {
		t.Errorf("requests = %d, want 4 pages", len(queries))
	}
	for _, query := range queries {
		if !strings.Contains(query, "exclude_system_tags=true") || !strings.Contains(query, "per_page=100") || !strings.Contains(query, "q=FILE.") {
			t.Errorf("unexpected query %q", query)
		}
	}

	filtered := newTarget("./{group}/{name}.json", "FILE.Tag__30*")
	if err := filtered.expandWildcardTags(client); err != nil {
		t.Fatal(err)
	}
	if got := filtered.Params.Tags.Value(); got != "FILE.Tag__30,FILE.Tag__300,FILE.Tag__301,FILE.Tag__302,FILE.Tag__303,FILE.Tag__304" {
		t.Errorf("filtered tags = %q", got)
	}

	omitted := &Target{File: "./{group}/{name}.json", ProjectID: "proj1"}
	if err := omitted.expandWildcardTags(client); err != nil {
		t.Fatal(err)
	}
	if got := len(strings.Split(omitted.Params.Tags.Value(), ",")); got != totalTags {
		t.Errorf("omitted tags with slots: got %d tags, want all %d", got, totalTags)
	}

	noSlots := &Target{File: "./<tag>.json", ProjectID: "proj1"}
	if err := noSlots.expandWildcardTags(client); err != nil || noSlots.Params != nil {
		t.Errorf("omitted tags without slots must stay untouched, got %v, %v", noSlots.Params, err)
	}
	if err := containsInvalidTagInformation(noSlots); err == nil {
		t.Error("<tag> without tags must still be rejected")
	}
	if err := containsInvalidTagInformation(&Target{File: "./{group}/{name}.json"}); err != nil {
		t.Errorf("slots without tags must be accepted: %v", err)
	}

	singular := &Target{File: "./{group}/{name}.json", ProjectID: "proj1", Params: &PullParams{}}
	singular.Params.Tag = optional.NewString("FILE.Tag__30*")
	if err := singular.expandWildcardTags(client); err != nil {
		t.Fatal(err)
	}
	if got := singular.Params.Tags.Value(); got != "FILE.Tag__30,FILE.Tag__300,FILE.Tag__301,FILE.Tag__302,FILE.Tag__303,FILE.Tag__304" {
		t.Errorf("wildcard in the singular tag param: tags = %q", got)
	}
	if singular.Params.Tag.IsSet() {
		t.Errorf("expanded entries are in tags, tag must be cleared, got %q", singular.Params.Tag.Value())
	}

	requestsBefore := len(queries)
	plainTags := &Target{File: "./<tag>.json", ProjectID: "proj1", Params: &PullParams{}}
	plainTags.Params.Tags = optional.NewString("*")
	if err := plainTags.expandWildcardTags(client); err != nil {
		t.Fatal(err)
	}
	if got := len(strings.Split(plainTags.Params.Tags.Value(), ",")); got != totalTags+2 {
		t.Errorf("<tag> patterns have no prefix: got %d tags, want all %d", got, totalTags+2)
	}
	for _, query := range queries[requestsBefore:] {
		if strings.Contains(query, "q=") {
			t.Errorf("no prefix filter expected without slots, got %q", query)
		}
	}

	tagsWithoutSlotFit := newTarget("./{a}/{b}/<locale_name>/{c}.json", "*")
	if err := tagsWithoutSlotFit.expandWildcardTags(client); err == nil {
		t.Error("tags with two parts cannot fill three slots, expected an error")
	}

	explicit := newTarget("./{group}/{name}.json", "FILE.A__B")
	if err := explicit.expandWildcardTags(client); err != nil || explicit.Params.Tags.Value() != "FILE.A__B" {
		t.Errorf("explicit tags must stay untouched, got %q, %v", explicit.Params.Tags.Value(), err)
	}

	if err := newTarget("./en.json", "*").expandWildcardTags(client); err == nil {
		t.Error("expected error for * without placeholder")
	}
}

func TestLocaleFilesFromSlots(t *testing.T) {
	params := &PullParams{}
	params.Tags = optional.NewString("FILE.Auth__Passkey__Passkey,FILE.Billing__Invoice")
	target := &Target{
		File:          "./Modules/{module}/Strings/<locale_name>.lproj/{name}.strings",
		ProjectID:     "proj1",
		Params:        params,
		RemoteLocales: []*phrase.Locale{{Id: "1", Name: "en", Code: "en"}, {Id: "2", Name: "de", Code: "de"}},
	}

	if err := target.CheckPreconditions(); err != nil {
		t.Fatal(err)
	}
	files, err := target.LocaleFiles()
	if err != nil {
		t.Fatal(err)
	}

	want := []string{
		"Modules/Auth/Passkey/Strings/en.lproj/Passkey.strings",
		"Modules/Billing/Strings/en.lproj/Invoice.strings",
		"Modules/Auth/Passkey/Strings/de.lproj/Passkey.strings",
		"Modules/Billing/Strings/de.lproj/Invoice.strings",
	}
	if len(files) != len(want) {
		t.Fatalf("got %d files, want %d", len(files), len(want))
	}
	for i, file := range files {
		if file.RelPath() != want[i] {
			t.Errorf("path = %q, want %q", file.RelPath(), want[i])
		}
	}
	if files[0].Tag != "FILE.Auth__Passkey__Passkey" || files[1].Tag != "FILE.Billing__Invoice" {
		t.Errorf("tags used as download filter: %q, %q", files[0].Tag, files[1].Tag)
	}

	badTag := &Target{File: target.File, ProjectID: "proj1", Params: &PullParams{}, RemoteLocales: target.RemoteLocales}
	badTag.Params.Tags = optional.NewString("FILE.only_one_part")
	if _, err := badTag.LocaleFiles(); err == nil {
		t.Error("a tag that does not fit the slots must be an error")
	}
}

func TestReplacePlaceholdersStaysInStaticDirectory(t *testing.T) {
	slotTarget := &Target{File: "./Modules/{module}/Strings/<locale_name>.lproj/{name}.strings"}
	for _, tag := range []string{"FILE...__..__x", "FILE.a__.__x"} {
		if _, err := slotTarget.ReplacePlaceholders(&LocaleFile{Name: "en", Tag: tag}); err == nil {
			t.Errorf("tag %q must not produce a path", tag)
		}
	}
	path, err := slotTarget.ReplacePlaceholders(&LocaleFile{Name: "en", Tag: "FILE.Auth__Passkey__X"})
	if err != nil || !strings.HasSuffix(path, "/Modules/Auth/Passkey/Strings/en.lproj/X.strings") {
		t.Errorf("path = %q, %v", path, err)
	}

	// second guard: a remote locale name must not leave the static directory either
	localeTarget := &Target{File: "./Strings/<locale_name>.lproj/x.strings"}
	if _, err := localeTarget.ReplacePlaceholders(&LocaleFile{Name: "../.."}); err == nil {
		t.Error("a locale name with .. must not leave the static directory")
	}
	if _, err := localeTarget.ReplacePlaceholders(&LocaleFile{Name: "de"}); err != nil {
		t.Errorf("regular locale: %v", err)
	}
	rooted := &Target{File: "/<locale_name>.json"}
	if _, err := rooted.ReplacePlaceholders(&LocaleFile{Name: "en"}); err != nil {
		t.Errorf("pattern directly under /: %v", err)
	}
	flat := &Target{File: "./<locale_name>.json"}
	if _, err := flat.ReplacePlaceholders(&LocaleFile{Name: "en"}); err != nil {
		t.Errorf("pattern without static directory: %v", err)
	}
}

func TestPinnedSlotTargetsShareOneProject(t *testing.T) {
	remoteTags := []string{
		"FILE.A__B__Localizable__strings",
		"FILE.A__B__Localizable__stringsdict",
		"FILE.A__Other__strings",
	}
	dictTarget := &Target{File: "./Modules/{module}/Strings/<locale_name>.lproj/{name}.{extension=stringsdict}"}
	stringsTarget := &Target{File: "./Modules/{module}/Strings/<locale_name>.lproj/{name}.{extension=strings}"}

	fitting := func(target *Target) []string {
		got := []string{}
		for _, tag := range remoteTags {
			if target.tagFitsPattern(tag) {
				got = append(got, tag)
			}
		}
		return got
	}
	if got := fitting(dictTarget); len(got) != 1 || got[0] != "FILE.A__B__Localizable__stringsdict" {
		t.Errorf("stringsdict target takes %v", got)
	}
	if got := fitting(stringsTarget); len(got) != 2 || got[0] != "FILE.A__B__Localizable__strings" || got[1] != "FILE.A__Other__strings" {
		t.Errorf("strings target takes %v", got)
	}

	path, err := dictTarget.ReplacePlaceholders(&LocaleFile{Name: "en", Tag: "FILE.A__B__Localizable__stringsdict"})
	if err != nil || !strings.HasSuffix(path, "/Modules/A/B/Strings/en.lproj/Localizable.stringsdict") {
		t.Errorf("path = %q, %v", path, err)
	}
}
