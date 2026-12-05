package main

import (
	phonetics "github.com/tilotech/go-phonetics"

	"github.com/ZhijieGears/fuzzymatch/bench/footprint/measure"
)

func main() {
	measure.Run(func(a, _ string) {
		_ = phonetics.EncodeSoundex(a)
		_ = phonetics.EncodeMetaphone(a)
		_ = phonetics.EncodeCologne(a)
	})
}
