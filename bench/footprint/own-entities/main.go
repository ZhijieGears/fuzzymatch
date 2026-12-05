package main

import (
	"github.com/ZhijieGears/fuzzymatch/gen"

	"github.com/ZhijieGears/fuzzymatch/bench/entities"
	"github.com/ZhijieGears/fuzzymatch/bench/footprint/measure"
)

func main() {
	f := entities.Load(".")
	measure.Run(func(a, b string) {
		for _, k := range gen.EntityKind("").AllValues() {
			f.Compare(k, a, b)
		}
	})
}
