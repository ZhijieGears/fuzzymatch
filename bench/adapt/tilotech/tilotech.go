// Package tilotech adapts github.com/tilotech/go-phonetics v1.1.0.
package tilotech

import (
	phonetics "github.com/tilotech/go-phonetics"

	"github.com/ZhijieGears/fuzzymatch/bench/adapt/value"
)

func Run(in any) any {
	n, _ := in.(value.Name)
	switch n.Algorithm {
	case "soundex":
		return value.One(phonetics.EncodeSoundex(n.Value))
	case "metaphone":
		return value.One(phonetics.EncodeMetaphone(n.Value))
	case "cologne":
		return value.One(phonetics.EncodeCologne(n.Value))
	}
	return nil
}
