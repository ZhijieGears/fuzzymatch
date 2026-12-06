package cases

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/ZhijieGears/fuzzymatch/internal/casejson"
)

type Source struct {
	File     string
	Select   func(c map[string]any) bool
	Generate func() []map[string]any
}

func param(c map[string]any, k string) string {
	p, _ := c["params"].(map[string]any)
	s, _ := p[k].(string)
	return s
}

// metrics selects the compareStrings cases of these metrics on code points without preprocessing.
func metrics(names ...string) func(map[string]any) bool {
	return func(c map[string]any) bool {
		return slices.Contains(names, param(c, "metric")) && param(c, "unit") == "" && param(c, "preprocess") == ""
	}
}

func algorithms(names ...string) func(map[string]any) bool {
	return func(c map[string]any) bool { return slices.Contains(names, param(c, "algorithm")) }
}

const stringCases, phoneticCases = "compare-strings.json", "encode-phonetic.json"

var Sources = map[string]Source{
	"Levenshtein 距离":               {File: stringCases, Select: metrics("levenshtein")},
	"Damerau–Levenshtein 与 OSA 距离": {File: stringCases, Select: metrics("damerau_levenshtein", "osa")},
	"Hamming、LCS 与 Indel 距离":       {File: stringCases, Select: metrics("hamming", "lcs", "indel")},
	"Jaro 与 Jaro-Winkler":          {File: stringCases, Select: metrics("jaro", "jaro_winkler")},
	"RapidFuzz 的比率": {File: stringCases, Select: metrics("ratio", "partial_ratio", "token_sort_ratio", "token_set_ratio",
		"token_ratio", "partial_token_sort_ratio", "partial_token_set_ratio", "partial_token_ratio", "wratio")},
	"按字素簇与预处理后比较": {File: stringCases, Select: func(c map[string]any) bool {
		return param(c, "unit") != "" || param(c, "preprocess") != ""
	}},
	"一对多的匹配":                             {File: "match-strings.json"},
	"Soundex 与 Refined Soundex":          {File: phoneticCases, Select: algorithms("soundex", "refined_soundex")},
	"Metaphone 与 Double Metaphone":       {File: phoneticCases, Select: algorithms("metaphone", "double_metaphone")},
	"Kölner Phonetik":                    {File: phoneticCases, Select: algorithms("cologne")},
	"NYSIIS、Match Rating 与 Caverphone 2": {File: phoneticCases, Select: algorithms("nysiis", "match_rating", "caverphone2")},
	"Daitch–Mokotoff Soundex":            {File: phoneticCases, Select: algorithms("daitch_mokotoff")},
	"简称":                                 {File: "match-abbreviations.json"},
	"实体对齐":                               {File: "compare-entities.json"},
	"记录去重":                               {File: "dedup-records.json"},
}

func Of(part string) (Source, error) {
	s, ok := Sources[part]
	if !ok {
		return Source{}, fmt.Errorf("no case source for part %q in bench/cases", part)
	}
	return s, nil
}

func (s Source) Read(part, root string) ([]map[string]any, []string, error) {
	var out []map[string]any
	var echo []string
	if s.File != "" {
		b, err := os.ReadFile(filepath.Join(root, "tests", "cases", s.File))
		if err != nil {
			return nil, nil, err
		}
		var f struct {
			Echo  []string         `json:"echo"`
			Cases []map[string]any `json:"cases"`
		}
		if err := casejson.Decode(b, &f); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", s.File, err)
		}
		echo = f.Echo
		for _, c := range f.Cases {
			if s.Select == nil || s.Select(c) {
				out = append(out, c)
			}
		}
	}
	if s.Generate != nil {
		out = append(out, s.Generate()...)
	}
	if len(out) == 0 {
		return nil, nil, fmt.Errorf("%s: no cases selected from the file %q and none generated", part, s.File)
	}
	return out, echo, nil
}
