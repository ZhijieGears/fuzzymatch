package main

import (
	"context"

	"github.com/ZhijieGears/fuzzymatch/gen"

	"github.com/ZhijieGears/fuzzymatch/bench/footprint/measure"
	"github.com/ZhijieGears/fuzzymatch/bench/rustcall"
)

func main() {
	f, err := rustcall.Wasm(1, 1024, 5)
	if err != nil {
		panic(err)
	}
	o := rustcall.Options{Metric: gen.MetricRatio, Unit: gen.UnitCodePoint, Preprocess: gen.PreprocessDefault, Limit: 5}
	measure.Run(func(a, b string) { _, _ = f(context.Background(), o, a, []string{b}) })
}
