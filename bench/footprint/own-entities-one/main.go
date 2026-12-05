package main

import (
	"github.com/ZhijieGears/fuzzymatch/gen"

	"github.com/ZhijieGears/fuzzymatch/bench/entities"
	"github.com/ZhijieGears/fuzzymatch/bench/footprint/measure"
)

func main() {
	e := entities.Load(".", "entityforms-country-CN", "entityforms-lang-zh")
	measure.Run(func(a, b string) {
		f, err := e.Forms(gen.EntityKindCompany, "CN", nil)
		if err != nil {
			panic(err)
		}
		f.Compare(gen.EntityKindCompany, a, b)
	})
}
