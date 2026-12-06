// Package edlib adapts github.com/hbollon/go-edlib v1.8.0.
package edlib

import (
	"unicode/utf8"

	edlib "github.com/hbollon/go-edlib"

	"github.com/ZhijieGears/fuzzymatch/bench/adapt/value"
)

func Run(in any) any {
	p, _ := in.(value.Pair)
	var d int
	switch p.Metric {
	case "levenshtein":
		d = edlib.LevenshteinDistance(p.A, p.B)
	case "damerau_levenshtein":
		d = edlib.DamerauLevenshteinDistance(p.A, p.B)
	case "osa":
		d = edlib.OSADamerauLevenshteinDistance(p.A, p.B)
	case "hamming":
		var err error
		if d, err = edlib.HammingDistance(p.A, p.B); err != nil {
			return nil
		}
	case "lcs":
		d = max(utf8.RuneCountInString(p.A), utf8.RuneCountInString(p.B)) - edlib.LCS(p.A, p.B)
	case "indel":
		d = edlib.LCSEditDistance(p.A, p.B)
	case "jaro":
		return value.Scores{Similarity: value.Round(float64(edlib.JaroSimilarity(p.A, p.B)))}
	case "jaro_winkler":
		return value.Scores{Similarity: value.Round(float64(edlib.JaroWinklerSimilarity(p.A, p.B)))}
	default:
		return nil
	}
	return value.FromDistance(p.Metric, p.A, p.B, d)
}
