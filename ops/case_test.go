package ops

import (
	"testing"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// The reference is golang.org/x/text v0.44.0 cases: every rune, and strings with final sigma, combining marks
// and invalid UTF-8.
func TestCaseMatchesXText(t *testing.T) {
	if caseUnicodeVersion != unicode.Version || cases.UnicodeVersion != unicode.Version {
		t.Fatalf("case tables are Unicode %s, x/text cases %s, Go's unicode %s: run go run ./casetables in bench/",
			caseUnicodeVersion, cases.UnicodeVersion, unicode.Version)
	}
	up, fo := cases.Upper(language.Und), cases.Fold()
	check := func(s string) {
		if got, want := upper(s), up.String(s); got != want {
			t.Errorf("upper(%+q) = %+q, x/text %+q", s, got, want)
		}
		if got, want := fold(s), fo.String(s); got != want {
			t.Errorf("fold(%+q) = %+q, x/text %+q", s, got, want)
		}
	}
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if r < 0xD800 || r > 0xDFFF {
			check(string(r))
		}
	}
	for _, s := range []string{"", "ΣΑΣ ΟΔΟΣ", "Straße ﬁx", "i̇ İstanbul", "áͅ", "Ꭰꭰ", "ab\xffc", "hello"} {
		check(s)
	}
}
