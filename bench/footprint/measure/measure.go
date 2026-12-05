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
			Cases []struct {
				A     string `json:"a"`
				B     string `json:"b"`
				Query string `json:"query"`
				Value string `json:"value"`
				Short string `json:"short"`
				Long  string `json:"long"`
			} `json:"cases"`
		}
		if err := json.Unmarshal(b, &f); err != nil {
			panic(fmt.Errorf("%s: %w", p, err))
		}
		for _, c := range f.Cases {
			if c.Query != "" || c.Value != "" {
				out = append(out, Pair{c.Query + c.Value, c.Query + c.Value})
				continue
			}
			out = append(out, Pair{c.A + c.Short, c.B + c.Long})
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
