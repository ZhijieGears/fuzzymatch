package compare

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ZhijieGears/devkit/go/bench"
)

type caseFile struct {
	Cases []map[string]any `json:"cases"`
}

func load(tb testing.TB, p Part) []map[string]any {
	tb.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "tests", "cases", p.File))
	if err != nil {
		tb.Fatal(err)
	}
	var f caseFile
	if err := json.Unmarshal(b, &f); err != nil {
		tb.Fatal(err)
	}
	var out []map[string]any
	for _, c := range f.Cases {
		if p.Cases(c) {
			out = append(out, c)
		}
	}
	if len(out) == 0 {
		tb.Fatalf("%s: no cases", p.Name)
	}
	return out
}

func safe(f func(map[string]any) string, c map[string]any) (out string) {
	defer func() {
		if recover() != nil {
			out = "\x00panic"
		}
	}()
	return f(c)
}

func want(p Part, c map[string]any) string {
	if len(p.Want) == 1 && (p.Want[0] == "matches" || p.Want[0] == "codes") {
		return encode(c[p.Want[0]])
	}
	m := map[string]any{}
	for _, k := range p.Want {
		if v, ok := c[k]; ok {
			m[k] = v
		}
	}
	return encode(m)
}

func TestCorrectness(t *testing.T) {
	for _, p := range Parts {
		cases := load(t, p)
		for _, c := range p.Candidates {
			var wrong []string
			for _, k := range cases {
				if safe(c.Run, k) != want(p, k) {
					wrong = append(wrong, fmt.Sprintf("%s%s %q %q%v%v%v %v", param(k, "metric", ""), param(k, "algorithm", ""), str(k["a"]), str(k["b"]), str(k["query"]), str(k["value"]), str(k["short"]), str(k["long"])+str(k["a_text"])+str(k["b_text"])))
				}
			}
			t.Logf("CASES\t%s\t%s\t%d/%d\twrong %q", p.Name, c.Name, len(cases)-len(wrong), len(cases), wrong)
		}
	}
}

func BenchmarkStrings(b *testing.B) {
	var names []string
	for _, n := range strings.Split(os.Getenv("PARTS"), "\n") {
		if n != "" {
			names = append(names, n)
		}
	}
	parts, err := Find(names)
	if err != nil {
		b.Fatal(err)
	}
	for _, p := range parts {
		b.Run(BenchPart(p.Name), func(b *testing.B) { benchPart(b, p, load(b, p)) })
	}
}

func benchPart(b *testing.B, p Part, cases []map[string]any) {
	cands := make([]bench.Candidate, len(p.Candidates))
	for i, c := range p.Candidates {
		calls := make([]func(), len(cases))
		for j, k := range cases {
			calls[j] = func() { c.Run(k) }
		}
		cands[i] = bench.Candidate{Calls: calls}
	}
	bench.Part(b, slices.IndexFunc(p.Candidates, func(c Candidate) bool { return c.Name == Own }), cands)
}
