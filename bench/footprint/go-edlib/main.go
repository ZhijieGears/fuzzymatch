package main

import (
	edlib "github.com/hbollon/go-edlib"

	"github.com/ZhijieGears/fuzzymatch/bench/footprint/measure"
)

func main() {
	measure.Run(func(a, b string) {
		_ = edlib.LevenshteinDistance(a, b)
		_ = edlib.DamerauLevenshteinDistance(a, b)
		_ = edlib.OSADamerauLevenshteinDistance(a, b)
		_, _ = edlib.HammingDistance(a, b)
		_ = edlib.LCS(a, b)
		_ = edlib.LCSEditDistance(a, b)
		_ = edlib.JaroSimilarity(a, b)
		_ = edlib.JaroWinklerSimilarity(a, b)
	})
}
