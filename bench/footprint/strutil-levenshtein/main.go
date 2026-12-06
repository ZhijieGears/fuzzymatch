package main

import (
	"github.com/ZhijieGears/fuzzymatch/bench/adapt/strutil"

	"github.com/ZhijieGears/fuzzymatch/bench/footprint/measure"
)

func main() { measure.Run("Levenshtein 距离", strutil.Prepare, strutil.Run) }
