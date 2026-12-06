// Package fuzmatch adapts github.com/charlesvdv/fuzmatch (pseudo-version v0.0.0-20171019155025-32679cde6ae8): four of
// FuzzyWuzzy's ratios as integers from 0 to 100.
package fuzmatch

import (
	"github.com/charlesvdv/fuzmatch"

	"github.com/ZhijieGears/fuzzymatch/bench/adapt/value"
)

func Run(in any) any {
	p, _ := in.(value.Pair)
	var r int
	switch p.Metric {
	case "ratio":
		r = fuzmatch.Ratio(p.A, p.B)
	case "partial_ratio":
		r = fuzmatch.PartialRatio(p.A, p.B)
	case "token_sort_ratio":
		r = fuzmatch.TokenSortRatio(p.A, p.B)
	case "token_set_ratio":
		r = fuzmatch.TokenSetRatio(p.A, p.B)
	default:
		return nil
	}
	return value.Scores{Similarity: float64(r) / 100}
}
