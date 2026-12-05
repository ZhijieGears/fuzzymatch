package compare

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/ZhijieGears/fuzzymatch/bench/rustcall"
	"github.com/ZhijieGears/fuzzymatch/gen"
	"github.com/ZhijieGears/fuzzymatch/ops"
)

type Candidate struct {
	Name      string
	Run       func(c map[string]any) string
	Footprint string
}

const Own = "自己写"

type Part struct {
	Name       string
	File       string
	Cases      func(c map[string]any) bool
	Want       []string
	Candidates []Candidate
}

func param[T any](c map[string]any, k string, def T) T {
	p, _ := c["params"].(map[string]any)
	if v, ok := p[k].(T); ok {
		return v
	}
	return def
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func strs(v any) []string {
	l, _ := v.([]any)
	out := make([]string, len(l))
	for i, x := range l {
		out[i] = str(x)
	}
	return out
}

func encode(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func withMetric(names ...string) func(map[string]any) bool {
	return func(c map[string]any) bool {
		return slices.Contains(names, param(c, "metric", "")) && param(c, "unit", "") == "" && param(c, "preprocess", "") == ""
	}
}

func options(c map[string]any) bool {
	return param(c, "unit", "") != "" || param(c, "preprocess", "") != ""
}

func all(map[string]any) bool { return true }

func rapidfuzzRsCases(c map[string]any) bool {
	m := param(c, "metric", "")
	return m == "ratio" || m == "jaro_winkler"
}

var (
	editMetrics  = []string{"levenshtein"}
	transMetrics = []string{"damerau_levenshtein", "osa"}
	otherEdits   = []string{"hamming", "lcs", "indel"}
	jaroMetrics  = []string{"jaro", "jaro_winkler"}
	fuzzMetrics  = []string{
		"ratio", "partial_ratio", "token_sort_ratio", "token_set_ratio", "token_ratio",
		"partial_token_sort_ratio", "partial_token_set_ratio", "partial_token_ratio", "wratio",
	}
)

var Parts = []Part{
	{"Levenshtein 距离", "compare-strings.json", withMetric(editMetrics...), []string{"distance", "similarity"}, []Candidate{
		{Own, ownCompare, "own"},
		{"agnivade/levenshtein", byDistance(agnivadeDistance), "agnivade-levenshtein"},
		{"hbollon/go-edlib", byDistance(edlibDistance), "go-edlib"},
		{"adrg/strutil", byDistance(strutilDistance), "strutil"},
		{"xrash/smetrics", byDistance(smetricsDistance), "smetrics"},
	}},
	{"Damerau–Levenshtein 与 OSA 距离", "compare-strings.json", withMetric(transMetrics...), []string{"distance", "similarity"}, []Candidate{
		{Own, ownCompare, "own"},
		{"hbollon/go-edlib", byDistance(edlibDistance), "go-edlib"},
	}},
	{"Hamming、LCS 与 Indel 距离", "compare-strings.json", withMetric(otherEdits...), []string{"distance", "similarity"}, []Candidate{
		{Own, ownCompare, "own"},
		{"hbollon/go-edlib", byDistance(edlibDistance), "go-edlib"},
		{"adrg/strutil", byDistance(strutilDistance), "strutil"},
		{"xrash/smetrics", byDistance(smetricsDistance), "smetrics"},
	}},
	{"Jaro 与 Jaro-Winkler", "compare-strings.json", withMetric(jaroMetrics...), []string{"similarity"}, []Candidate{
		{Own, ownCompare, "own"},
		{"hbollon/go-edlib", bySimilarity(edlibSimilarity), "go-edlib"},
		{"adrg/strutil", bySimilarity(strutilSimilarity), "strutil"},
		{"xrash/smetrics", bySimilarity(smetricsSimilarity), "smetrics"},
	}},
	{"RapidFuzz 的比率", "compare-strings.json", withMetric(fuzzMetrics...), []string{"similarity"}, []Candidate{
		{Own, ownCompare, "own"},
		{"charlesvdv/fuzmatch", bySimilarity(fuzmatchSimilarity), "fuzmatch"},
	}},
	{"按字素簇与预处理后比较", "compare-strings.json", options, []string{"distance", "similarity"}, []Candidate{
		{Own, ownCompare, "own"},
	}},
	{"一对多的匹配", "match-strings.json", all, []string{"matches"}, []Candidate{
		{Own, ownMatch, "own"},
		{"rapidfuzz-rs（cgo）", rustMatch(rustcall.Cgo), "rust-cgo"},
		{"rapidfuzz-rs（WASM）", rustMatch(func(ctx context.Context, o rustcall.Options, q string, cs []string) ([]gen.Match, error) {
			return rustWasm()(ctx, o, q, cs)
		}), "rust-wasm"},
	}},
	{"一对多的匹配（rapidfuzz-rs 支持的用例）", "match-strings.json", rapidfuzzRsCases, []string{"matches"}, []Candidate{
		{Own, ownMatch, "own"},
		{"rapidfuzz-rs（cgo）", rustMatch(rustcall.Cgo), "rust-cgo"},
		{"rapidfuzz-rs（WASM）", rustMatch(func(ctx context.Context, o rustcall.Options, q string, cs []string) ([]gen.Match, error) {
			return rustWasm()(ctx, o, q, cs)
		}), "rust-wasm"},
	}},
	{"Soundex 与 Refined Soundex", "encode-phonetic.json", algorithms("soundex", "refined_soundex"), []string{"codes"}, []Candidate{
		{Own, ownPhonetic, "own"},
		{"dotcypress/phonetics", oneCode(dotcypressCode), "dotcypress-phonetics"},
		{"tilotech/go-phonetics", oneCode(tilotechCode), "tilotech-phonetics"},
		{"xrash/smetrics", oneCode(smetricsCode), "smetrics"},
	}},
	{"Metaphone 与 Double Metaphone", "encode-phonetic.json", algorithms("metaphone", "double_metaphone"), []string{"codes"}, []Candidate{
		{Own, ownPhonetic, "own"},
		{"dotcypress/phonetics", oneCode(dotcypressCode), "dotcypress-phonetics"},
		{"tilotech/go-phonetics", oneCode(tilotechCode), "tilotech-phonetics"},
	}},
	{"Kölner Phonetik", "encode-phonetic.json", algorithms("cologne"), []string{"codes"}, []Candidate{
		{Own, ownPhonetic, "own"},
		{"tilotech/go-phonetics", oneCode(tilotechCode), "tilotech-phonetics"},
		{"Regis24GmbH/go-phonetics", oneCode(regisCode), "regis24-phonetics"},
	}},
	{"NYSIIS、Match Rating 与 Caverphone 2", "encode-phonetic.json", algorithms("nysiis", "match_rating", "caverphone2"), []string{"codes"}, []Candidate{
		{Own, ownPhonetic, "own"},
	}},
	{"Daitch–Mokotoff Soundex", "encode-phonetic.json", algorithms("daitch_mokotoff"), []string{"codes"}, []Candidate{
		{Own, ownPhonetic, "own"},
	}},
	{"简称", "match-abbreviations.json", all, []string{"match", "long_form"}, []Candidate{
		{Own, ownAbbreviation, "own"},
	}},
	{"实体对齐", "compare-entities.json", all, []string{"similarity", "a", "b", "forms_match", "numbers_match"}, []Candidate{
		{Own, ownEntity, "own-entities"},
	}},
	{"记录去重", "dedup-records.json", all, []string{"pairs", "clusters"}, []Candidate{
		{Own, ownDedup, "own"},
	}},
}

func ownAbbreviation(c map[string]any) string {
	r := ops.Abbreviation(str(c["short"]), str(c["long"]))
	out := map[string]any{"match": r.Match}
	if l, ok := r.LongForm.Get(); ok {
		out["long_form"] = l
	}
	return encode(out)
}

func ownCompare(c map[string]any) string {
	e := ops.NewEncoder(gen.Unit(param(c, "unit", "code_point")), gen.Preprocess(param(c, "preprocess", "none")))
	r := e.Compare(gen.Metric(param(c, "metric", "")), str(c["a"]), str(c["b"]))
	out := map[string]any{"similarity": r.Similarity}
	if d, ok := r.Distance.Get(); ok {
		out["distance"] = d
	}
	return encode(out)
}

func ownMatch(c map[string]any) string {
	e := ops.NewEncoder(gen.Unit(param(c, "unit", "code_point")), gen.Preprocess(param(c, "preprocess", "none")))
	o := ops.MatchOptions{Metric: gen.Metric(param(c, "metric", "")), Limit: int(param(c, "limit", 5.0)), Cutoff: param(c, "cutoff", 0.0)}
	r := e.Match(o, []string{str(c["query"])}, strs(param[any](c, "choices", nil)))
	return encode(r[0].Matches)
}

func BenchPart(name string) string { return strings.ReplaceAll(name, " ", "_") }

func Find(names []string) ([]Part, error) {
	if len(names) == 0 {
		return Parts, nil
	}
	var out []Part
	for _, n := range names {
		i := slices.IndexFunc(Parts, func(p Part) bool { return p.Name == n })
		if i < 0 {
			return nil, fmt.Errorf("no part named %q", n)
		}
		out = append(out, Parts[i])
	}
	return out, nil
}

var rustWasm = sync.OnceValue(func() func(context.Context, rustcall.Options, string, []string) ([]gen.Match, error) {
	f, err := rustcall.Wasm(10000, 64*1024, 100)
	if err != nil {
		panic(err)
	}
	return f
})

func rustMatch(call func(context.Context, rustcall.Options, string, []string) ([]gen.Match, error)) func(map[string]any) string {
	return func(c map[string]any) string {
		o := rustcall.Options{
			Metric: gen.Metric(param(c, "metric", "")), Unit: gen.Unit(param(c, "unit", "code_point")),
			Preprocess: gen.Preprocess(param(c, "preprocess", "none")), Limit: int(param(c, "limit", 5.0)), Cutoff: param(c, "cutoff", 0.0),
		}
		ms, err := call(context.Background(), o, str(c["query"]), strs(param[any](c, "choices", nil)))
		if err != nil {
			return err.Error()
		}
		return encode(ms)
	}
}
