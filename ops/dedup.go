package ops

import (
	"context"
	"slices"
	"strconv"

	"github.com/ZhijieGears/fuzzymatch/gen"
)

type dedupField struct {
	name    string
	metric  gen.Metric
	weight  float64
	encoder *Encoder
}

func blockKeys(b gen.Blocking, value string) []string {
	if b.Method == gen.BlockingMethodPhonetic {
		return Phonetic(b.Algorithm.Or(gen.PhoneticAlgorithmSoundex), value).Codes
	}
	v := DefaultProcess(value)
	if v == "" {
		return nil
	}
	if b.Method == gen.BlockingMethodPrefix {
		r := []rune(v)
		v = string(r[:min(len(r), b.Length.Or(3))])
	}
	return []string{v}
}

func find(parent []int, i int) int {
	for parent[i] != i {
		parent[i] = parent[parent[i]]
		i = parent[i]
	}
	return i
}

func Dedup(ctx context.Context, req *gen.DedupRequest) (*gen.DedupResult, error) {
	fields := make([]dedupField, len(req.Fields))
	for i, f := range req.Fields {
		fields[i] = dedupField{f.Name, f.Metric, f.Weight.Or(1), NewEncoder(gen.UnitCodePoint, f.Preprocess.Or(gen.PreprocessNone))}
	}
	n := len(req.Records)
	values := make([][][]rune, n)
	for i, r := range req.Records {
		values[i] = make([][]rune, len(fields))
		for k, f := range fields {
			if v := r[f.name]; v != "" {
				values[i][k] = f.encoder.Encode(v)
			}
		}
	}
	similarity := func(i, j int) (float64, bool) {
		sum, weights := 0.0, 0.0
		for k, f := range fields {
			a, b := values[i][k], values[j][k]
			if a == nil || b == nil {
				continue
			}
			_, _, s := f.encoder.Score(f.metric, a, b)
			sum += f.weight * s
			weights += f.weight
		}
		if weights == 0 {
			return 0, false
		}
		return round(sum / weights), true
	}

	blocks := map[string][]int{}
	keys := make([][]string, n)
	for r, b := range req.Blocking {
		prefix := strconv.Itoa(r) + "\x00"
		for i, rec := range req.Records {
			v := rec[b.Field]
			if v == "" {
				continue
			}
			for _, k := range blockKeys(b, v) {
				k = prefix + k
				if l := blocks[k]; len(l) == 0 || l[len(l)-1] != i {
					blocks[k] = append(l, i)
					keys[i] = append(keys[i], k)
				}
			}
		}
	}

	out := &gen.DedupResult{Pairs: []gen.DedupPair{}, Clusters: [][]int{}}
	parent := make([]int, n)
	for i := range parent {
		parent[i] = i
	}
	compared := 0
	compare := func(i, j int) error {
		if compared++; compared%4096 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		if s, ok := similarity(i, j); ok && s >= req.Threshold {
			out.Pairs = append(out.Pairs, gen.DedupPair{A: i, B: j, Similarity: s})
			parent[find(parent, j)] = find(parent, i)
		}
		return nil
	}
	if len(req.Blocking) == 0 {
		for i := range n {
			for j := i + 1; j < n; j++ {
				if err := compare(i, j); err != nil {
					return nil, err
				}
			}
		}
	} else {
		seen := make([]int, n)
		for i := range n {
			var with []int
			for _, k := range keys[i] {
				for _, j := range blocks[k] {
					if j > i && seen[j] != i+1 {
						seen[j] = i + 1
						with = append(with, j)
					}
				}
			}
			slices.Sort(with)
			for _, j := range with {
				if err := compare(i, j); err != nil {
					return nil, err
				}
			}
		}
	}

	groups := map[int][]int{}
	var roots []int
	for i := range n {
		r := find(parent, i)
		if len(groups[r]) == 0 {
			roots = append(roots, r)
		}
		groups[r] = append(groups[r], i)
	}
	for _, r := range roots {
		if len(groups[r]) > 1 {
			out.Clusters = append(out.Clusters, groups[r])
		}
	}
	return out, nil
}
