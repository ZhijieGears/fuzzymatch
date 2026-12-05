package ops

import (
	"slices"
	"strings"
)

type dmResult struct{ primary, alternate []byte }

func (r *dmResult) appendP(s string) {
	r.primary = append(r.primary, s[:min(len(s), 4-len(r.primary))]...)
}

func (r *dmResult) appendA(s string) {
	r.alternate = append(r.alternate, s[:min(len(s), 4-len(r.alternate))]...)
}

func (r *dmResult) add(p string, a ...string) {
	r.appendP(p)
	if len(a) > 0 {
		r.appendA(a[0])
	} else {
		r.appendA(p)
	}
}

func (r *dmResult) complete() bool { return len(r.primary) >= 4 && len(r.alternate) >= 4 }

type dmValue []rune

func (v dmValue) at(i int) rune {
	if i < 0 || i >= len(v) {
		return 0
	}
	return v[i]
}

func (v dmValue) has(start, length int, options ...string) bool {
	if start < 0 || start+length > len(v) {
		return false
	}
	return slices.Contains(options, string(v[start:start+length]))
}

func dmVowel(c rune) bool { return c != 0 && strings.ContainsRune("AEIOUY", c) }

func doubleMetaphone(w string) []string {
	v := dmValue([]rune(w))
	n := len(v)
	slavo := strings.ContainsAny(w, "WK") || strings.Contains(w, "CZ") || strings.Contains(w, "WITZ")
	r := &dmResult{}
	i := 0
	for _, s := range []string{"GN", "KN", "PN", "WR", "PS"} {
		if strings.HasPrefix(w, s) {
			i = 1
		}
	}
	vanVon := v.has(0, 4, "VAN ", "VON ")
	sch := v.has(0, 3, "SCH")
	for !r.complete() && i <= n-1 {
		switch c := v[i]; c {
		case 'A', 'E', 'I', 'O', 'U', 'Y':
			if i == 0 {
				r.add("A")
			}
			i++
		case 'B':
			r.add("P")
			i += skip(v.at(i+1) == 'B')
		case 'Ç':
			r.add("S")
			i++
		case 'C':
			i = dmC(v, r, i, vanVon, sch)
		case 'D':
			switch {
			case v.has(i, 2, "DG") && v.has(i+2, 1, "I", "E", "Y"):
				r.add("J")
				i += 3
			case v.has(i, 2, "DG"):
				r.add("TK")
				i += 2
			case v.has(i, 2, "DT", "DD"):
				r.add("T")
				i += 2
			default:
				r.add("T")
				i++
			}
		case 'F':
			r.add("F")
			i += skip(v.at(i+1) == 'F')
		case 'G':
			i = dmG(v, r, i, slavo, vanVon, sch)
		case 'H':
			if (i == 0 || dmVowel(v.at(i-1))) && dmVowel(v.at(i+1)) {
				r.add("H")
				i += 2
			} else {
				i++
			}
		case 'J':
			i = dmJ(v, r, i, slavo)
		case 'K':
			r.add("K")
			i += skip(v.at(i+1) == 'K')
		case 'L':
			if v.at(i+1) == 'L' {
				if i == n-3 && v.has(i-1, 4, "ILLO", "ILLA", "ALLE") ||
					(v.has(n-2, 2, "AS", "OS") || v.has(n-1, 1, "A", "O")) && v.has(i-1, 4, "ALLE") {
					r.appendP("L")
				} else {
					r.add("L")
				}
				i += 2
			} else {
				r.add("L")
				i++
			}
		case 'M':
			r.add("M")
			i += skip(v.at(i+1) == 'M' || v.has(i-1, 3, "UMB") && (i+1 == n-1 || v.has(i+2, 2, "ER")))
		case 'N':
			r.add("N")
			i += skip(v.at(i+1) == 'N')
		case 'P':
			if v.at(i+1) == 'H' {
				r.add("F")
				i += 2
			} else {
				r.add("P")
				i += skip(v.has(i+1, 1, "P", "B"))
			}
		case 'Q':
			r.add("K")
			i += skip(v.at(i+1) == 'Q')
		case 'R':
			if i == n-1 && !slavo && v.has(i-2, 2, "IE") && !v.has(i-4, 2, "ME", "MA") {
				r.appendA("R")
			} else {
				r.add("R")
			}
			i += skip(v.at(i+1) == 'R')
		case 'S':
			i = dmS(v, r, i, slavo)
		case 'T':
			switch {
			case v.has(i, 4, "TION") || v.has(i, 3, "TIA", "TCH"):
				r.add("X")
				i += 3
			case v.has(i, 2, "TH") || v.has(i, 3, "TTH"):
				if v.has(i+2, 2, "OM", "AM") || vanVon || sch {
					r.add("T")
				} else {
					r.add("0", "T")
				}
				i += 2
			default:
				r.add("T")
				i += skip(v.has(i+1, 1, "T", "D"))
			}
		case 'V':
			r.add("F")
			i += skip(v.at(i+1) == 'V')
		case 'W':
			switch {
			case v.has(i, 2, "WR"):
				r.add("R")
				i += 2
			case i == 0 && (dmVowel(v.at(i+1)) || v.has(i, 2, "WH")):
				if dmVowel(v.at(i + 1)) {
					r.add("A", "F")
				} else {
					r.add("A")
				}
				i++
			case i == n-1 && dmVowel(v.at(i-1)) || v.has(i-1, 5, "EWSKI", "EWSKY", "OWSKI", "OWSKY") || sch:
				r.appendA("F")
				i++
			case v.has(i, 4, "WICZ", "WITZ"):
				r.add("TS", "FX")
				i += 4
			default:
				i++
			}
		case 'X':
			if i == 0 {
				r.add("S")
				i++
			} else {
				if i != n-1 || !v.has(i-3, 3, "IAU", "EAU") && !v.has(i-2, 2, "AU", "OU") {
					r.add("KS")
				}
				i += skip(v.has(i+1, 1, "C", "X"))
			}
		case 'Z':
			if v.at(i+1) == 'H' {
				r.add("J")
				i += 2
			} else {
				if v.has(i+1, 2, "ZO", "ZI", "ZA") || slavo && i > 0 && v.at(i-1) != 'T' {
					r.add("S", "TS")
				} else {
					r.add("S")
				}
				i += skip(v.at(i+1) == 'Z')
			}
		default:
			i++
		}
	}
	return []string{string(r.primary), string(r.alternate)}
}

func skip(double bool) int {
	if double {
		return 2
	}
	return 1
}

func dmC(v dmValue, r *dmResult, i int, vanVon, sch bool) int {
	n := len(v)
	c0 := v.has(i, 4, "CHIA") || i > 1 && !dmVowel(v.at(i-2)) && v.has(i-1, 3, "ACH") &&
		(v.at(i+2) != 'I' && v.at(i+2) != 'E' || v.has(i-2, 6, "BACHER", "MACHER"))
	switch {
	case c0:
		r.add("K")
		return i + 2
	case i == 0 && v.has(i, 6, "CAESAR"):
		r.add("S")
		return i + 2
	case v.has(i, 2, "CH"):
		switch {
		case i > 0 && v.has(i, 4, "CHAE"):
			r.add("K", "X")
		case i == 0 && (v.has(i+1, 5, "HARAC", "HARIS") || v.has(i+1, 3, "HOR", "HYM", "HIA", "HEM")) && !v.has(0, 5, "CHORE"):
			r.add("K")
		case vanVon || sch || v.has(i-2, 6, "ORCHES", "ARCHIT", "ORCHID") || v.has(i+2, 1, "T", "S") ||
			(v.has(i-1, 1, "A", "O", "U", "E") || i == 0) &&
				(v.has(i+2, 1, "L", "R", "N", "M", "B", "H", "F", "V", "W", " ") || i+1 == n-1):
			r.add("K")
		case i > 0 && v.has(0, 2, "MC"):
			r.add("K")
		case i > 0:
			r.add("X", "K")
		default:
			r.add("X")
		}
		return i + 2
	case v.has(i, 2, "CZ") && !v.has(i-2, 4, "WICZ"):
		r.add("S", "X")
		return i + 2
	case v.has(i+1, 3, "CIA"):
		r.add("X")
		return i + 3
	case v.has(i, 2, "CC") && (i != 1 || v.at(0) != 'M'):
		if v.has(i+2, 1, "I", "E", "H") && !v.has(i+2, 2, "HU") {
			if i == 1 && v.at(i-1) == 'A' || v.has(i-1, 5, "UCCEE", "UCCES") {
				r.add("KS")
			} else {
				r.add("X")
			}
			return i + 3
		}
		r.add("K")
		return i + 2
	case v.has(i, 2, "CK", "CG", "CQ"):
		r.add("K")
		return i + 2
	case v.has(i, 2, "CI", "CE", "CY"):
		if v.has(i, 3, "CIO", "CIE", "CIA") {
			r.add("S", "X")
		} else {
			r.add("S")
		}
		return i + 2
	}
	r.add("K")
	switch {
	case v.has(i+1, 2, " C", " Q", " G"):
		return i + 3
	case v.has(i+1, 1, "C", "K", "Q") && !v.has(i+1, 2, "CE", "CI"):
		return i + 2
	}
	return i + 1
}

func dmG(v dmValue, r *dmResult, i int, slavo, vanVon, sch bool) int {
	switch {
	case v.at(i+1) == 'H':
		switch {
		case i > 0 && !dmVowel(v.at(i-1)):
			r.add("K")
		case i == 0:
			if v.at(i+2) == 'I' {
				r.add("J")
			} else {
				r.add("K")
			}
		case i > 1 && v.has(i-2, 1, "B", "H", "D") || i > 2 && v.has(i-3, 1, "B", "H", "D") || i > 3 && v.has(i-4, 1, "B", "H"):
		case i > 2 && v.at(i-1) == 'U' && v.has(i-3, 1, "C", "G", "L", "R", "T"):
			r.add("F")
		case i > 0 && v.at(i-1) != 'I':
			r.add("K")
		}
		return i + 2
	case v.at(i+1) == 'N':
		switch {
		case i == 1 && dmVowel(v.at(0)) && !slavo:
			r.add("KN", "N")
		case !v.has(i+2, 2, "EY") && v.at(i+1) != 'Y' && !slavo:
			r.add("N", "KN")
		default:
			r.add("KN")
		}
		return i + 2
	case v.has(i+1, 2, "LI") && !slavo:
		r.add("KL", "L")
		return i + 2
	case i == 0 && (v.at(i+1) == 'Y' || v.has(i+1, 2, "ES", "EP", "EB", "EL", "EY", "IB", "IL", "IN", "IE", "EI", "ER")):
		r.add("K", "J")
		return i + 2
	case (v.has(i+1, 2, "ER") || v.at(i+1) == 'Y') && !v.has(0, 6, "DANGER", "RANGER", "MANGER") &&
		!v.has(i-1, 1, "E", "I") && !v.has(i-1, 3, "RGY", "OGY"):
		r.add("K", "J")
		return i + 2
	case v.has(i+1, 1, "E", "I", "Y") || v.has(i-1, 4, "AGGI", "OGGI"):
		switch {
		case vanVon || sch || v.has(i+1, 2, "ET"):
			r.add("K")
		case v.has(i+1, 3, "IER"):
			r.add("J")
		default:
			r.add("J", "K")
		}
		return i + 2
	}
	r.add("K")
	return i + skip(v.at(i+1) == 'G')
}

func dmJ(v dmValue, r *dmResult, i int, slavo bool) int {
	n := len(v)
	if v.has(i, 4, "JOSE") || v.has(0, 4, "SAN ") {
		if i == 0 && v.at(i+4) == ' ' || n == 4 || v.has(0, 4, "SAN ") {
			r.add("H")
		} else {
			r.add("J", "H")
		}
		return i + 1
	}
	switch {
	case i == 0 && !v.has(i, 4, "JOSE"):
		r.add("J", "A")
	case dmVowel(v.at(i-1)) && !slavo && (v.at(i+1) == 'A' || v.at(i+1) == 'O'):
		r.add("J", "H")
	case i == n-1:
		r.add("J", "")
	case !v.has(i+1, 1, "L", "T", "K", "S", "N", "M", "B", "Z") && !v.has(i-1, 1, "S", "K", "L"):
		r.add("J")
	}
	return i + skip(v.at(i+1) == 'J')
}

func dmS(v dmValue, r *dmResult, i int, slavo bool) int {
	n := len(v)
	switch {
	case v.has(i-1, 3, "ISL", "YSL"):
		return i + 1
	case i == 0 && v.has(i, 5, "SUGAR"):
		r.add("X", "S")
		return i + 1
	case v.has(i, 2, "SH"):
		if v.has(i+1, 4, "HEIM", "HOEK", "HOLM", "HOLZ") {
			r.add("S")
		} else {
			r.add("X")
		}
		return i + 2
	case v.has(i, 3, "SIO", "SIA") || v.has(i, 4, "SIAN"):
		if slavo {
			r.add("S")
		} else {
			r.add("S", "X")
		}
		return i + 3
	case i == 0 && v.has(i+1, 1, "M", "N", "L", "W") || v.has(i+1, 1, "Z"):
		r.add("S", "X")
		return i + skip(v.has(i+1, 1, "Z"))
	case v.has(i, 2, "SC"):
		switch {
		case v.at(i+2) == 'H':
			switch {
			case v.has(i+3, 2, "ER", "EN"):
				r.add("X", "SK")
			case v.has(i+3, 2, "OO", "UY", "ED", "EM"):
				r.add("SK")
			case i == 0 && !dmVowel(v.at(3)) && v.at(3) != 'W':
				r.add("X", "S")
			default:
				r.add("X")
			}
		case v.has(i+2, 1, "I", "E", "Y"):
			r.add("S")
		default:
			r.add("SK")
		}
		return i + 3
	}
	if i == n-1 && v.has(i-2, 2, "AI", "OI") {
		r.appendA("S")
	} else {
		r.add("S")
	}
	return i + skip(v.has(i+1, 1, "S", "Z"))
}
