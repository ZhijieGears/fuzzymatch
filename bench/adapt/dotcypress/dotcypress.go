// Package dotcypress adapts github.com/dotcypress/phonetics (pseudo-version v0.0.0-20141025200009-5cea56e8d200).
package dotcypress

import (
	"github.com/dotcypress/phonetics"

	"github.com/ZhijieGears/fuzzymatch/bench/adapt/value"
)

func Run(in any) any {
	n, _ := in.(value.Name)
	switch n.Algorithm {
	case "soundex":
		return value.One(phonetics.EncodeSoundex(n.Value))
	case "metaphone":
		return value.One(phonetics.EncodeMetaphone(n.Value))
	}
	return nil
}
