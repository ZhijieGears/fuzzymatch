package ops

import (
	"slices"

	"github.com/ZhijieGears/fuzzymatch/gen"
)

type MatchOptions struct {
	Metric gen.Metric
	Limit  int
	Cutoff float64
}

// Match scores each query against every choice, keeping the query's and each choice's pattern bit vectors and
// tokens across the pairs as RapidFuzz 3.14's process.extract keeps them in its cached scorers.
func (e *Encoder) Match(o MatchOptions, queries, choices []string) []gen.MatchResult {
	size := 0
	for _, c := range choices {
		size += len(c)
	}
	buf := make([]rune, 0, size)
	ends := make([]int, len(choices))
	for i, c := range choices {
		buf = e.AppendEncoded(buf, c)
		ends[i] = len(buf)
	}
	var cs []text
	if tokenMetric(o.Metric) {
		mem := new(arena)
		cs = make([]text, len(choices))
		start := 0
		for i, end := range ends {
			cs[i] = text{e: e, s: buf[start:end:end], mem: mem}
			start = end
		}
	}
	var one text
	choice := func(i int) *text {
		if cs != nil {
			return &cs[i]
		}
		if one.pmBuilt {
			one.pm.clear(one.s)
			one.pmBuilt = false
		}
		start := 0
		if i > 0 {
			start = ends[i-1]
		}
		one.e, one.s = e, buf[start:ends[i]:ends[i]]
		return &one
	}
	out := make([]gen.MatchResult, len(queries))
	for qi, q := range queries {
		qt := newText(e, e.Encode(q))
		best := top{limit: o.Limit}
		for i := range ends {
			c := choice(i)
			if below(bound(o.Metric, len(qt.s), len(c.s)), o.Cutoff) {
				continue
			}
			if _, _, s := qt.score(o.Metric, c); round(s) >= o.Cutoff {
				best.add(gen.Match{Index: i, Similarity: round(s)})
			}
		}
		out[qi] = gen.MatchResult{Matches: best.sorted()}
	}
	return out
}

func tokenMetric(m gen.Metric) bool {
	switch m {
	case gen.MetricTokenSortRatio, gen.MetricTokenSetRatio, gen.MetricTokenRatio, gen.MetricPartialTokenSortRatio,
		gen.MetricPartialTokenSetRatio, gen.MetricPartialTokenRatio, gen.MetricWratio:
		return true
	case gen.MetricLevenshtein, gen.MetricDamerauLevenshtein, gen.MetricOsa, gen.MetricHamming, gen.MetricLcs,
		gen.MetricIndel, gen.MetricJaro, gen.MetricJaroWinkler, gen.MetricRatio, gen.MetricPartialRatio:
	}
	return false
}

type top struct {
	limit int
	ms    []gen.Match
}

func (t *top) add(m gen.Match) {
	if len(t.ms) == t.limit && m.Similarity <= t.ms[len(t.ms)-1].Similarity {
		return
	}
	i, _ := slices.BinarySearchFunc(t.ms, m.Similarity, func(x gen.Match, s float64) int {
		if x.Similarity >= s {
			return -1
		}
		return 1
	})
	if len(t.ms) == t.limit {
		t.ms = t.ms[:len(t.ms)-1]
	}
	t.ms = slices.Insert(t.ms, i, m)
}

func (t *top) sorted() []gen.Match {
	if t.ms == nil {
		return []gen.Match{}
	}
	return t.ms
}
