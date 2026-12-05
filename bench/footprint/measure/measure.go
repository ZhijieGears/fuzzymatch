package measure

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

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

func Run(each func(a, b string)) {
	ps := pairs(filepath.Join("..", "tests", "cases"))
	for range 100 {
		for _, p := range ps {
			if each != nil {
				func() {
					defer func() { _ = recover() }()
					each(p.A, p.B)
				}()
			}
		}
	}
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("heap_bytes %d\n", m.HeapAlloc)
	runtime.KeepAlive(ps)
	runtime.KeepAlive(each)
}
