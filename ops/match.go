package ops

import (
	"cmp"
	"slices"

	"github.com/ZhijieGears/fuzzymatch/gen"
)

type MatchOptions struct {
	Metric gen.Metric
	Limit  int
	Cutoff float64
}

func (e *Encoder) Match(o MatchOptions, queries, choices []string) []gen.MatchResult {
	cs := make([][]rune, len(choices))
	for i, c := range choices {
		cs[i] = e.Encode(c)
	}
	out := make([]gen.MatchResult, len(queries))
	for qi, q := range queries {
		qs := e.Encode(q)
		ms := []gen.Match{}
		for i, c := range cs {
			if s := e.Similarity(o.Metric, qs, c); s >= o.Cutoff {
				ms = append(ms, gen.Match{Index: i, Similarity: s})
			}
		}
		slices.SortStableFunc(ms, func(x, y gen.Match) int { return cmp.Compare(y.Similarity, x.Similarity) })
		if len(ms) > o.Limit {
			ms = ms[:o.Limit]
		}
		out[qi] = gen.MatchResult{Matches: ms}
	}
	return out
}
