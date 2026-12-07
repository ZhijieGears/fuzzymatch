package fuzzymatch

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	gearkit "github.com/ZhijieGears/gearkit/go"

	"github.com/ZhijieGears/fuzzymatch/internal/casejson"
)

// referenceFile holds the answers of another implementation, run in its own runtime (launchpad
// docs/platform/gears.md section 2.4, differential checks kept as tests). Reference names it as candidates.yaml does,
// with its exact version and runtime and how it was called; the fields asked are the case fields (dotted paths) the
// reference was given besides the input, which must still be the case's. With Cases, every case of that file has one entry and the entry's result must be the case's
// expected values; without it, the entries are inputs of Operation and the result must be the Gear's own answer.
// NotExpressed are the answer fields the reference does not give; an entry's Differs are the fields where it answers
// otherwise, and Skip says why an entry is not compared. Each reason is written next to the field.
type referenceFile struct {
	Reference    referenceHeader   `json:"reference"`
	Cases        string            `json:"cases"`
	Operation    string            `json:"operation"`
	NotExpressed map[string]string `json:"not_expressed"`
	Entries      []map[string]any  `json:"entries"`
}

type referenceHeader struct {
	Name     string `json:"name"`
	Version  string `json:"version"`
	Runtime  string `json:"runtime"`
	Settings string `json:"settings"`
}

var entryFields = []string{"result", "differs", "skip", "asked"}

func inputFields(op string) []string {
	out := []string{"params", "request"}
	for _, k := range batch[op].item {
		out = append(out, strings.Split(k, ":")[0])
	}
	return out
}

func inputKey(op string, m map[string]any) string {
	in := map[string]any{}
	for _, k := range inputFields(op) {
		if v, ok := m[k]; ok {
			in[k] = v
		}
	}
	b, _ := json.Marshal(in)
	return string(b)
}

func TestReferenceOutputs(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join("tests", "sources", "*.json"))
	if len(files) == 0 {
		t.Fatal("no reference outputs in tests/sources")
	}
	paths := paths(t)
	lim := limits(t, paths)
	s := serverWith(t, dataDir(t), gearkit.Config{})
	for _, path := range files {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var r referenceFile
		if err := casejson.Decode(raw, &r); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		var problems []string
		if r.Cases != "" {
			f := readCases(t, filepath.Join("tests", "cases", r.Cases))
			problems = referenceProblems(r, f.Operation, f.Cases, f.Echo)
		} else {
			problems = ownProblems(s, paths, lim, r)
		}
		for _, p := range problems {
			t.Errorf("%s: %s", filepath.Base(path), p)
		}
	}
}

func ownProblems(s *httptest.Server, paths map[string]string, lim map[string]int, r referenceFile) []string {
	cases := make([]map[string]any, len(r.Entries))
	for i, e := range r.Entries {
		cases[i] = map[string]any{}
		for _, k := range inputFields(r.Operation) {
			if v, ok := e[k]; ok {
				cases[i][k] = v
			}
		}
	}
	own, err := answers(s, paths, r.Operation, cases, lim)
	if err != nil {
		return []string{err.Error()}
	}
	for i, a := range own {
		maps.Copy(cases[i], a)
	}
	return referenceProblems(r, r.Operation, cases, nil)
}

// referenceProblems compares each entry with the case of the same input (launchpad docs/platform/gears.md section
// 2.4): every case has one entry, every answer field of the case is in the result or not expressed, and a field
// differs exactly where the entry says why.
func referenceProblems(r referenceFile, op string, cases []map[string]any, echo []string) []string {
	var out []string
	if r.Reference.Name == "" || r.Reference.Version == "" || r.Reference.Runtime == "" {
		out = append(out, "no reference name, version and runtime")
	}
	for f, why := range r.NotExpressed {
		if why == "" {
			out = append(out, fmt.Sprintf("not_expressed %s without a reason", f))
		}
	}
	byKey := map[string]map[string]any{}
	for _, c := range cases {
		k := inputKey(op, c)
		if _, ok := byKey[k]; ok {
			out = append(out, fmt.Sprintf("case %s twice", k))
		}
		byKey[k] = c
	}
	seen := map[string]bool{}
	for _, e := range r.Entries {
		k := inputKey(op, e)
		c, ok := byKey[k]
		switch {
		case !ok:
			out = append(out, fmt.Sprintf("%s is not a case", k))
			continue
		case seen[k]:
			out = append(out, fmt.Sprintf("%s twice", k))
			continue
		}
		seen[k] = true
		for f := range e {
			if !slices.Contains(entryFields, f) && !slices.Contains(inputFields(op), f) {
				out = append(out, fmt.Sprintf("%s: unknown field %s", k, f))
			}
		}
		out = append(out, entryProblems(k, r.NotExpressed, e, c, casejson.Expected(c, batch[op].item, echo))...)
	}
	for _, c := range cases {
		if k := inputKey(op, c); !seen[k] {
			out = append(out, fmt.Sprintf("case %s has no entry", k))
		}
	}
	return out
}

func entryProblems(k string, notExpressed map[string]string, e, c, want map[string]any) []string {
	var out []string
	if skip, ok := e["skip"]; ok {
		if why, _ := skip.(string); why == "" {
			out = append(out, fmt.Sprintf("%s: skipped without a reason", k))
		}
		if e["result"] != nil || e["differs"] != nil {
			out = append(out, fmt.Sprintf("%s: skipped, but with a result or differences", k))
		}
		return out
	}
	asked, _ := e["asked"].(map[string]any)
	for _, p := range slices.Sorted(maps.Keys(asked)) {
		if v := at(c, p); !casejson.Same(asked[p], v) {
			out = append(out, fmt.Sprintf("%s: the reference was asked with %s %v, the case has %v: export the reference again", k, p, asked[p], v))
		}
	}
	result, ok := e["result"].(map[string]any)
	if !ok {
		return append(out, fmt.Sprintf("%s: no result and no reason to skip", k))
	}
	differs, _ := e["differs"].(map[string]any)
	for _, f := range slices.Sorted(maps.Keys(want)) {
		if _, ok := notExpressed[f]; ok {
			continue
		}
		got, ok := result[f]
		if !ok {
			out = append(out, fmt.Sprintf("%s: the reference gives no %s, and not_expressed does not say why", k, f))
			continue
		}
		reason, listed := differs[f]
		why, _ := reason.(string)
		agree := casejson.Same(got, want[f])
		switch {
		case listed && why == "":
			out = append(out, fmt.Sprintf("%s: %s differs without a reason", k, f))
		case listed && agree:
			out = append(out, fmt.Sprintf("%s: %s is listed as differing but agrees", k, f))
		case !listed && !agree:
			out = append(out, fmt.Sprintf("%s: the reference's %s is %v, the expected %v", k, f, got, want[f]))
		}
	}
	for _, f := range slices.Sorted(maps.Keys(result)) {
		if _, ok := want[f]; !ok {
			out = append(out, fmt.Sprintf("%s: the reference gives %s, which the answer does not have", k, f))
		} else if _, ok := notExpressed[f]; ok {
			out = append(out, fmt.Sprintf("%s: the reference gives %s, which not_expressed says it does not", k, f))
		}
	}
	for _, f := range slices.Sorted(maps.Keys(differs)) {
		if _, ok := result[f]; !ok {
			out = append(out, fmt.Sprintf("%s: %s is listed as differing, but the reference does not give it", k, f))
		}
	}
	return out
}

func at(c map[string]any, path string) any {
	var v any = c
	for _, p := range strings.Split(path, ".") {
		m, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		v = m[p]
	}
	return v
}
