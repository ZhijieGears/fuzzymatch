package ops

import (
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"golang.org/x/text/unicode/norm"

	"github.com/ZhijieGears/fuzzymatch/gen"
)

func letterFold(r rune) string {
	switch r {
	case 'Æ':
		return "AE"
	case 'Œ':
		return "OE"
	case 'Ø':
		return "O"
	case 'Ł':
		return "L"
	case 'Đ':
		return "D"
	case 'Þ':
		return "TH"
	}
	return ""
}

func latinWords(s string, keep string) string {
	if w, ok := asciiWords(s); ok {
		return w
	}
	c, ok := uppers.Get().(*cases.Caser)
	if !ok {
		u := cases.Upper(language.Und)
		c = &u
	}
	upper := c.String(s)
	c.Reset()
	uppers.Put(c)
	b := make([]byte, 0, len(upper))
	space := false
	for _, r := range upper {
		if !unicode.IsLetter(r) {
			space = len(b) > 0
			continue
		}
		start := len(b)
		if space {
			b = append(b, ' ')
		}
		switch {
		case r < utf8.RuneSelf:
			b = utf8.AppendRune(b, r)
		case strings.ContainsRune(keep, r):
			b = utf8.AppendRune(b, r)
		case letterFold(r) != "":
			b = append(b, letterFold(r)...)
		default:
			b = asciiOf(r, b)
		}
		if len(b) == start+1 && space {
			b = b[:start]
			continue
		}
		if len(b) > start {
			space = false
		}
	}
	return string(b)
}

func asciiOf(r rune, b []byte) []byte {
	var one [utf8.UTFMax]byte
	for _, d := range norm.NFD.Properties(utf8.AppendRune(one[:0], r)).Decomposition() {
		if d >= 'A' && d <= 'Z' {
			b = append(b, d)
		}
	}
	return b
}

var uppers = sync.Pool{New: func() any { c := cases.Upper(language.Und); return &c }}

func asciiWords(s string) (string, bool) {
	clean := true
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= utf8.RuneSelf:
			return "", false
		case c >= 'A' && c <= 'Z':
		case c == ' ' && i > 0 && i < len(s)-1 && s[i-1] != ' ':
		default:
			clean = false
		}
	}
	if clean {
		return s, true
	}
	b := make([]byte, 0, len(s))
	space := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z':
			c -= 'a' - 'A'
		case c >= 'A' && c <= 'Z':
		default:
			space = len(b) > 0
			continue
		}
		if space {
			b = append(b, ' ')
			space = false
		}
		b = append(b, c)
	}
	return string(b), true
}

func single(encode func(string) string, value string) gen.PhoneticResult {
	if w := latinWords(value, ""); w != "" {
		if c := encode(w); c != "" {
			return gen.PhoneticResult{Codes: []string{c}}
		}
	}
	return gen.PhoneticResult{Codes: []string{}}
}

func Phonetic(a gen.PhoneticAlgorithm, value string) gen.PhoneticResult {
	var codes []string
	switch a {
	case gen.PhoneticAlgorithmDaitchMokotoff:
		codes = daitchMokotoff(value)
	case gen.PhoneticAlgorithmDoubleMetaphone:
		if w := latinWords(value, "Ç"); w != "" {
			codes = doubleMetaphone(w)
		}
	case gen.PhoneticAlgorithmSoundex:
		return single(soundex, value)
	case gen.PhoneticAlgorithmRefinedSoundex:
		return single(refinedSoundex, value)
	case gen.PhoneticAlgorithmMetaphone:
		return single(metaphone, value)
	case gen.PhoneticAlgorithmNysiis:
		return single(nysiis, value)
	case gen.PhoneticAlgorithmMatchRating:
		return single(matchRating, value)
	case gen.PhoneticAlgorithmCologne:
		return single(cologne, value)
	case gen.PhoneticAlgorithmCaverphone2:
		return single(caverphone2, value)
	}
	out := codes[:0:0]
	for _, c := range codes {
		if c != "" && !contains(out, c) {
			out = append(out, c)
		}
	}
	if out == nil {
		out = []string{}
	}
	return gen.PhoneticResult{Codes: out}
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func letters(w string) string { return strings.ReplaceAll(w, " ", "") }
