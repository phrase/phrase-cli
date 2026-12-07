package internal

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/phrase/phrase-go/v4"
)

func TestSourceLocaleFilesFromSlots(t *testing.T) {
	dir := t.TempDir()
	for _, relative := range []string{
		"Modules/Auth/Passkey/Strings/en.lproj/Passkey.strings",
		"Modules/Auth/Passkey/Strings/de.lproj/Passkey.strings",
		"Modules/Billing/Strings/en.lproj/Invoice.strings",
	} {
		path := filepath.Join(dir, relative)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(`"a" = "b";`), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	source := &Source{
		File:   filepath.Join(dir, "Modules/{module}/Strings/<locale_name>.lproj/{name}.strings"),
		Params: &UploadParams{},
		Format: &phrase.Format{},
	}
	if err := source.CheckPreconditions(); err != nil {
		t.Fatal(err)
	}
	files, err := source.LocaleFiles()
	if err != nil {
		t.Fatal(err)
	}

	got := []string{}
	for _, file := range files {
		got = append(got, file.Name+" "+file.Tag)
	}
	sort.Strings(got)
	want := []string{"de FILE.Auth__Passkey__Passkey", "en FILE.Auth__Passkey__Passkey", "en FILE.Billing__Invoice"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("got %v, want %v", got, want)
			break
		}
	}
}

func TestSourceLocaleFilesFromPinnedSlots(t *testing.T) {
	dir := t.TempDir()
	for _, relative := range []string{
		"Modules/Auth/Passkey/Strings/en.lproj/Localizable.strings",
		"Modules/Auth/Passkey/Strings/en.lproj/Localizable.stringsdict",
	} {
		path := filepath.Join(dir, relative)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	for extension, want := range map[string]string{
		"strings":     "en FILE.Auth__Passkey__Localizable__strings",
		"stringsdict": "en FILE.Auth__Passkey__Localizable__stringsdict",
	} {
		source := &Source{
			File:   filepath.Join(dir, "Modules/{module}/Strings/<locale_name>.lproj/{name}.{extension="+extension+"}"),
			Params: &UploadParams{},
			Format: &phrase.Format{},
		}
		if err := source.CheckPreconditions(); err != nil {
			t.Fatal(err)
		}
		files, err := source.LocaleFiles()
		if err != nil {
			t.Fatal(err)
		}
		if len(files) != 1 || files[0].Name+" "+files[0].Tag != want {
			t.Errorf("%s: got %d files, first %+v, want %q", extension, len(files), files, want)
		}
	}
}
