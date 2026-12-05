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

func lit(from, to string) caverRule   { return caverRule{caverAll, from, to} }
func start(from, to string) caverRule { return caverRule{caverStart, from, to} }
func end(from, to string) caverRule   { return caverRule{caverEnd, from, to} }
func run(from, to string) caverRule   { return caverRule{caverRun, from, to} }

var caverphoneRules = []caverRule{
	end("e", ""),
	start("cough", "cou2f"), start("rough", "rou2f"), start("tough", "tou2f"), start("enough", "enou2f"),
	start("trough", "trou2f"), start("gn", "2n"), end("mb", "m2"),
	lit("cq", "2q"), lit("ci", "si"), lit("ce", "se"), lit("cy", "sy"), lit("tch", "2ch"),
	lit("c", "k"), lit("q", "k"), lit("x", "k"), lit("v", "f"), lit("dg", "2g"),
	lit("tio", "sio"), lit("tia", "sia"), lit("d", "t"), lit("ph", "fh"), lit("b", "p"),
	lit("sh", "s2"), lit("z", "s"),
	{caverVowelHead, "", "A"},
	{caverVowel, "", "3"},
	lit("j", "y"), start("y3", "Y3"), start("y", "A"), lit("y", "3"),
	lit("3gh3", "3kh3"), lit("gh", "22"), lit("g", "k"),
	run("s", "S"), run("t", "T"), run("p", "P"), run("k", "K"), run("f", "F"), run("m", "M"), run("n", "N"),
	lit("w3", "W3"), lit("wh3", "Wh3"), end("w", "3"), lit("w", "2"),
	start("h", "A"), lit("h", "2"),
	lit("r3", "R3"), end("r", "3"), lit("r", "2"),
	lit("l3", "L3"), end("l", "3"), lit("l", "2"),
	lit("2", ""), end("3", "A"), lit("3", ""),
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
