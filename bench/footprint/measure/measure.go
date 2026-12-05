package measure

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ZhijieGears/devkit/go/bench"

	_ "github.com/ZhijieGears/fuzzymatch/gen"
)

type Pair struct{ A, B string }

func pairs(dir string) []Pair {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		panic(err)
	}
	var out []Pair
	for _, p := range files {
		b, err := os.ReadFile(p)
		if err != nil {
			panic(err)
		}
		var f struct {
			Cases []map[string]any `json:"cases"`
		}
		if err := json.Unmarshal(b, &f); err != nil {
			panic(fmt.Errorf("%s: %w", p, err))
		}
		for _, c := range f.Cases {
			text := func(keys ...string) string {
				for _, k := range keys {
					if s, ok := c[k].(string); ok {
						return s
					}
				}
				return ""
			}
			if one := text("query", "value"); one != "" {
				out = append(out, Pair{one, one})
				continue
			}
			out = append(out, Pair{text("a_text", "a", "short"), text("b_text", "b", "long")})
		}
	}
	return out
}

// Run is bench.Footprint of devkit v0.10.2 over every case's pair of strings (a query or value pairs with itself).
func Run(each func(a, b string)) {
	bench.Footprint(func() []Pair { return pairs(filepath.Join("..", "tests", "cases")) }, func(p Pair) {
		if each != nil {
			each(p.A, p.B)
		}
	})
}
