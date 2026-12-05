package ops

import "strings"

type caverKind int

const (
	caverAll caverKind = iota
	caverStart
	caverEnd
	caverRun
	caverVowel
	caverVowelHead
)

type caverRule struct {
	kind     caverKind
	from, to string
}

var caverphoneRules = []caverRule{
	{caverEnd, "e", ""},
	{caverStart, "cough", "cou2f"},
	{caverStart, "rough", "rou2f"},
	{caverStart, "tough", "tou2f"},
	{caverStart, "enough", "enou2f"},
	{caverStart, "trough", "trou2f"},
	{caverStart, "gn", "2n"},
	{caverEnd, "mb", "m2"},
	{caverAll, "cq", "2q"},
	{caverAll, "ci", "si"},
	{caverAll, "ce", "se"},
	{caverAll, "cy", "sy"},
	{caverAll, "tch", "2ch"},
	{caverAll, "c", "k"},
	{caverAll, "q", "k"},
	{caverAll, "x", "k"},
	{caverAll, "v", "f"},
	{caverAll, "dg", "2g"},
	{caverAll, "tio", "sio"},
	{caverAll, "tia", "sia"},
	{caverAll, "d", "t"},
	{caverAll, "ph", "fh"},
	{caverAll, "b", "p"},
	{caverAll, "sh", "s2"},
	{caverAll, "z", "s"},
	{caverVowelHead, "", "A"},
	{caverVowel, "", "3"},
	{caverAll, "j", "y"},
	{caverStart, "y3", "Y3"},
	{caverStart, "y", "A"},
	{caverAll, "y", "3"},
	{caverAll, "3gh3", "3kh3"},
	{caverAll, "gh", "22"},
	{caverAll, "g", "k"},
	{caverRun, "s", "S"},
	{caverRun, "t", "T"},
	{caverRun, "p", "P"},
	{caverRun, "k", "K"},
	{caverRun, "f", "F"},
	{caverRun, "m", "M"},
	{caverRun, "n", "N"},
	{caverAll, "w3", "W3"},
	{caverAll, "wh3", "Wh3"},
	{caverEnd, "w", "3"},
	{caverAll, "w", "2"},
	{caverStart, "h", "A"},
	{caverAll, "h", "2"},
	{caverAll, "r3", "R3"},
	{caverEnd, "r", "3"},
	{caverAll, "r", "2"},
	{caverAll, "l3", "L3"},
	{caverEnd, "l", "3"},
	{caverAll, "l", "2"},
	{caverAll, "2", ""},
	{caverEnd, "3", "A"},
	{caverAll, "3", ""},
}

func isVowel(c byte) bool { return c == 'a' || c == 'e' || c == 'i' || c == 'o' || c == 'u' }

func (r caverRule) apply(s string) string {
	switch r.kind {
	case caverAll:
		return strings.ReplaceAll(s, r.from, r.to)
	case caverStart:
		if rest, ok := strings.CutPrefix(s, r.from); ok {
			return r.to + rest
		}
	case caverEnd:
		if rest, ok := strings.CutSuffix(s, r.from); ok {
			return rest + r.to
		}
	case caverRun:
		if !strings.Contains(s, r.from) {
			return s
		}
		var b strings.Builder
		for i := 0; i < len(s); i++ {
			if s[i] != r.from[0] {
				b.WriteByte(s[i])
			} else if i == 0 || s[i-1] != r.from[0] {
				b.WriteString(r.to)
			}
		}
		return b.String()
	case caverVowel:
		if !strings.ContainsAny(s, "aeiou") {
			return s
		}
		b := []byte(s)
		for i, c := range b {
			if isVowel(c) {
				b[i] = r.to[0]
			}
		}
		return string(b)
	case caverVowelHead:
		if s != "" && isVowel(s[0]) {
			return r.to + s[1:]
		}
	}
	return s
}

func caverphone2(w string) string {
	s := strings.ToLower(letters(w))
	for _, r := range caverphoneRules {
		s = r.apply(s)
	}
	return (s + "1111111111")[:10]
}
