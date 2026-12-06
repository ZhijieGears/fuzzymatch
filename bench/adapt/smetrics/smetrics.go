// Package smetrics adapts github.com/xrash/smetrics (pseudo-version v0.0.0-20261013231157-39c47d93efba).
package smetrics

import (
	"github.com/xrash/smetrics"

	"github.com/ZhijieGears/fuzzymatch/bench/adapt/value"
)

func Run(in any) any {
	p, _ := in.(value.Pair)
	switch p.Metric {
	case "levenshtein":
		return value.FromDistance(p.Metric, p.A, p.B, smetrics.WagnerFischer(p.A, p.B, 1, 1, 1))
	case "hamming":
		d, err := smetrics.Hamming(p.A, p.B)
		if err != nil {
			return nil
		}
		return value.FromDistance(p.Metric, p.A, p.B, d)
	case "jaro":
		return value.Scores{Similarity: value.Round(smetrics.Jaro(p.A, p.B))}
	case "jaro_winkler":
		return value.Scores{Similarity: value.Round(smetrics.JaroWinkler(p.A, p.B, 0.7, 4))}
	}
	return nil
}

func Soundex(in any) any {
	n, _ := in.(value.Name)
	if n.Algorithm != "soundex" {
		return nil
	}
	return value.One(smetrics.Soundex(n.Value))
}
