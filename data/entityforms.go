package data

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/csv"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/fuzzymatch/ops"
)

// libpostal (https://github.com/openvenues/libpostal, MIT) keeps its word lists in
// resources/dictionaries/<language>/<list>.txt, one group of variants per line, the first being the canonical
// one; these are the languages that have each list at tag v1.1.4.
const libpostalTag = "v1.1.4"

var libpostalLists = map[string]string{
	"personal_titles":                   "af ar ast az be bg br bs ca cs cy da de el en es et fa fr ga gl he hi hr hu id it ka ms mt nb nl pap pl pt ro ru sk sl sr sv tr uk vi",
	"personal_suffixes":                 "de en es pl pt",
	"academic_degrees":                  "da de en es id it pl",
	"street_types":                      "af ar ast az be bg br bs ca cs cy da de el en es et eu fa fi fil fr ga gd gl gsw he hi hr hu id is it ja ka ko lb lt lv ms mt nb nl oc pap pl pt ro ru si sk sl sr sv th tr uk ur vi zh",
	"directionals":                      "af az be bg bs ca cs cy da de en es et fi fr gd gl hi hr hu id is it ja ko lt lv ms nb nl pl pt ro ru sk sl sr sv tr uk zh",
	"unit_types_numbered":               "be bg bs ca cs da de el en es et eu fi fr ga he hr hu id is it lt lv nb nl pl pt ro ru sk sl sr sv tr uk zh",
	"unit_types_standalone":             "en es id pt",
	"level_types_numbered":              "bg bs ca cs da de el en es et eu fi fr he hr hu id is it ja ko lt lv ms nb nl pl pt ro ru sk sl sr sv tr uk zh",
	"level_types_standalone":            "bg bs ca cs da de el en es eu fr ga he hr hu id is it lt lv nl pl pt ro ru sk sl sr sv tr uk",
	"post_office":                       "bg bs ca cs da de el en es et eu fi fr he hr hu is it ja ko lt ms nb nl pl pt ro ru sk sl sr sv tr uk zh",
	"concatenated_suffixes_separable":   "af da de fi gsw lb nb nl sv",
	"concatenated_suffixes_inseparable": "af da de is nb nl sv",
}

// ambiguousLanguages have resources/dictionaries/<language>/ambiguous_expansions.txt at libpostal v1.1.4: words
// that may or may not be an abbreviation.
const ambiguousLanguages = "af all ast be bg bs ca cs da de el en es et eu fi fr gl gsw hr hu id is it ja ka lt lv ms mt nb nl pl pt ro ru sk sl sr sv tr uk vi"

// GLEIF publishes the ISO 20275 entity legal forms code list under CC0
// (https://www.gleif.org/en/about-lei/code-lists/iso-20275-entity-legal-forms-code-list).
const elfURL = "https://www.gleif.org/lei-data/code-lists/iso-20275-entity-legal-forms-code-list/2026-02-19-elf-code-list-v1.6.csv"

var listKinds = map[string]ops.EntityFormKind{
	"personal_titles":                   ops.FormTitle,
	"personal_suffixes":                 ops.FormSuffix,
	"academic_degrees":                  ops.FormSuffix,
	"street_types":                      ops.FormAddress,
	"directionals":                      ops.FormAddress,
	"unit_types_numbered":               ops.FormAddress,
	"unit_types_standalone":             ops.FormAddress,
	"level_types_numbered":              ops.FormAddress,
	"level_types_standalone":            ops.FormAddress,
	"post_office":                       ops.FormAddress,
	"concatenated_suffixes_separable":   ops.FormJoined,
	"concatenated_suffixes_inseparable": ops.FormJoinedFixed,
}

var entityforms = build.Recipe{
	License: "MIT",
	Attribution: "libpostal " + libpostalTag + " dictionaries, Copyright (c) 2015 openvenues, licensed " +
		"under the MIT License, whose text is included in the package (https://github.com/openvenues/libpostal); " +
		"ISO 20275 entity legal forms code list v1.6 by GLEIF, CC0 (https://www.gleif.org)",
	Snapshot: true,
	Sources: func(time.Time) map[string]string {
		base := "https://raw.githubusercontent.com/openvenues/libpostal/" + libpostalTag + "/"
		out := map[string]string{"libpostal-LICENSE": base + "LICENSE", "elf-code-list.csv": elfURL}
		for list, langs := range libpostalLists {
			for _, lang := range strings.Fields(langs) {
				out[sourceName(lang, list)] = base + "resources/dictionaries/" + lang + "/" + list + ".txt"
			}
		}
		for _, lang := range strings.Fields(ambiguousLanguages) {
			out[sourceName(lang, "ambiguous_expansions")] = base + "resources/dictionaries/" + lang + "/ambiguous_expansions.txt"
		}
		return out
	},
	Build: buildEntityforms,
}

func sourceName(lang, list string) string { return "libpostal-" + lang + "-" + list + ".txt" }

var EntityformsColumns = []string{"kind", "key", "form"}

type group struct {
	kind  ops.EntityFormKind
	head  string
	keys  []string
	plain []string
}

func libpostalGroups(sources *os.Root, ambiguous map[string]bool) ([]group, error) {
	var groups []group
	for _, list := range slices.Sorted(maps.Keys(libpostalLists)) {
		kind := listKinds[list]
		for _, lang := range strings.Fields(libpostalLists[list]) {
			b, err := sources.ReadFile(sourceName(lang, list))
			if err != nil {
				return nil, err
			}
			sc := bufio.NewScanner(bytes.NewReader(b))
			for sc.Scan() {
				variants := strings.Split(sc.Text(), "|")
				g := group{kind: kind, head: ops.EntityText(variants[0])}
				for _, v := range variants {
					k := ops.EntityKey(v)
					short := utf8.RuneCountInString(k) == 1
					switch {
					case k == "":
					case kind == ops.FormAddress && (ambiguous[k] || short):
						g.keys = append(g.keys, k)
						g.plain = append(g.plain, k)
					case short, (kind == ops.FormJoined || kind == ops.FormJoinedFixed) && (ambiguous[k] || strings.Contains(k, " ")):
					default:
						g.keys = append(g.keys, k)
					}
				}
				if len(g.keys) > 0 && g.head != "" {
					groups = append(groups, g)
				}
			}
			if err := sc.Err(); err != nil {
				return nil, err
			}
		}
	}
	return groups, nil
}

func elfGroups(b []byte) ([]group, error) {
	r := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(b, []byte("\ufeff"))))
	rows, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, errors.New("elf-code-list.csv: empty")
	}
	col := map[string]int{}
	for i, h := range rows[0] {
		col[h] = i
	}
	names := []string{
		"Entity Legal Form name Local name", "Abbreviations Local language",
		"Entity Legal Form name Transliterated name (per ISO 01-140-10)", "Abbreviations transliterated",
	}
	for _, n := range names {
		if _, ok := col[n]; !ok {
			return nil, fmt.Errorf("elf-code-list.csv: no column %q", n)
		}
	}
	var groups []group
	for _, row := range rows[1:] {
		var keys []string
		for _, n := range names {
			for _, v := range strings.Split(row[col[n]], ";") {
				if k := ops.EntityKey(v); k != "" && utf8.RuneCountInString(k) > 1 {
					keys = append(keys, k)
				}
			}
		}
		if len(keys) > 0 {
			groups = append(groups, group{kind: ops.FormCompany, head: ops.EntityText(keys[0]), keys: keys})
		}
	}
	return groups, nil
}

func buildEntityforms(sources *os.Root, _ []datapack.Source) (datapack.Meta, []datapack.Row, error) {
	fail := func(err error) (datapack.Meta, []datapack.Row, error) { return datapack.Meta{}, nil, err }
	license, err := sources.ReadFile("libpostal-LICENSE")
	if err != nil {
		return fail(err)
	}
	ambiguous := map[string]bool{}
	for _, lang := range strings.Fields(ambiguousLanguages) {
		b, err := sources.ReadFile(sourceName(lang, "ambiguous_expansions"))
		if err != nil {
			return fail(err)
		}
		for line := range strings.Lines(string(b)) {
			for _, v := range strings.Split(line, "|") {
				ambiguous[ops.EntityKey(v)] = true
			}
		}
	}
	groups, err := libpostalGroups(sources, ambiguous)
	if err != nil {
		return fail(err)
	}
	elf, err := sources.ReadFile("elf-code-list.csv")
	if err != nil {
		return fail(err)
	}
	eg, err := elfGroups(elf)
	if err != nil {
		return fail(err)
	}
	groups = append(groups, eg...)

	type entry struct{ kind, key, form string }
	seen := map[entry]bool{}
	var entries []entry
	add := func(e entry) {
		if !seen[e] {
			seen[e] = true
			entries = append(entries, e)
		}
	}
	for _, g := range groups {
		for _, k := range g.keys {
			add(entry{string(g.kind), k, g.head})
		}
		for _, k := range g.plain {
			add(entry{string(g.kind), k, ops.EntityText(k)})
		}
	}
	slices.SortFunc(entries, func(a, b entry) int {
		return cmp.Or(strings.Compare(a.kind, b.kind), strings.Compare(a.key, b.key), strings.Compare(a.form, b.form))
	})
	row := func(values map[string]string) datapack.Row {
		return datapack.Row{From: datapack.OpenFrom, To: datapack.OpenTo, Values: values}
	}
	rows := []datapack.Row{
		row(map[string]string{"kind": "license", "form": string(license)}),
		row(map[string]string{"kind": "release", "form": libpostalTag}),
	}
	for _, e := range entries {
		rows = append(rows, row(map[string]string{"kind": e.kind, "key": e.key, "form": e.form}))
	}
	return datapack.Meta{Columns: EntityformsColumns, Keys: map[string][]string{}}, rows, nil
}

func EntityFormsOf(p *datapack.Pack) (*ops.EntityForms, error) {
	f := ops.NewEntityForms()
	for r := range p.Rows() {
		switch k := p.Value(r, "kind"); k {
		case "license", "release":
		default:
			f.Add(ops.EntityFormKind(k), p.Value(r, "key"), p.Value(r, "form"))
		}
	}
	if f.Len() == 0 {
		return nil, errors.New("entityforms: no forms")
	}
	return f, nil
}
