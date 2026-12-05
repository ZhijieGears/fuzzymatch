package ops

import (
	"regexp"
	"strings"
)

type caverRule struct {
	re   *regexp.Regexp
	from string
	to   string
}

func caverRe(re, to string) caverRule    { return caverRule{re: regexp.MustCompile(re), to: to} }
func caverLit(from, to string) caverRule { return caverRule{from: from, to: to} }

var caverphoneRules = []caverRule{
	caverRe("e$", ""),
	caverRe("^cough", "cou2f"), caverRe("^rough", "rou2f"), caverRe("^tough", "tou2f"), caverRe("^enough", "enou2f"),
	caverRe("^trough", "trou2f"), caverRe("^gn", "2n"), caverRe("mb$", "m2"),
	caverLit("cq", "2q"), caverLit("ci", "si"), caverLit("ce", "se"), caverLit("cy", "sy"), caverLit("tch", "2ch"),
	caverLit("c", "k"), caverLit("q", "k"), caverLit("x", "k"), caverLit("v", "f"), caverLit("dg", "2g"),
	caverLit("tio", "sio"), caverLit("tia", "sia"), caverLit("d", "t"), caverLit("ph", "fh"), caverLit("b", "p"),
	caverLit("sh", "s2"), caverLit("z", "s"),
	caverRe("^[aeiou]", "A"), caverRe("[aeiou]", "3"),
	caverLit("j", "y"), caverRe("^y3", "Y3"), caverRe("^y", "A"), caverLit("y", "3"),
	caverLit("3gh3", "3kh3"), caverLit("gh", "22"), caverLit("g", "k"),
	caverRe("s+", "S"), caverRe("t+", "T"), caverRe("p+", "P"), caverRe("k+", "K"), caverRe("f+", "F"),
	caverRe("m+", "M"), caverRe("n+", "N"),
	caverLit("w3", "W3"), caverLit("wh3", "Wh3"), caverRe("w$", "3"), caverLit("w", "2"),
	caverRe("^h", "A"), caverLit("h", "2"),
	caverLit("r3", "R3"), caverRe("r$", "3"), caverLit("r", "2"),
	caverLit("l3", "L3"), caverRe("l$", "3"), caverLit("l", "2"),
	caverLit("2", ""), caverRe("3$", "A"), caverLit("3", ""),
}

func caverphone2(w string) string {
	s := strings.ToLower(letters(w))
	for _, r := range caverphoneRules {
		if r.re != nil {
			s = r.re.ReplaceAllString(s, r.to)
		} else {
			s = strings.ReplaceAll(s, r.from, r.to)
		}
	}
	return (s + "1111111111")[:10]
}
