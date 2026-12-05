package main

import (
	"github.com/adrg/strutil/metrics"

	"github.com/ZhijieGears/fuzzymatch/bench/footprint/measure"
)

func main() {
	l, h, j, jw := metrics.NewLevenshtein(), metrics.NewHamming(), metrics.NewJaro(), metrics.NewJaroWinkler()
	measure.Run(func(a, b string) {
		_ = l.Distance(a, b)
		_ = h.Distance(a, b)
		_ = j.Compare(a, b)
		_ = jw.Compare(a, b)
	})
}
