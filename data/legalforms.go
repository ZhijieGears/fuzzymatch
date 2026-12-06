package data

import (
	"bytes"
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

const LegalformsTable = "legalforms"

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

func legalformsRecipe() build.Recipe {
	return build.Recipe{
		Snapshot: true,
		License:  "CC0-1.0",
		Attribution: "ISO 20275 entity legal forms code list v1.6 by GLEIF, CC0 (https://www.gleif.org); for CN " +
			"关于市场主体统计分类的划分规定 (2023, " + cnTypesURL + "), 中华人民共和国公司法 (2023) article 7 (" + cnLawURL +
			") and 中华人民共和国合伙企业登记管理办法 (2019) article 7 (" + cnPartnershipURL + ")",
		Sources: func(time.Time) map[string]string {
			return map[string]string{
				"elf-code-list.csv": elfURL, "cn-entity-types.doc": cnTypesURL, "cn-company-law.html": cnLawURL,
				"cn-partnership-registration.html": cnPartnershipURL,
			}
		},
		Build: legalforms,
	}
}

func legalforms(sources *os.Root, _ []datapack.Source) (datapack.Meta, []datapack.Row, error) {
	elf, err := sources.ReadFile("elf-code-list.csv")
	if err != nil {
		return datapack.Meta{}, nil, err
	}
	byCountry, err := elfGroups(elf)
	if err != nil {
		return datapack.Meta{}, nil, err
	}
	cn, err := cnGroups(sources)
	if err != nil {
		return datapack.Meta{}, nil, err
	}
	byCountry["CN"] = append(byCountry["CN"], cn...)
	return formRows(strings.Fields(elfCountries), byCountry, nil)
}

func elfGroups(b []byte) (map[string][]group, error) {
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
	out := map[string][]group{}
	listed := map[string]bool{}
	for _, row := range rows[1:] {
		cc := row[col[country]]
		if cc == "" {
			continue
		}
		listed[cc] = true
		var keys []string
		for _, n := range names[1:] {
			for _, v := range strings.Split(row[col[n]], ";") {
				if k := ops.EntityKey(v); k != "" && utf8.RuneCountInString(k) > 1 {
					keys = append(keys, k)
				}
			}
		}
		if len(keys) > 0 {
			out[cc] = append(out[cc], group{kind: ops.FormCompany, head: ops.EntityText(keys[0]), keys: keys})
		}
	}
	if got := strings.Join(slices.Sorted(maps.Keys(listed)), " "); got != elfCountries {
		return nil, fmt.Errorf("elf-code-list.csv: countries %q, not elfCountries", got)
	}
	return out, nil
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
