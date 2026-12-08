package shared

import (
	"strings"
	"testing"
)

func TestMaskSecret(t *testing.T) {
	cases := map[string]string{
		"":                                   "",
		"short":                              "*****",
		"0123456789abcde":                    "***************",
		"0123456789abcdef":                   "********89abcdef",
		strings.Repeat("a", 56) + "12345678": strings.Repeat("*", 56) + "12345678",
	}
	for in, want := range cases {
		got := MaskSecret(in)
		if got != want {
			t.Errorf("MaskSecret(%q) = %q, want %q", in, got, want)
		}
		if len(got) != len(in) {
			t.Errorf("MaskSecret(%q) has length %d, want %d", in, len(got), len(in))
		}
	}
}
