package ops

import "strings"

func cologne(w string) string {
	in := []byte(w)
	var out []byte
	var lastCode byte = '/'
	put := func(code byte) {
		if code != '-' && lastCode != code && (code != '0' || len(out) == 0) {
			out = append(out, code)
		}
		if code != '0' && code != '-' {
			lastCode = code
		}
	}
	has := func(set string, c byte) bool { return c != 0 && strings.IndexByte(set, c) >= 0 }
	var last byte = '-'
	for i, c := range in {
		var next byte = '-'
		if i+1 < len(in) {
			next = in[i+1]
		}
		if c < 'A' || c > 'Z' {
			continue
		}
		switch {
		case has("AEIJOUY", c):
			put('0')
		case c == 'B' || c == 'P' && next != 'H':
			put('1')
		case (c == 'D' || c == 'T') && !has("CSZ", next):
			put('2')
		case has("FPVW", c):
			put('3')
		case has("GKQ", c):
			put('4')
		case c == 'X' && !has("CKQ", last):
			put('4')
			put('8')
		case c == 'S' || c == 'Z':
			put('8')
		case c == 'C':
			switch {
			case len(out) == 0 && has("AHKLOQRUX", next):
				put('4')
			case len(out) == 0:
				put('8')
			case has("SZ", last) || !has("AHKOQUX", next):
				put('8')
			default:
				put('4')
			}
		case has("DTX", c):
			put('8')
		case c == 'R':
			put('7')
		case c == 'L':
			put('5')
		case c == 'M' || c == 'N':
			put('6')
		case c == 'H':
			put('-')
		}
		last = c
	}
	return string(out)
}
