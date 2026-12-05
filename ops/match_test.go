package ops

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/ZhijieGears/fuzzymatch/gen"
)

func TestMatchScoresAsCompare(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	alphabets := []string{"ab ", "abcdef  ", "aábcç日本  ", "abcdefghijklmnopqrstuvwxyz     "}
	random := func() string {
		al := []rune(alphabets[rng.IntN(len(alphabets))])
		var b strings.Builder
		for range []int{rng.IntN(9), rng.IntN(70), 60 + rng.IntN(100)}[rng.IntN(3)] {
			b.WriteRune(al[rng.IntN(len(al))])
		}
		return b.String()
	}
	var queries, choices []string
	for range 25 {
		queries, choices = append(queries, random()), append(choices, random())
	}
	for _, m := range gen.Metric("").AllValues() {
		for _, unit := range gen.Unit("").AllValues() {
			for _, cutoff := range []float64{0, 0.6} {
				res := NewEncoder(unit, gen.PreprocessNone).Match(MatchOptions{Metric: m, Limit: len(choices), Cutoff: cutoff}, queries, choices)
				for qi, r := range res {
					got := map[int]float64{}
					for _, x := range r.Matches {
						got[x.Index] = x.Similarity
					}
					for ci, c := range choices {
						want := NewEncoder(unit, gen.PreprocessNone).Compare(m, queries[qi], c).Similarity
						if s, ok := got[ci]; ok != (want >= cutoff) || ok && s != want {
							t.Errorf("%s %s cutoff %v %q %q: match %v (%v), compare %v", m, unit, cutoff, queries[qi], c, s, ok, want)
						}
					}
				}
			}
		}
	}
}
