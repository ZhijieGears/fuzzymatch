package main

import (
	"github.com/ZhijieGears/fuzzymatch/bench/adapt/own"

	"github.com/ZhijieGears/fuzzymatch/bench/footprint/measure"
)

func main() { measure.Run("Damerau–Levenshtein 与 OSA 距离", own.PrepareCompare, own.Compare) }
