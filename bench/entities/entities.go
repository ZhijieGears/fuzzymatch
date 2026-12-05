package entities

import (
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/fuzzymatch"
	"github.com/ZhijieGears/fuzzymatch/data"
	"github.com/ZhijieGears/fuzzymatch/gen"
)

func Load(bench string) *data.EntitySets {
	dir, err := os.MkdirTemp("", "entityforms")
	if err != nil {
		panic(err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	for _, p := range slices.Sorted(maps.Keys(data.Recipes)) {
		sources := filepath.Join(bench, "..", "data", data.EntityformsSources(p))
		if err := build.Run(fuzzymatch.Manifest, data.Recipes, []string{"build", p, sources, dir}, io.Discard); err != nil {
			panic(err)
		}
	}
	s, err := datapack.Load(dir, fuzzymatch.Manifest)
	if err != nil {
		panic(err)
	}
	e, err := data.LoadEntitySets(s)
	if err != nil {
		panic(err)
	}
	for _, k := range []string{"company", "person", "address"} {
		if _, err := e.Forms(gen.EntityKind(k), "", nil); err != nil {
			panic(err)
		}
	}
	return e
}
