package entities

import (
	"io"
	"os"
	"path/filepath"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/fuzzymatch"
	"github.com/ZhijieGears/fuzzymatch/data"
	"github.com/ZhijieGears/fuzzymatch/ops"
)

func Load(bench string) *ops.EntityForms {
	dir, err := os.MkdirTemp("", "entityforms")
	if err != nil {
		panic(err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	sources := filepath.Join(bench, "..", "data", "entityforms", "sources")
	if err := build.Run(fuzzymatch.Manifest, data.Recipes, []string{"build", "entityforms", sources, dir}, io.Discard); err != nil {
		panic(err)
	}
	p, err := datapack.Open(dir, "entityforms.gpk")
	if err != nil {
		panic(err)
	}
	f, err := data.EntityFormsOf(p)
	if err != nil {
		panic(err)
	}
	return f
}
