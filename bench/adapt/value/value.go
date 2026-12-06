// Package value is what the adapters share: the inputs that Prepare decodes from a case, outside the timed calls,
// and the results Run gives, which marshal to the fields of the case.
package value

import (
	"encoding/json"
	"math"
	"strconv"
	"unicode/utf8"
)

func Param(c map[string]any, k string) any {
	p, _ := c["params"].(map[string]any)
	return p[k]
}

func Str(v any) string {
	s, _ := v.(string)
	return s
}

func Strs(v any) []string {
	l, _ := v.([]any)
	out := make([]string, len(l))
	for i, x := range l {
		out[i] = Str(x)
	}
	return out
}

// Number reads a JSON number of a case (internal/casejson keeps its text), or def when there is none.
func Number(v any, def float64) float64 {
	n, ok := v.(json.Number)
	if !ok {
		return def
	}
	f, err := n.Float64()
	if err != nil {
		panic(err)
	}
	return f
}

// Pair is a compareStrings case.
type Pair struct{ Metric, Unit, Preprocess, A, B string }

func PreparePair(c map[string]any) any {
	return Pair{
		Metric: Str(Param(c, "metric")), Unit: Str(Param(c, "unit")), Preprocess: Str(Param(c, "preprocess")),
		A: Str(c["a"]), B: Str(c["b"]),
	}
}

// Scores is a compareStrings result; a metric without a distance has HasDistance false.
type Scores struct {
	Distance    int
	HasDistance bool
	Similarity  float64
}

func (s Scores) MarshalJSON() ([]byte, error) {
	m := map[string]any{"similarity": s.Similarity}
	if s.HasDistance {
		m["distance"] = s.Distance
	}
	return json.Marshal(m)
}

// FromDistance is the contract's similarity of a distance: 1 - distance / the longer length (the sum of the
// lengths for indel), in code points.
func FromDistance(metric, a, b string, d int) Scores {
	la, lb := utf8.RuneCountInString(a), utf8.RuneCountInString(b)
	most := max(la, lb)
	if metric == "indel" {
		most = la + lb
	}
	s := 1.0
	if most > 0 {
		s = 1 - float64(d)/float64(most)
	}
	return Scores{Distance: d, HasDistance: true, Similarity: Round(s)}
}

// Round rounds to 6 places as Python's round does (correctly rounded, halves to even), which is how RapidFuzz's
// expected values were rounded: math.Round except within 1e-6 of a half, where the decimal text decides.
func Round(x float64) float64 {
	y := x * 1e6
	if f := y - math.Floor(y); math.Abs(f-0.5) > 1e-6 {
		return math.Round(y) / 1e6
	}
	var buf [32]byte
	r, _ := strconv.ParseFloat(string(strconv.AppendFloat(buf[:0], x, 'f', 6, 64)), 64)
	return r
}

// Name is an encodePhonetic case.
type Name struct{ Algorithm, Value string }

func PrepareName(c map[string]any) any {
	return Name{Algorithm: Str(Param(c, "algorithm")), Value: Str(c["value"])}
}

// Codes is an encodePhonetic result.
type Codes []string

func (c Codes) MarshalJSON() ([]byte, error) {
	if c == nil {
		c = Codes{}
	}
	return json.Marshal(map[string][]string{"codes": c})
}

// One is the codes of a library that gives one code, none for an empty code.
func One(code string) Codes {
	if code == "" {
		return Codes{}
	}
	return Codes{code}
}
