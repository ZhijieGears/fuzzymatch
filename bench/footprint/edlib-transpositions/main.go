package main

import (
	"github.com/ZhijieGears/fuzzymatch/bench/adapt/edlib"
	"github.com/ZhijieGears/fuzzymatch/bench/adapt/value"

	"github.com/ZhijieGears/fuzzymatch/bench/footprint/measure"
)

func main() { measure.Run("Damerau–Levenshtein 与 OSA 距离", value.PreparePair, edlib.Run) }
