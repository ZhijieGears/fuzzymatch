package main

import (
	phonetics "gopkg.in/Regis24GmbH/go-phonetics.v3"

	"github.com/ZhijieGears/fuzzymatch/bench/footprint/measure"
)

func main() { measure.Run(func(a, _ string) { _ = phonetics.NewPhoneticCode(a) }) }
