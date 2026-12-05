// Command manifest builds every package of data.Recipes from its recorded sources and writes their entries
// into gear.yaml's data list. Run it in the repository root: go run ./data/manifest
package main

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/fuzzymatch"
	"github.com/ZhijieGears/fuzzymatch/data"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	out, err := os.MkdirTemp("", "fuzzymatch-manifest")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(out) }()
	recipes := data.Recipes()
	var entries strings.Builder
	entries.WriteString("data:\n")
	for _, name := range slices.Sorted(maps.Keys(recipes)) {
		var line bytes.Buffer
		sources := filepath.Join("data", data.EntityformsSources(name))
		if err := build.Run(fuzzymatch.Manifest, recipes, []string{"build", name, sources, out}, &line); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		f := strings.Fields(line.String())
		if len(f) != 6 || f[0] != name || f[2] != "size" || f[4] != "sha256" {
			return fmt.Errorf("%s: unexpected build output %q", name, line.String())
		}
		r := recipes[name]
		fmt.Fprintf(&entries, "  - name: %s\n    format: 1\n    version: %q\n", name, f[1])
		fmt.Fprintf(&entries, "    release: https://github.com/ZhijieGears/fuzzymatch/releases/download/data/%s/%s/%s.gpk\n",
			data.EntityformsTable, f[1], name)
		fmt.Fprintf(&entries, "    size: %s\n    sha256: %s\n    license: %s\n    attribution: %s\n",
			f[3], f[5], r.License, strconv.Quote(r.Attribution))
	}
	b, err := os.ReadFile("gear.yaml")
	if err != nil {
		return err
	}
	s := string(b)
	start := strings.Index(s, "\ndata:\n")
	end := strings.Index(s, "\nprovided:")
	if start < 0 || end < start {
		return fmt.Errorf("gear.yaml: no data list followed by provided")
	}
	return os.WriteFile("gear.yaml", []byte(s[:start+1]+entries.String()+s[end+1:]), 0o644)
}
