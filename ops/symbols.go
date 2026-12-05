package ops

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/rivo/uniseg"

	"github.com/ZhijieGears/fuzzymatch/gen"
)

const firstCluster = unicode.MaxRune + 1

type Encoder struct {
	grapheme   bool
	preprocess bool
	ids        map[string]rune
	clusters   []string
	next       rune
}

func NewEncoder(unit gen.Unit, preprocess gen.Preprocess) *Encoder {
	return &Encoder{grapheme: unit == gen.UnitGrapheme, preprocess: preprocess == gen.PreprocessDefault}
}

func (e *Encoder) Encode(s string) []rune {
	return e.AppendEncoded(make([]rune, 0, utf8.RuneCountInString(s)), s)
}

func (e *Encoder) AppendEncoded(out []rune, s string) []rune {
	if e.preprocess && !e.grapheme {
		return appendDefaultProcess(out, s)
	}
	if e.preprocess {
		s = DefaultProcess(s)
	}
	if !e.grapheme {
		for _, r := range s {
			out = append(out, r)
		}
		return out
	}
	state := -1
	for len(s) > 0 {
		var c string
		c, s, _, state = uniseg.FirstGraphemeClusterInString(s, state)
		out = append(out, e.symbol(c))
	}
	return out
}

func (e *Encoder) symbol(c string) rune {
	if r := []rune(c); len(r) == 1 {
		return r[0]
	}
	if e.ids == nil {
		e.ids = map[string]rune{}
	}
	id, ok := e.ids[c]
	if !ok {
		id = firstCluster + e.next
		e.next++
		e.ids[c] = id
		e.clusters = append(e.clusters, c)
	}
	return id
}

func (e *Encoder) text(r rune) string {
	if r >= firstCluster {
		return e.clusters[r-firstCluster]
	}
	return string(r)
}

func (e *Encoder) isSpace(r rune) bool {
	if r >= firstCluster {
		return strings.TrimFunc(e.clusters[r-firstCluster], isSpace) == ""
	}
	return isSpace(r)
}

// less orders symbol sequences as Python 3.14 orders strings, or tuples of grapheme clusters.
func (e *Encoder) less(a, b []rune) bool {
	for i := range min(len(a), len(b)) {
		if a[i] == b[i] {
			continue
		}
		if a[i] < firstCluster && b[i] < firstCluster {
			return a[i] < b[i]
		}
		return e.text(a[i]) < e.text(b[i])
	}
	return len(a) < len(b)
}

// isSpace is Python 3.14's str.isspace for one code point: Go's white space and the separators U+001C to U+001F.
func isSpace(r rune) bool {
	if r < utf8.RuneSelf {
		return r == ' ' || r >= '\t' && r <= '\r' || r >= 0x1C && r <= 0x1F
	}
	return unicode.IsSpace(r)
}

func appendDefaultProcess(out []rune, s string) []rune {
	start := len(out)
	for _, r := range s {
		switch {
		case r < utf8.RuneSelf:
			switch {
			case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
				out = append(out, r)
			case r >= 'A' && r <= 'Z':
				out = append(out, r+'a'-'A')
			case len(out) > start:
				out = append(out, ' ')
			}
		case unicode.IsLetter(r) || unicode.IsNumber(r):
			out = append(out, unicode.ToLower(r))
		case len(out) > start:
			out = append(out, ' ')
		}
	}
	for len(out) > start && out[len(out)-1] == ' ' {
		out = out[:len(out)-1]
	}
	return out
}

// DefaultProcess is RapidFuzz 3.14's utils.default_process.
func DefaultProcess(s string) string {
	b := make([]rune, 0, len(s))
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			b = append(b, unicode.ToLower(r))
		} else {
			b = append(b, ' ')
		}
	}
	return strings.Trim(string(b), " ")
}
