// Package strutil adapts github.com/adrg/strutil v0.3.1 (its metrics package).
package strutil

import (
	"github.com/adrg/strutil/metrics"

	"github.com/ZhijieGears/fuzzymatch/bench/adapt/value"
)

type metric struct {
	levenshtein *metrics.Levenshtein
	hamming     *metrics.Hamming
	jaro        *metrics.Jaro
	jaroWinkler *metrics.JaroWinkler
}

type input struct {
	value.Pair
	m *metric
}

// Prepare builds the library's metric values once, outside the timed calls.
func Prepare(c map[string]any) any {
	return input{value.PreparePair(c).(value.Pair), &metric{
		metrics.NewLevenshtein(), metrics.NewHamming(), metrics.NewJaro(), metrics.NewJaroWinkler(),
	}}
}

func Run(in any) any {
	p := in.(input)
	switch p.Metric {
	case "levenshtein":
		return value.FromDistance(p.Metric, p.A, p.B, p.m.levenshtein.Distance(p.A, p.B))
	case "hamming":
		return value.FromDistance(p.Metric, p.A, p.B, p.m.hamming.Distance(p.A, p.B))
	case "jaro":
		return value.Scores{Similarity: value.Round(p.m.jaro.Compare(p.A, p.B))}
	case "jaro_winkler":
		return value.Scores{Similarity: value.Round(p.m.jaroWinkler.Compare(p.A, p.B))}
	}
	return nil
}
