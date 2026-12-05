package main

import (
	"github.com/ZhijieGears/fuzzymatch/gen"
	"github.com/ZhijieGears/fuzzymatch/ops"

	"github.com/ZhijieGears/fuzzymatch/bench/footprint/measure"
)

func main() {
	metrics := gen.Metric("").AllValues()
	measure.Run(func(a, b string) {
		for _, unit := range gen.Unit("").AllValues() {
			e := ops.NewEncoder(unit, gen.PreprocessDefault)
			for _, m := range metrics {
				e.Compare(m, a, b)
			}
			e.Match(ops.MatchOptions{Metric: gen.MetricWratio, Limit: 5}, []string{a}, []string{b, a})
		}
		ops.Abbreviation(a, b)
		for _, p := range gen.PhoneticAlgorithm("").AllValues() {
			ops.Phonetic(p, a)
		}
	})
}
