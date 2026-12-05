package main

import (
	"context"

	"github.com/ZhijieGears/fuzzymatch/gen"

	"github.com/ZhijieGears/fuzzymatch/bench/footprint/measure"
	"github.com/ZhijieGears/fuzzymatch/bench/rustcall"
)

func main() {
	o := rustcall.Options{Metric: gen.MetricRatio, Unit: gen.UnitCodePoint, Preprocess: gen.PreprocessDefault, Limit: 5}
	measure.Run(func(a, b string) { _, _ = rustcall.Cgo(context.Background(), o, a, []string{b}) })
}
