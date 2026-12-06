package compare

import (
	"fmt"
	"slices"

	"github.com/ZhijieGears/devkit/go/bench"

	"github.com/ZhijieGears/fuzzymatch/bench/adapt/agnivade"
	"github.com/ZhijieGears/fuzzymatch/bench/adapt/dotcypress"
	"github.com/ZhijieGears/fuzzymatch/bench/adapt/edlib"
	"github.com/ZhijieGears/fuzzymatch/bench/adapt/fuzmatch"
	"github.com/ZhijieGears/fuzzymatch/bench/adapt/own"
	"github.com/ZhijieGears/fuzzymatch/bench/adapt/ownentity"
	"github.com/ZhijieGears/fuzzymatch/bench/adapt/regis24"
	"github.com/ZhijieGears/fuzzymatch/bench/adapt/smetrics"
	"github.com/ZhijieGears/fuzzymatch/bench/adapt/strutil"
	"github.com/ZhijieGears/fuzzymatch/bench/adapt/tilotech"
	"github.com/ZhijieGears/fuzzymatch/bench/adapt/value"
	"github.com/ZhijieGears/fuzzymatch/bench/cases"
	"github.com/ZhijieGears/fuzzymatch/internal/casejson"
)

const Own = "自己写"

type Candidate struct {
	Name      string
	Footprint string
	Prepare   func(c map[string]any) any
	Run       func(in any) any
	Same      bool
}

func (c Candidate) Input(k map[string]any) any {
	if c.Prepare == nil {
		return k
	}
	return c.Prepare(k)
}

type Part struct {
	Name       string
	Input      []string
	Candidates []Candidate
	Check      func(got any, k map[string]any) bool
}

func pair(name, footprint string, run func(any) any) Candidate {
	return Candidate{Name: name, Footprint: footprint, Prepare: value.PreparePair, Run: run}
}

func name(n, footprint string, run func(any) any) Candidate {
	return Candidate{Name: n, Footprint: footprint, Prepare: value.PrepareName, Run: run}
}

var (
	pairInput = []string{"a", "b"}
	ownPair   = Candidate{Name: Own, Prepare: own.PrepareCompare, Run: own.Compare}
	ownName   = Candidate{Name: Own, Prepare: value.PrepareName, Run: own.Phonetic}
	phonetic  = []string{"value"}
)

func footprint(c Candidate, program string) Candidate {
	c.Footprint = program
	return c
}

// Parts lists, for the parts timed under the gate of launchpad docs/platform/gears.md section 2.3 (at least two
// candidates pass fit: Levenshtein 距离, Damerau–Levenshtein 与 OSA 距离), only those candidates, each with its
// footprint program; the other parts list every candidate without one, for their case counts.
var Parts = []Part{
	{Name: "Levenshtein 距离", Input: pairInput, Candidates: []Candidate{
		footprint(ownPair, "own-levenshtein"), pair("agnivade/levenshtein", "agnivade-levenshtein", agnivade.Run),
		pair("hbollon/go-edlib", "edlib-levenshtein", edlib.Run),
		{Name: "adrg/strutil", Footprint: "strutil-levenshtein", Prepare: strutil.Prepare, Run: strutil.Run},
	}},
	{Name: "Damerau–Levenshtein 与 OSA 距离", Input: pairInput, Candidates: []Candidate{
		footprint(ownPair, "own-transpositions"), pair("hbollon/go-edlib", "edlib-transpositions", edlib.Run),
	}},
	{Name: "Hamming、LCS 与 Indel 距离", Input: pairInput, Candidates: []Candidate{
		ownPair, pair("hbollon/go-edlib", "", edlib.Run),
		{Name: "adrg/strutil", Prepare: strutil.Prepare, Run: strutil.Run},
		pair("xrash/smetrics", "", smetrics.Run),
	}},
	{Name: "Jaro 与 Jaro-Winkler", Input: pairInput, Candidates: []Candidate{
		ownPair, pair("hbollon/go-edlib", "", edlib.Run),
		{Name: "adrg/strutil", Prepare: strutil.Prepare, Run: strutil.Run},
		pair("xrash/smetrics", "", smetrics.Run),
	}},
	{Name: "RapidFuzz 的比率", Input: pairInput, Candidates: []Candidate{ownPair, pair("charlesvdv/fuzmatch", "", fuzmatch.Run)}},
	{Name: "按字素簇与预处理后比较", Input: pairInput, Candidates: []Candidate{ownPair}},
	{Name: "一对多的匹配", Input: []string{"query"}, Candidates: []Candidate{{Name: Own, Prepare: own.PrepareMatch, Run: own.Match}}},
	{Name: "Soundex 与 Refined Soundex", Input: phonetic, Candidates: []Candidate{
		ownName, name("dotcypress/phonetics", "", dotcypress.Run), name("tilotech/go-phonetics", "", tilotech.Run),
		name("xrash/smetrics", "", smetrics.Soundex),
	}},
	{Name: "Metaphone 与 Double Metaphone", Input: phonetic, Candidates: []Candidate{
		ownName, name("dotcypress/phonetics", "", dotcypress.Run), name("tilotech/go-phonetics", "", tilotech.Run),
	}},
	{Name: "Kölner Phonetik", Input: phonetic, Candidates: []Candidate{
		ownName, name("tilotech/go-phonetics", "", tilotech.Run),
		name("Regis24GmbH/go-phonetics", "", regis24.Run),
	}},
	{Name: "NYSIIS、Match Rating 与 Caverphone 2", Input: phonetic, Candidates: []Candidate{ownName}},
	{Name: "Daitch–Mokotoff Soundex", Input: phonetic, Candidates: []Candidate{ownName}},
	{Name: "简称", Input: []string{"short", "long"}, Candidates: []Candidate{
		{Name: Own, Prepare: own.PrepareAbbreviation, Run: own.Abbreviation},
	}},
	{Name: "实体对齐", Input: []string{"a_text", "b_text"}, Candidates: []Candidate{
		{Name: Own, Prepare: ownentity.Prepare, Run: ownentity.Run},
	}},
	{Name: "记录去重", Candidates: []Candidate{{Name: Own, Prepare: own.PrepareDedup, Run: own.Dedup}}},
}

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

func (p Part) OwnIndex() int {
	return slices.IndexFunc(p.Candidates, func(c Candidate) bool { return c.Name == Own })
}

func (p Part) Cases(root string) ([]map[string]any, []string, error) {
	src, err := cases.Of(p.Name)
	if err != nil {
		return nil, nil, err
	}
	return src.Read(p.Name, root)
}

func (p Part) BenchCandidates(cs []map[string]any, echo []string) []bench.Candidate {
	out := make([]bench.Candidate, len(p.Candidates))
	for i, c := range p.Candidates {
		out[i] = bench.Candidate{Calls: make([]func(), len(cs)), Pass: make([]bool, len(cs)), Same: c.Same}
		for j, k := range cs {
			in := c.Input(k)
			out[i].Calls[j] = func() { c.Run(in) }
			out[i].Pass[j] = p.Passes(c, in, k, echo)
		}
	}
	return out
}

func (p Part) Passes(c Candidate, in any, k map[string]any, echo []string) (pass bool) {
	defer func() {
		if recover() != nil {
			pass = false
		}
	}()
	if p.Check != nil {
		return p.Check(c.Run(in), k)
	}
	return casejson.Matches(c.Run(in), k, p.Input, echo)
}
