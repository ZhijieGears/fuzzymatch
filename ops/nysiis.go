package ops

import "strings"

func nysiisVowel(c byte) bool { return c == 'A' || c == 'E' || c == 'I' || c == 'O' || c == 'U' }

func nysiis(w string) string {
	s := letters(w)
	for _, r := range []struct{ from, to string }{{"MAC", "MCC"}, {"KN", "NN"}, {"K", "C"}, {"PH", "FF"}, {"PF", "FF"}, {"SCH", "SSS"}} {
		if strings.HasPrefix(s, r.from) {
			s = r.to + s[len(r.from):]
		}
	}
	for _, suf := range []string{"EE", "IE"} {
		if strings.HasSuffix(s, suf) {
			s = s[:len(s)-2] + "Y"
			break
		}
	}
	for _, suf := range []string{"DT", "RT", "RD", "NT", "ND"} {
		if strings.HasSuffix(s, suf) {
			s = s[:len(s)-2] + "D"
			break
		}
	}
	chars := []byte(s)
	key := []byte{chars[0]}
	for i := 1; i < len(chars); i++ {
		next, aNext := byte(' '), byte(' ')
		if i < len(chars)-1 {
			next = chars[i+1]
		}
		if i < len(chars)-2 {
			aNext = chars[i+2]
		}
		prev, cur := chars[i-1], chars[i]
		var t []byte
		switch {
		case cur == 'E' && next == 'V':
			t = []byte("AF")
		case nysiisVowel(cur):
			t = []byte("A")
		case cur == 'Q':
			t = []byte("G")
		case cur == 'Z':
			t = []byte("S")
		case cur == 'M':
			t = []byte("N")
		case cur == 'K' && next == 'N':
			t = []byte("NN")
		case cur == 'K':
			t = []byte("C")
		case cur == 'S' && next == 'C' && aNext == 'H':
			t = []byte("SSS")
		case cur == 'P' && next == 'H':
			t = []byte("FF")
		case cur == 'H' && (!nysiisVowel(prev) || !nysiisVowel(next)):
			t = []byte{prev}
		case cur == 'W' && nysiisVowel(prev):
			t = []byte{prev}
		default:
			t = []byte{cur}
		}
		copy(chars[i:], t)
		if chars[i] != chars[i-1] {
			key = append(key, chars[i])
		}
	}
	if len(key) > 1 {
		last := key[len(key)-1]
		if last == 'S' {
			key = key[:len(key)-1]
			last = key[len(key)-1]
		}
		if len(key) > 2 && key[len(key)-2] == 'A' && last == 'Y' {
			key = append(key[:len(key)-2], 'Y')
		}
		if last == 'A' {
			key = key[:len(key)-1]
		}
	}
	return string(key[:min(6, len(key))])
}
