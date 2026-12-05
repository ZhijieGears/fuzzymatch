package main

import (
	"github.com/xrash/smetrics"

	"github.com/ZhijieGears/fuzzymatch/bench/footprint/measure"
)

func main() {
	measure.Run(func(a, b string) {
		_ = smetrics.WagnerFischer(a, b, 1, 1, 1)
		_, _ = smetrics.Hamming(a, b)
		_ = smetrics.Jaro(a, b)
		_ = smetrics.JaroWinkler(a, b, 0.7, 4)
	})
}
