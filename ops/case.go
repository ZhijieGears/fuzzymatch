package ops

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// caseException is a rune whose full mapping (SpecialCasing.txt, CaseFolding.txt status F, and the few runes
// whose simple folding is not lower(upper(r)), Unicode 17.0.0) is not what the unicode package gives.
type caseException struct {
	r    rune
	full string
}

func exception(table []caseException, r rune) (string, bool) {
	i, ok := slices.BinarySearchFunc(table, r, func(e caseException, r rune) int { return int(e.r - r) })
	if !ok {
		return "", false
	}
	return table[i].full, true
}

func simpleFold(r rune) rune { return unicode.ToLower(unicode.ToUpper(r)) }

func mapRunes(s string, table []caseException, simple func(rune) rune) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		r, n := utf8.DecodeRuneInString(s[i:])
		switch full, ok := exception(table, r); {
		case r == utf8.RuneError && n == 1:
			b.WriteByte(s[i])
		case ok:
			b.WriteString(full)
		default:
			b.WriteRune(simple(r))
		}
		i += n
	}
	return b.String()
}

// upper is the full uppercase mapping of every rune, what golang.org/x/text v0.44.0
// cases.Upper(language.Und) gives (ß → SS, ﬁ → FI).
func upper(s string) string { return mapRunes(s, upperExceptions[:], unicode.ToUpper) }

// fold is full case folding, what golang.org/x/text v0.44.0 cases.Fold gives (ß → ss, İ → i̇).
func fold(s string) string {
	for i := 0; i < len(s); i++ {
		if c := s[i]; c >= utf8.RuneSelf || c >= 'A' && c <= 'Z' {
			return mapRunes(s, foldExceptions[:], simpleFold)
		}
	}
	return s
}
