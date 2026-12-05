package entities

import (
	"io"
	"os"
	"path/filepath"
	"strings"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/fuzzymatch"
	"github.com/ZhijieGears/fuzzymatch/data"
)

func Load(bench string, packages ...string) *data.EntitySets {
	cache, err := os.UserCacheDir()
	if err != nil {
		panic(err)
	}
	dir := filepath.Join(cache, "fuzzymatch-bench", data.EntityformsTable)
	args := []string{"build", data.EntityformsTable, filepath.Join(bench, "..", "data", data.EntityformsTable, "sources"), dir}
	if err := build.Run(fuzzymatch.Manifest, data.Recipes(), args, io.Discard); err != nil {
		panic(err)
	}
	if len(packages) > 0 {
		sub := filepath.Join(dir, strings.Join(packages, ","))
		if err := os.MkdirAll(sub, 0o750); err != nil {
			panic(err)
		}
		for _, p := range packages {
			b, err := os.ReadFile(filepath.Join(dir, p+".gpk"))
			if err != nil {
				panic(err)
			}
			root, err := os.OpenRoot(sub)
			if err != nil {
				panic(err)
			}
			if err := datapack.WriteFile(root, p+".gpk", b); err != nil {
				panic(err)
			}
			_ = root.Close()
		}
		dir = sub
	}
	s, err := datapack.Load(dir, fuzzymatch.Manifest, nil)
	if err != nil {
		panic(err)
	}
	units := gearkit.NewUnits(gearkit.Config{})
	e := data.NewEntitySets(s, units)
	if err := units.Start(); err != nil {
		panic(err)
	}
	return e
}
