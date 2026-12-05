package ops

import (
	"strings"
	"unicode"

	"github.com/ZhijieGears/fuzzymatch/gen"
)

func alnum(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

func unspaced(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul)
}

// findBestLongForm is the function of that name in A. S. Schwartz and M. A. Hearst, "A simple algorithm for
// identifying abbreviation definitions in biomedical text", Pacific Symposium on Biocomputing 8:451-462 (2003),
// with Han characters, kana and Hangul syllables starting words.
func findBestLongForm(short, long []rune) (start int, ok bool) {
	l := len(long) - 1
	first := -1
	for s := len(short) - 1; s >= 0; s-- {
		c := unicode.ToLower(short[s])
		if !alnum(c) {
			continue
		}
		for l >= 0 && unicode.ToLower(long[l]) != c ||
			s == 0 && l > 0 && alnum(long[l-1]) && !unspaced(long[l-1]) && !unspaced(long[l]) {
			l--
		}
		if l < 0 {
			return 0, false
		}
		first = l
		l--
	}
	if first >= 0 && unspaced(long[first]) {
		return first, true
	}
	for l >= 0 && long[l] != ' ' {
		l--
	}
	return l + 1, true
}

func Abbreviation(short, long string) gen.AbbreviationResult {
	s, l := []rune(strings.TrimSpace(short)), []rune(strings.TrimSpace(long))
	n := 0
	letter := false
	for _, r := range s {
		if alnum(r) {
			n++
		}
		letter = letter || unicode.IsLetter(r)
	}
	if len(s) < 2 || !letter || !alnum(s[0]) || n > 10 {
		return gen.AbbreviationResult{}
	}
	start, ok := findBestLongForm(s, l)
	if !ok {
		return gen.AbbreviationResult{}
	}
	best := string(l[start:])
	words := len(strings.FieldsFunc(best, func(r rune) bool { return strings.ContainsRune(" \t\n\r\f-", r) }))
	sf := string(s)
	if len(l)-start < len(s) || strings.Contains(best, sf+" ") || strings.HasSuffix(best, sf) || words > 2*n || words > n+5 {
		return gen.AbbreviationResult{}
	}
	return gen.AbbreviationResult{Match: true, LongForm: gen.NewOptString(best)}
}
