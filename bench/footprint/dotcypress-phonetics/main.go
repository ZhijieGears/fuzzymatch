package main

import (
	"github.com/dotcypress/phonetics"

	"github.com/ZhijieGears/fuzzymatch/bench/footprint/measure"
)

func main() {
	measure.Run(func(a, _ string) {
		_ = phonetics.EncodeSoundex(a)
		_ = phonetics.EncodeMetaphone(a)
	})
}
