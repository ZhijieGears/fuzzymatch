package main

import (
	"github.com/charlesvdv/fuzmatch"

	"github.com/ZhijieGears/fuzzymatch/bench/footprint/measure"
)

func main() {
	measure.Run(func(a, b string) {
		_ = fuzmatch.Ratio(a, b)
		_ = fuzmatch.PartialRatio(a, b)
		_ = fuzmatch.TokenSortRatio(a, b)
		_ = fuzmatch.TokenSetRatio(a, b)
	})
}
