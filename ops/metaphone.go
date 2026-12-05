package ops

import "strings"

func metaphone(w string) string {
	if len(w) == 1 {
		return w
	}
	in := []byte(w)
	var local []byte
	switch in[0] {
	case 'K', 'G', 'P':
		if in[1] == 'N' {
			local = in[1:]
		} else {
			local = in
		}
	case 'A':
		if in[1] == 'E' {
			local = in[1:]
		} else {
			local = in
		}
	case 'W':
		switch in[1] {
		case 'R':
			local = in[1:]
		case 'H':
			local = append([]byte{}, in[1:]...)
			local[0] = 'W'
		default:
			local = in
		}
	case 'X':
		in[0] = 'S'
		local = in
	default:
		local = in
	}
	n := len(local)
	at := func(i int) byte {
		if i < 0 || i >= n {
			return 0
		}
		return local[i]
	}
	isLast := func(i int) bool { return i+1 == n }
	next := func(i int, c byte) bool { return i >= 0 && i < n-1 && local[i+1] == c }
	prev := func(i int, c byte) bool { return i > 0 && i < n && local[i-1] == c }
	region := func(i int, t string) bool { return i >= 0 && i+len(t) <= n && string(local[i:i+len(t)]) == t }
	vowel := func(i int) bool { return strings.IndexByte("AEIOU", at(i)) >= 0 && at(i) != 0 }
	frontV := func(i int) bool { return at(i) != 0 && strings.IndexByte("EIY", at(i)) >= 0 }
	var code []byte
	for i := 0; len(code) < 4 && i < n; i++ {
		c := local[i]
		if c != 'C' && prev(i, c) {
			continue
		}
		switch c {
		case 'A', 'E', 'I', 'O', 'U':
			if i == 0 {
				code = append(code, c)
			}
		case 'B':
			if !prev(i, 'M') || !isLast(i) {
				code = append(code, c)
			}
		case 'C':
			switch {
			case prev(i, 'S') && !isLast(i) && frontV(i+1):
			case prev(i, 'S') && next(i, 'H'):
				code = append(code, 'K')
			case region(i, "CIA") || next(i, 'H'):
				code = append(code, 'X')
			case !isLast(i) && frontV(i+1):
				code = append(code, 'S')
			default:
				code = append(code, 'K')
			}
		case 'D':
			if !isLast(i+1) && next(i, 'G') && frontV(i+2) {
				code = append(code, 'J')
				i += 2
			} else {
				code = append(code, 'T')
			}
		case 'G':
			switch {
			case isLast(i+1) && next(i, 'H'):
			case !isLast(i+1) && next(i, 'H') && !vowel(i+2):
			case i > 0 && (region(i, "GN") || region(i, "GNED")):
			default:
				hard := prev(i, 'G')
				if !isLast(i) && frontV(i+1) && !hard {
					code = append(code, 'J')
				} else {
					code = append(code, 'K')
				}
			}
		case 'H':
			switch {
			case isLast(i):
			case i > 0 && strings.IndexByte("CSPTG", local[i-1]) >= 0:
			case vowel(i + 1):
				code = append(code, 'H')
			}
		case 'F', 'J', 'L', 'M', 'N', 'R':
			code = append(code, c)
		case 'K':
			if i == 0 || !prev(i, 'C') {
				code = append(code, c)
			}
		case 'P':
			if next(i, 'H') {
				code = append(code, 'F')
			} else {
				code = append(code, c)
			}
		case 'Q':
			code = append(code, 'K')
		case 'S':
			if region(i, "SH") || region(i, "SIO") || region(i, "SIA") {
				code = append(code, 'X')
			} else {
				code = append(code, 'S')
			}
		case 'T':
			switch {
			case region(i, "TIA") || region(i, "TIO"):
				code = append(code, 'X')
			case region(i, "TCH"):
			case region(i, "TH"):
				code = append(code, '0')
			default:
				code = append(code, 'T')
			}
		case 'V':
			code = append(code, 'F')
		case 'W', 'Y':
			if !isLast(i) && vowel(i+1) {
				code = append(code, c)
			}
		case 'X':
			code = append(code, 'K', 'S')
		case 'Z':
			code = append(code, 'S')
		}
		if len(code) > 4 {
			code = code[:4]
		}
	}
	return string(code)
}
