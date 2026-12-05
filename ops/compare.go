package ops

import (
	"strconv"

	"github.com/ZhijieGears/fuzzymatch/gen"
)

// round is Python 3.14's round(x, 6): the decimal nearest to the exact binary value, halves to the even digit.
func round(x float64) float64 {
	var buf [32]byte
	r, _ := strconv.ParseFloat(string(strconv.AppendFloat(buf[:0], x, 'f', 6, 64)), 64)
	return r
}

func (e *Encoder) Score(m gen.Metric, a, b []rune) (dist int, hasDist bool, sim float64) {
	longest := max(len(a), len(b))
	switch m {
	case gen.MetricLevenshtein:
		d := levenshtein(a, b)
		return d, true, normSim(d, longest)
	case gen.MetricDamerauLevenshtein:
		d := damerau(a, b)
		return d, true, normSim(d, longest)
	case gen.MetricOsa:
		d := osa(a, b)
		return d, true, normSim(d, longest)
	case gen.MetricHamming:
		d := hamming(a, b)
		return d, true, normSim(d, longest)
	case gen.MetricLcs:
		d := longest - lcsLen(a, b)
		return d, true, normSim(d, longest)
	case gen.MetricIndel:
		d := indel(a, b)
		return d, true, normSim(d, len(a)+len(b))
	case gen.MetricJaro:
		return 0, false, jaro(a, b)
	case gen.MetricJaroWinkler:
		return 0, false, jaroWinkler(a, b)
	case gen.MetricRatio:
		return 0, false, ratio(a, b) / 100
	case gen.MetricPartialRatio:
		return 0, false, partialRatio(a, b) / 100
	case gen.MetricTokenSortRatio:
		return 0, false, e.tokenSortRatio(a, b) / 100
	case gen.MetricTokenSetRatio:
		return 0, false, e.tokenSetRatio(a, b) / 100
	case gen.MetricTokenRatio:
		return 0, false, e.tokenRatio(a, b) / 100
	case gen.MetricPartialTokenSortRatio:
		return 0, false, e.partialTokenSortRatio(a, b) / 100
	case gen.MetricPartialTokenSetRatio:
		return 0, false, e.partialTokenSetRatio(a, b) / 100
	case gen.MetricPartialTokenRatio:
		return 0, false, e.partialTokenRatio(a, b) / 100
	case gen.MetricWratio:
		return 0, false, e.wratio(a, b) / 100
	}
	panic("unknown metric " + string(m))
}

func (e *Encoder) Similarity(m gen.Metric, a, b []rune) float64 {
	_, _, s := e.Score(m, a, b)
	return round(s)
}

func (e *Encoder) Compare(m gen.Metric, a, b string) gen.CompareResult {
	d, ok, s := e.Score(m, e.Encode(a), e.Encode(b))
	r := gen.CompareResult{Similarity: round(s)}
	if ok {
		r.Distance = gen.NewOptInt(d)
	}
	return r
}
