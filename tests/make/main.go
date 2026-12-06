// Command make writes tests/cases/*.json: go run ./tests/make <dir> writes cases/<file> under dir (go run
// ./tests/make tests from the repository root to update them).
//
// The cases are the vectors that references in other runtimes wrote into tests/sources (a reference in another
// runtime is kept as its output, launchpad docs/platform/gears.md section 2.4): RapidFuzz 3.14.7, Apache Commons
// Codec 1.23.0 and the transcription of Schwartz and Hearst (2003), each case source reference. The cores and forms
// of compare-entities.json were worked out by hand from the code lists, so each of its cases names the list its
// forms come from. No operation echoes a field.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ZhijieGears/fuzzymatch/internal/casejson"
)

type m = map[string]any

const (
	elfList     = "https://www.gleif.org/en/about-lei/code-lists/iso-20275-entity-legal-forms-code-list"
	cnTypes     = "https://www.stats.gov.cn/sj/tjbz/gjtjbz/202302/P020230213403207998823.doc"
	libpostal   = "https://github.com/openvenues/libpostal/tree/v1.1.4/resources/dictionaries"
	fromVectors = "reference"
)

// files are the case files, each from the directory of its reference under tests/sources.
var files = []struct{ dir, file string }{
	{"rapidfuzz", "compare-strings.json"},
	{"rapidfuzz", "match-strings.json"},
	{"rapidfuzz", "compare-entities.json"},
	{"rapidfuzz", "dedup-records.json"},
	{"commons-codec", "encode-phonetic.json"},
	{"schwartz-hearst", "match-abbreviations.json"},
}

// unitNotes mark, in each file, the first case that a predicate picks with the note gear_test.go's unitCase names:
// one case per load unit.
var unitNotes = map[string]struct {
	note string
	pick func(c m) bool
}{
	"compare-entities.json": {"legal forms of DE", func(c m) bool { return param(c, "country") == "DE" }},
	"encode-phonetic.json":  {"Daitch-Mokotoff rules", func(c m) bool { return param(c, "algorithm") == "daitch_mokotoff" }},
}

// wordNote marks the first address case with languages, which reads libpostal.
const wordNote = "words of a language"

func param(c m, k string) any {
	p, _ := c["params"].(m)
	return p[k]
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run ./tests/make <dir>")
		os.Exit(2)
	}
	if err := run(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(dir string) error {
	src, err := os.OpenRoot(filepath.Join("tests", "sources"))
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err == nil {
		err = root.MkdirAll("cases", 0o750)
	}
	if err != nil {
		return err
	}
	for _, f := range files {
		b, err := src.ReadFile(filepath.Join(f.dir, f.file))
		if err != nil {
			return err
		}
		var v m
		if err := casejson.Decode(b, &v); err != nil {
			return fmt.Errorf("%s: %w", f.file, err)
		}
		cases, _ := v["cases"].([]any)
		if len(cases) == 0 {
			return fmt.Errorf("%s: no cases", f.file)
		}
		marked := map[string]bool{}
		for _, x := range cases {
			c, _ := x.(m)
			c["source"] = source(f.file, c)
			if u, ok := unitNotes[f.file]; ok && !marked[u.note] && u.pick(c) {
				c["note"], marked[u.note] = u.note, true
			}
			if f.file == "compare-entities.json" && !marked[wordNote] && param(c, "kind") == "address" && param(c, "languages") != nil {
				c["note"], marked[wordNote] = wordNote, true
			}
		}
		v["echo"] = []string{}
		var out bytes.Buffer
		enc := json.NewEncoder(&out)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", " ")
		if err := enc.Encode(v); err != nil {
			return err
		}
		if err := root.WriteFile(filepath.Join("cases", f.file), out.Bytes(), 0o600); err != nil {
			return err
		}
	}
	return nil
}

func source(file string, c m) string {
	if file != "compare-entities.json" {
		return fromVectors
	}
	switch {
	case param(c, "kind") != "company":
		return libpostal
	case param(c, "country") == "CN":
		return cnTypes
	}
	return elfList
}
