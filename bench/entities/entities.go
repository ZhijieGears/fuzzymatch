package entities

import (
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/fuzzymatch"
	"github.com/ZhijieGears/fuzzymatch/data"
)

func Load(bench string, packages ...string) *data.EntitySets {
	cache, err := os.UserCacheDir()
	if err != nil {
		panic(err)
	}
	dir := filepath.Join(cache, "fuzzymatch-bench", "entityforms", strings.Join(packages, ","))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		panic(err)
	}
	recipes := data.Recipes()
	if len(packages) == 0 {
		packages = slices.Sorted(maps.Keys(recipes))
	}
	for _, p := range packages {
		sources := filepath.Join(bench, "..", "data", data.EntityformsSources(p))
		if err := build.Run(fuzzymatch.Manifest, recipes, []string{"build", p, sources, dir}, io.Discard); err != nil {
			panic(err)
		}
	}
	e, err := data.NewEntitySets(dir, fuzzymatch.Manifest, func(string) bool { return false })
	if err != nil {
		panic(err)
	}
	return e
}
