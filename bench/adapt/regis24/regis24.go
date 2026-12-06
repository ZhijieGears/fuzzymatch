// Package regis24 adapts gopkg.in/Regis24GmbH/go-phonetics.v3 v3.0.2: Kölner Phonetik.
package regis24

import (
	phonetics "gopkg.in/Regis24GmbH/go-phonetics.v3"

	"github.com/ZhijieGears/fuzzymatch/bench/adapt/value"
)

func Run(in any) any {
	n, _ := in.(value.Name)
	if n.Algorithm != "cologne" {
		return nil
	}
	return value.One(phonetics.NewPhoneticCode(n.Value))
}
