package data

import (
	"bufio"
	"bytes"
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

const LibpostalTable = "libpostal"

// libpostal (https://github.com/openvenues/libpostal, MIT) keeps its word lists in
// resources/dictionaries/<language>/<list>.txt, one group of variants per line, the first being the canonical
// one; these are the languages that have each list at tag v1.1.4.
const libpostalTag = "v1.1.4"

type libpostalList struct {
	name  string
	kind  ops.EntityFormKind
	langs string
}

var libpostalLists = []libpostalList{
	{"academic_degrees", ops.FormSuffix, "da de en es id it pl"},
	{"concatenated_suffixes_inseparable", ops.FormJoinedFixed, "af da de is nb nl sv"},
	{"concatenated_suffixes_separable", ops.FormJoined, "af da de fi gsw lb nb nl sv"},
	{"directionals", ops.FormAddress, "af az be bg bs ca cs cy da de en es et fi fr gd gl hi hr hu id is it ja ko lt lv ms nb nl pl pt ro ru sk sl sr sv tr uk zh"},
	{"level_types_numbered", ops.FormAddress, "bg bs ca cs da de el en es et eu fi fr he hr hu id is it ja ko lt lv ms nb nl pl pt ro ru sk sl sr sv tr uk zh"},
	{"level_types_standalone", ops.FormAddress, "bg bs ca cs da de el en es eu fr ga he hr hu id is it lt lv nl pl pt ro ru sk sl sr sv tr uk"},
	{"personal_suffixes", ops.FormSuffix, "de en es pl pt"},
	{"personal_titles", ops.FormTitle, "af ar ast az be bg br bs ca cs cy da de el en es et fa fr ga gl he hi hr hu id it ka ms mt nb nl pap pl pt ro ru sk sl sr sv tr uk vi"},
	{"post_office", ops.FormAddress, "bg bs ca cs da de el en es et eu fi fr he hr hu is it ja ko lt ms nb nl pl pt ro ru sk sl sr sv tr uk zh"},
	{"street_types", ops.FormAddress, "af ar ast az be bg br bs ca cs cy da de el en es et eu fa fi fil fr ga gd gl gsw he hi hr hu id is it ja ka ko lb lt lv ms mt nb nl oc pap pl pt ro ru si sk sl sr sv th tr uk ur vi zh"},
	{"unit_types_numbered", ops.FormAddress, "be bg bs ca cs da de el en es et eu fi fr ga he hr hu id is it lt lv nb nl pl pt ro ru sk sl sr sv tr uk zh"},
	{"unit_types_standalone", ops.FormAddress, "en es id pt"},
}

// ambiguousLanguages have resources/dictionaries/<language>/ambiguous_expansions.txt at libpostal v1.1.4: words
// that may or may not be an abbreviation.
const ambiguousLanguages = "af all ast be bg bs ca cs da de el en es et eu fi fr gl gsw hr hu id is it ja ka lt lv ms mt nb nl pl pt ro ru sk sl sr sv tr uk vi"

func libpostalRecipe() build.Recipe {
	return build.Recipe{
		Snapshot: true,
		License:  "MIT",
		Attribution: "libpostal " + libpostalTag + " dictionaries, Copyright (c) 2015 openvenues, licensed " +
			"under the MIT License, whose text is included in the package (https://github.com/openvenues/libpostal)",
		Sources: func(time.Time) map[string]string {
			base := "https://raw.githubusercontent.com/openvenues/libpostal/" + libpostalTag + "/"
			out := map[string]string{"libpostal-LICENSE": base + "LICENSE"}
			for _, lang := range libpostalLanguages() {
				for _, l := range libpostalLists {
					if slices.Contains(strings.Fields(l.langs), lang) {
						out[sourceName(lang, l.name)] = base + "resources/dictionaries/" + lang + "/" + l.name + ".txt"
					}
				}
			}
			for _, l := range strings.Fields(ambiguousLanguages) {
				out[sourceName(l, "ambiguous_expansions")] = base + "resources/dictionaries/" + l + "/ambiguous_expansions.txt"
			}
			return out
		},
		Build: libpostal,
	}
}

func libpostalLanguages() []string {
	set := map[string]bool{}
	for _, list := range libpostalLists {
		for _, l := range strings.Fields(list.langs) {
			set[l] = true
		}
	}
	return slices.Sorted(maps.Keys(set))
}

func sourceName(lang, list string) string { return "libpostal-" + lang + "-" + list + ".txt" }

func libpostal(sources *os.Root, _ []datapack.Source) (datapack.Meta, []datapack.Row, error) {
	license, err := sources.ReadFile("libpostal-LICENSE")
	if err != nil {
		return datapack.Meta{}, nil, err
	}
	byLanguage := map[string][]group{}
	for _, lang := range libpostalLanguages() {
		ambiguous := map[string]bool{}
		for _, l := range []string{"all", lang} {
			if !slices.Contains(strings.Fields(ambiguousLanguages), l) {
				continue
			}
			b, err := sources.ReadFile(sourceName(l, "ambiguous_expansions"))
			if err != nil {
				return datapack.Meta{}, nil, err
			}
			for line := range strings.Lines(string(b)) {
				for _, v := range strings.Split(line, "|") {
					ambiguous[ops.EntityKey(v)] = true
				}
			}
		}
		if byLanguage[lang], err = libpostalGroups(sources, lang, ambiguous); err != nil {
			return datapack.Meta{}, nil, err
		}
	}
	return formRows(libpostalLanguages(), byLanguage, map[string]string{"license": string(license), "release": libpostalTag})
}

func libpostalGroups(sources *os.Root, lang string, ambiguous map[string]bool) ([]group, error) {
	var groups []group
	for _, l := range libpostalLists {
		list, kind := l.name, l.kind
		if !slices.Contains(strings.Fields(l.langs), lang) {
			continue
		}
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
	return groups, nil
}
