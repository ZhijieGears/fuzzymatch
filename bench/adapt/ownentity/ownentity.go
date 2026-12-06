// Package ownentity adapts the Gear's own entity comparison, on the data packages the manifest lists, installed
// once into the user cache.
package ownentity

import (
	"os"
	"path/filepath"
	"sync"

	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/fuzzymatch"
	"github.com/ZhijieGears/fuzzymatch/data"
	"github.com/ZhijieGears/fuzzymatch/gen"
	"github.com/ZhijieGears/fuzzymatch/ops"

	"github.com/ZhijieGears/fuzzymatch/bench/adapt/value"
)

var forms = sync.OnceValue(func() *data.Forms {
	cache, err := os.UserCacheDir()
	if err != nil {
		panic(err)
	}
	dir := filepath.Join(cache, "gears", "load", "fuzzymatch")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		panic(err)
	}
	if err := datapack.Install(dir, fuzzymatch.Manifest); err != nil {
		panic(err)
	}
	s, err := datapack.Load(dir, fuzzymatch.Manifest, nil)
	if err != nil {
		panic(err)
	}
	return data.NewForms(s)
})

type pair struct {
	kind  gen.EntityKind
	forms ops.FormSet
	a, b  string
}

func Prepare(c map[string]any) any {
	kind := gen.EntityKind(value.Str(value.Param(c, "kind")))
	f, _, err := forms().Scopes(kind, value.Str(value.Param(c, "country")), value.Strs(value.Param(c, "languages")))
	if err != nil {
		panic(err)
	}
	return pair{kind, f, value.Str(c["a_text"]), value.Str(c["b_text"])}
}

func Run(in any) any {
	p := in.(pair)
	r := p.forms.Compare(p.kind, p.a, p.b)
	return &r
}
