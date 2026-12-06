package main

import (
	"github.com/ZhijieGears/fuzzymatch/bench/adapt/edlib"
	"github.com/ZhijieGears/fuzzymatch/bench/adapt/value"

	"github.com/ZhijieGears/fuzzymatch/bench/footprint/measure"
)

func main() { measure.Run("Levenshtein 距离", value.PreparePair, edlib.Run) }
