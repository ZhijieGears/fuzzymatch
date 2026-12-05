package main

import (
	"github.com/agnivade/levenshtein"

	"github.com/ZhijieGears/fuzzymatch/bench/footprint/measure"
)

func main() { measure.Run(func(a, b string) { _ = levenshtein.ComputeDistance(a, b) }) }
