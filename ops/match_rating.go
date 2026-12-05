package ops

import "strings"

func matchRating(w string) string {
	if len(w) == 1 {
		return ""
	}
	s := letters(w)
	first := s[0]
	s = strings.Map(func(r rune) rune {
		if strings.ContainsRune("AEIOU", r) {
			return -1
		}
		return r
	}, s)
	if strings.IndexByte("AEIOU", first) >= 0 {
		s = string(first) + s
	}
	if s == "" {
		return ""
	}
	for c := byte('B'); c <= 'Z'; c++ {
		if strings.IndexByte("AEIOU", c) >= 0 {
			continue
		}
		d := string([]byte{c, c})
		s = strings.ReplaceAll(s, d, string(c))
	}
	if len(s) > 6 {
		return s[:3] + s[len(s)-3:]
	}
	return s
}
