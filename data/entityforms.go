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
	"unicode/utf16"
	"unicode/utf8"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/fuzzymatch/ops"
)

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

// GLEIF publishes the ISO 20275 entity legal forms code list under CC0
// (https://www.gleif.org/en/about-lei/code-lists/iso-20275-entity-legal-forms-code-list).
const elfURL = "https://www.gleif.org/lei-data/code-lists/iso-20275-entity-legal-forms-code-list/2026-02-19-elf-code-list-v1.6.csv"

// elfCountries are the countries of the code list v1.6 (its column Country Code (ISO 3166-1)); a build checks them.
const elfCountries = "AE AG AM AR AT AU AW AZ BB BE BG BH BJ BM BN BO BQ BR BS BW BY BZ CA CH CK CL CN CO CR CW CY CZ DE DK DO EC EE ES FI FJ FO FR GB GG GH GI GR GT GU HK HN HR HU ID IE IL IM IN IS IT JE JM JO JP KH KN KR KW KY LI LS LT LU LV MC MH MK MM MT MU MX MY NE NG NL NO NP NZ OM PA PE PG PH PK PL PR PT PY QA RO RS RU SA SB SC SE SG SI SK SM SR SX TH TN TO TR TV TW TZ US UY VC VG VI VN VU WS XK ZA"

// The State Council's statistics bureau and market regulator classify China's registered entity types in
// 关于市场主体统计分类的划分规定 (2023, https://www.stats.gov.cn/sj/tjbz/gjtjbz/202302/P020230213403207998823.doc);
// article 7 of the Company Law (中华人民共和国公司法, 2023, https://www.gov.cn/yaowen/liebiao/202312/content_6923395.htm)
// allows 有限公司 and 股份公司 for 有限责任公司 and 股份有限公司; article 7 of the partnership registration rules
// (中华人民共和国合伙企业登记管理办法, 2019, https://www.gov.cn/gongbao/content/2019/content_5468859.htm) has
// partnerships add 普通合伙, 特殊普通合伙 or 有限合伙 after their form. Normative documents, regulations and laws
// have no copyright in China (Copyright Law article 5).
const (
	cnTypesURL       = "https://www.stats.gov.cn/sj/tjbz/gjtjbz/202302/P020230213403207998823.doc"
	cnLawURL         = "https://www.gov.cn/yaowen/liebiao/202312/content_6923395.htm"
	cnPartnershipURL = "https://www.gov.cn/gongbao/content/2019/content_5468859.htm"
)

var cnForms = [][]string{
	{"有限责任公司", "有限公司"},
	{"股份有限公司", "股份公司"},
	{"一人有限责任公司"},
	{"合伙企业"},
	{"普通合伙企业", "普通合伙"},
	{"特殊普通合伙企业", "特殊普通合伙"},
	{"有限合伙企业", "有限合伙"},
	{"个人独资企业"},
	{"股份合作企业"},
	{"联营企业"},
	{"全民所有制企业"},
	{"集体所有制企业"},
	{"农民专业合作社"},
	{"个体工商户"},
}

var cnFiles = []string{"cn-company-law.html", "cn-entity-types.doc", "cn-partnership-registration.html"}

func countrySources() map[string]string {
	return map[string]string{
		"elf-code-list.csv": elfURL, "cn-entity-types.doc": cnTypesURL, "cn-company-law.html": cnLawURL,
		"cn-partnership-registration.html": cnPartnershipURL,
	}
}

func languageSources(lang string) map[string]string {
	base := "https://raw.githubusercontent.com/openvenues/libpostal/" + libpostalTag + "/"
	out := map[string]string{"libpostal-LICENSE": base + "LICENSE"}
	for _, l := range libpostalLists {
		if slices.Contains(strings.Fields(l.langs), lang) {
			out[sourceName(lang, l.name)] = base + "resources/dictionaries/" + lang + "/" + l.name + ".txt"
		}
	}
	for _, l := range []string{"all", lang} {
		if slices.Contains(strings.Fields(ambiguousLanguages), l) {
			out[sourceName(l, "ambiguous_expansions")] = base + "resources/dictionaries/" + l + "/ambiguous_expansions.txt"
		}
	}
	return out
}

func entityLanguages() []string {
	set := map[string]bool{}
	for _, list := range libpostalLists {
		for _, l := range strings.Fields(list.langs) {
			set[l] = true
		}
	}
	return slices.Sorted(maps.Keys(set))
}

const EntityformsTable = "entityforms"

func Recipes() map[string]build.Recipe {
	var units []string
	for _, cc := range strings.Fields(elfCountries) {
		units = append(units, datapack.CountryUnit+cc)
	}
	for _, lang := range entityLanguages() {
		units = append(units, datapack.LangUnit+lang)
	}
	return map[string]build.Recipe{EntityformsTable: {
		Snapshot: true,
		Sources: func(time.Time) map[string]string {
			out := countrySources()
			for _, lang := range entityLanguages() {
				maps.Copy(out, languageSources(lang))
			}
			return out
		},
		Units: units,
		Unit:  entityformsUnit,
	}}
}

func entityformsUnit(unit string) build.Package {
	if lang, ok := strings.CutPrefix(unit, datapack.LangUnit); ok {
		return build.Package{
			License: "MIT",
			Attribution: "libpostal " + libpostalTag + " dictionaries, Copyright (c) 2015 openvenues, licensed " +
				"under the MIT License, whose text is included in the package (https://github.com/openvenues/libpostal)",
			Files: slices.Collect(maps.Keys(languageSources(lang))),
			Build: func(sources *os.Root, _ []datapack.Source) (datapack.Meta, []datapack.Row, error) {
				return languageForms(sources, lang)
			},
		}
	}
	cc := strings.TrimPrefix(unit, datapack.CountryUnit)
	p := build.Package{
		License: "CC0-1.0", Attribution: "ISO 20275 entity legal forms code list v1.6 by GLEIF, CC0 (https://www.gleif.org)",
		Files: []string{"elf-code-list.csv"},
		Build: func(sources *os.Root, _ []datapack.Source) (datapack.Meta, []datapack.Row, error) {
			return countryForms(sources, cc)
		},
	}
	if cc == "CN" {
		p.Attribution += "; 关于市场主体统计分类的划分规定 (2023, " + cnTypesURL + "), 中华人民共和国公司法 (2023) article 7 (" +
			cnLawURL + ") and 中华人民共和国合伙企业登记管理办法 (2019) article 7 (" + cnPartnershipURL + ")"
		p.Files = append(p.Files, cnFiles...)
	}
	return p
}

func sourceName(lang, list string) string { return "libpostal-" + lang + "-" + list + ".txt" }

type group struct {
	kind  ops.EntityFormKind
	head  string
	keys  []string
	plain []string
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

func elfGroups(b []byte, cc string) ([]group, error) {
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
	country := "Country Code (ISO 3166-1)"
	names := []string{
		country, "Entity Legal Form name Local name", "Abbreviations Local language",
		"Entity Legal Form name Transliterated name (per ISO 01-140-10)", "Abbreviations transliterated",
	}
	for _, n := range names {
		if _, ok := col[n]; !ok {
			return nil, fmt.Errorf("elf-code-list.csv: no column %q", n)
		}
	}
	listed := map[string]bool{}
	for _, row := range rows[1:] {
		if c := row[col[country]]; c != "" {
			listed[c] = true
		}
	}
	if got := strings.Join(slices.Sorted(maps.Keys(listed)), " "); got != elfCountries {
		return nil, fmt.Errorf("elf-code-list.csv: countries %q, not elfCountries", got)
	}
	var groups []group
	for _, row := range rows[1:] {
		if row[col[country]] != cc {
			continue
		}
		var keys []string
		for _, n := range names[1:] {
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

func countryForms(sources *os.Root, cc string) (datapack.Meta, []datapack.Row, error) {
	elf, err := sources.ReadFile("elf-code-list.csv")
	if err != nil {
		return datapack.Meta{}, nil, err
	}
	groups, err := elfGroups(elf, cc)
	if err != nil {
		return datapack.Meta{}, nil, err
	}
	if cc == "CN" {
		cn, err := cnGroups(sources)
		if err != nil {
			return datapack.Meta{}, nil, err
		}
		groups = append(groups, cn...)
	}
	return entityRows(groups, nil)
}

func cnGroups(sources *os.Root) ([]group, error) {
	doc, err := sources.ReadFile("cn-entity-types.doc")
	if err != nil {
		return nil, err
	}
	law, err := sources.ReadFile("cn-company-law.html")
	if err != nil {
		return nil, err
	}
	partnership, err := sources.ReadFile("cn-partnership-registration.html")
	if err != nil {
		return nil, err
	}
	units := make([]uint16, len(doc)/2)
	for i := range units {
		units[i] = uint16(doc[2*i]) | uint16(doc[2*i+1])<<8
	}
	text := string(utf16.Decode(units)) + string(law) + string(partnership)
	var groups []group
	for _, names := range cnForms {
		var keys []string
		for _, n := range names {
			if !strings.Contains(text, n) {
				return nil, fmt.Errorf("cn: %s is not in the archived sources", n)
			}
			keys = append(keys, ops.EntityKey(n))
		}
		groups = append(groups, group{kind: ops.FormCompany, head: ops.EntityText(names[0]), keys: keys})
	}
	return groups, nil
}

func languageForms(sources *os.Root, lang string) (datapack.Meta, []datapack.Row, error) {
	license, err := sources.ReadFile("libpostal-LICENSE")
	if err != nil {
		return datapack.Meta{}, nil, err
	}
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
	groups, err := libpostalGroups(sources, lang, ambiguous)
	if err != nil {
		return datapack.Meta{}, nil, err
	}
	return entityRows(groups, []string{string(license), libpostalTag})
}

func entityRows(groups []group, license []string) (datapack.Meta, []datapack.Row, error) {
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
	if len(entries) == 0 {
		return datapack.Meta{}, nil, errors.New("entityforms: no forms")
	}
	slices.SortFunc(entries, func(a, b entry) int {
		return cmp.Or(strings.Compare(a.kind, b.kind), strings.Compare(a.key, b.key), strings.Compare(a.form, b.form))
	})
	row := func(values map[string]string) datapack.Row {
		return datapack.Row{From: datapack.OpenFrom, To: datapack.OpenTo, Values: values}
	}
	var rows []datapack.Row
	if license != nil {
		rows = append(rows, row(map[string]string{"kind": "license", "form": license[0]}),
			row(map[string]string{"kind": "release", "form": license[1]}))
	}
	for _, e := range entries {
		rows = append(rows, row(map[string]string{"kind": e.kind, "key": e.key, "form": e.form}))
	}
	return datapack.Meta{Columns: []string{"kind", "key", "form"}, Keys: map[string][]string{}}, rows, nil
}

func addEntityForms(f *ops.EntityForms, p *datapack.Pack, seen map[string]string) {
	for r := range p.Rows() {
		switch k := p.Value(r, "kind"); k {
		case "license", "release":
		default:
			form := p.Value(r, "form")
			if s, ok := seen[form]; ok {
				form = s
			} else {
				seen[form] = form
			}
			f.Add(ops.EntityFormKind(k), p.Value(r, "key"), form)
		}
	}
}
