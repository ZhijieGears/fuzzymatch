package main

import (
	"github.com/ZhijieGears/fuzzymatch/bench/adapt/own"

	"github.com/ZhijieGears/fuzzymatch/bench/footprint/measure"
)

func main() { measure.Run("Levenshtein 距离", own.PrepareCompare, own.Compare) }
