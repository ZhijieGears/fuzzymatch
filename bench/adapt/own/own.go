// Package own adapts the Gear's own implementation (ops) for the parts without data.
package own

import (
	"context"
	"encoding/json"

	"github.com/ZhijieGears/fuzzymatch/gen"
	"github.com/ZhijieGears/fuzzymatch/ops"

	"github.com/ZhijieGears/fuzzymatch/bench/adapt/value"
)

func or(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

type pair struct {
	e      *ops.Encoder
	metric gen.Metric
	a, b   string
}

func PrepareCompare(c map[string]any) any {
	p := value.PreparePair(c).(value.Pair)
	e := ops.NewEncoder(gen.Unit(or(p.Unit, string(gen.UnitCodePoint))), gen.Preprocess(or(p.Preprocess, string(gen.PreprocessNone))))
	return pair{e, gen.Metric(p.Metric), p.A, p.B}
}

func Compare(in any) any {
	p := in.(pair)
	r := p.e.Compare(p.metric, p.a, p.b)
	d, ok := r.Distance.Get()
	return value.Scores{Distance: d, HasDistance: ok, Similarity: r.Similarity}
}

type query struct {
	e       *ops.Encoder
	o       ops.MatchOptions
	queries []string
	choices []string
}

func PrepareMatch(c map[string]any) any {
	p := value.PreparePair(c).(value.Pair)
	e := ops.NewEncoder(gen.Unit(or(p.Unit, string(gen.UnitCodePoint))), gen.Preprocess(or(p.Preprocess, string(gen.PreprocessNone))))
	o := ops.MatchOptions{
		Metric: gen.Metric(p.Metric), Limit: int(value.Number(value.Param(c, "limit"), 5)),
		Cutoff: value.Number(value.Param(c, "cutoff"), 0),
	}
	return query{e, o, []string{value.Str(c["query"])}, value.Strs(value.Param(c, "choices"))}
}

func Match(in any) any {
	q := in.(query)
	return &q.e.Match(q.o, q.queries, q.choices)[0]
}

func Phonetic(in any) any {
	n := in.(value.Name)
	return value.Codes(ops.Phonetic(gen.PhoneticAlgorithm(n.Algorithm), n.Value).Codes)
}

type abbreviation struct{ short, long string }

func PrepareAbbreviation(c map[string]any) any {
	return abbreviation{value.Str(c["short"]), value.Str(c["long"])}
}

func Abbreviation(in any) any {
	a := in.(abbreviation)
	r := ops.Abbreviation(a.short, a.long)
	return &r
}

func PrepareDedup(c map[string]any) any {
	b, err := json.Marshal(c["request"])
	if err != nil {
		panic(err)
	}
	var req gen.DedupRequest
	if err := req.UnmarshalJSON(b); err != nil {
		panic(err)
	}
	return &req
}

func Dedup(in any) any {
	r, err := ops.Dedup(context.Background(), in.(*gen.DedupRequest))
	if err != nil {
		panic(err)
	}
	return r
}
