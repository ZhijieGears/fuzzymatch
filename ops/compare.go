package ops

import (
	"math"
	"slices"
	"strconv"

	"github.com/ZhijieGears/fuzzymatch/gen"
)

// round is Python 3.14's round(x, 6): the decimal nearest to the exact binary value, halves to the even digit.
// k/1e6 is the double nearest to k millionths, IEEE 754 division being correctly rounded, so only k needs care:
// x*1e6 is off by at most half an ulp, which decides k unless it lies near a half.
func round(x float64) float64 {
	y := x * 1e6
	if f := y - math.Floor(y); math.Abs(f-0.5) > 1e-6 {
		return math.Round(y) / 1e6
	}
	var buf [32]byte
	r, _ := strconv.ParseFloat(string(strconv.AppendFloat(buf[:0], x, 'f', 6, 64)), 64)
	return r
}

func direct(m gen.Metric, a, b []rune) (dist int, hasDist bool, sim float64, ok bool) {
	longest := max(len(a), len(b))
	switch m {
	case gen.MetricLevenshtein:
		d := levenshtein(a, b)
		return d, true, normSim(d, longest), true
	case gen.MetricDamerauLevenshtein:
		d := damerau(a, b)
		return d, true, normSim(d, longest), true
	case gen.MetricOsa:
		d := osa(a, b)
		return d, true, normSim(d, longest), true
	case gen.MetricHamming:
		d := hamming(a, b)
		return d, true, normSim(d, longest), true
	case gen.MetricLcs:
		d := longest - lcsLen(a, b)
		return d, true, normSim(d, longest), true
	case gen.MetricIndel:
		d := indel(a, b)
		return d, true, normSim(d, len(a)+len(b)), true
	case gen.MetricJaro:
		return 0, false, jaro(a, b), true
	case gen.MetricJaroWinkler:
		return 0, false, jaroWinkler(a, b), true
	case gen.MetricRatio:
		return 0, false, ratio(a, b) / 100, true
	case gen.MetricPartialRatio:
		return 0, false, partialRatio(a, b) / 100, true
	case gen.MetricTokenSortRatio, gen.MetricTokenSetRatio, gen.MetricTokenRatio, gen.MetricPartialTokenSortRatio,
		gen.MetricPartialTokenSetRatio, gen.MetricPartialTokenRatio, gen.MetricWratio:
	}
	return 0, false, 0, false
}

func (e *Encoder) Score(m gen.Metric, a, b []rune) (dist int, hasDist bool, sim float64) {
	switch m {
	case gen.MetricLevenshtein, gen.MetricDamerauLevenshtein, gen.MetricOsa, gen.MetricHamming, gen.MetricLcs,
		gen.MetricIndel, gen.MetricJaro, gen.MetricJaroWinkler, gen.MetricRatio, gen.MetricPartialRatio:
		d, h, s, _ := direct(m, a, b)
		return d, h, s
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
	var ba, bb [64]rune
	ra, rb := e.AppendEncoded(ba[:0], a), e.AppendEncoded(bb[:0], b)
	d, ok, s, direct := direct(m, ra, rb)
	if !direct {
		d, ok, s = e.Score(m, slices.Clone(ra), slices.Clone(rb))
	}
	r := gen.CompareResult{Similarity: round(s)}
	if ok {
		r.Distance = gen.NewOptInt(d)
	}
	return r
}
