package ops

import (
	"strings"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"golang.org/x/text/unicode/norm"

	"github.com/ZhijieGears/fuzzymatch/gen"
)

var letterFolds = map[rune]string{'Æ': "AE", 'Œ': "OE", 'Ø': "O", 'Ł': "L", 'Đ': "D", 'Þ': "TH"}

func latinWords(s string, keep string) string {
	var b strings.Builder
	space := false
	for _, r := range cases.Upper(language.Und).String(s) {
		if !unicode.IsLetter(r) {
			space = b.Len() > 0
			continue
		}
		var add string
		switch {
		case strings.ContainsRune(keep, r):
			add = string(r)
		case letterFolds[r] != "":
			add = letterFolds[r]
		default:
			for _, d := range norm.NFD.String(string(r)) {
				if d >= 'A' && d <= 'Z' {
					add += string(d)
				}
			}
		}
		if add == "" {
			continue
		}
		if space {
			b.WriteByte(' ')
			space = false
		}
		b.WriteString(add)
	}
	return b.String()
}

func Phonetic(a gen.PhoneticAlgorithm, value string) gen.PhoneticResult {
	var codes []string
	w := latinWords(value, "")
	switch a {
	case gen.PhoneticAlgorithmDaitchMokotoff:
		codes = daitchMokotoff(value)
	case gen.PhoneticAlgorithmDoubleMetaphone:
		if w := latinWords(value, "Ç"); w != "" {
			codes = doubleMetaphone(w)
		}
	case gen.PhoneticAlgorithmSoundex:
		codes = onWords(w, soundex)
	case gen.PhoneticAlgorithmRefinedSoundex:
		codes = onWords(w, refinedSoundex)
	case gen.PhoneticAlgorithmMetaphone:
		codes = onWords(w, metaphone)
	case gen.PhoneticAlgorithmNysiis:
		codes = onWords(w, nysiis)
	case gen.PhoneticAlgorithmMatchRating:
		codes = onWords(w, matchRating)
	case gen.PhoneticAlgorithmCologne:
		codes = onWords(w, cologne)
	case gen.PhoneticAlgorithmCaverphone2:
		codes = onWords(w, caverphone2)
	}
	out := []string{}
	for _, c := range codes {
		if c != "" && !contains(out, c) {
			out = append(out, c)
		}
	}
	return gen.PhoneticResult{Codes: out}
}

func onWords(w string, encode func(string) string) []string {
	if w == "" {
		return nil
	}
	return []string{encode(w)}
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
