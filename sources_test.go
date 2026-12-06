package fuzzymatch

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ZhijieGears/fuzzymatch/gen"
	"github.com/ZhijieGears/fuzzymatch/internal/casejson"
	"github.com/ZhijieGears/fuzzymatch/ops"
)

func readSource(t *testing.T, v any, path ...string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(append([]string{"tests", "sources"}, path...)...))
	if err == nil {
		err = casejson.Decode(b, v)
	}
	if err != nil {
		t.Fatal(err)
	}
}

// TestStringsAgainstRapidFuzz compares every metric with RapidFuzz 3.14.7, the reference, on random pairs up to 200
// symbols that tests/sources/rapidfuzz/random.py wrote.
func TestStringsAgainstRapidFuzz(t *testing.T) {
	var f struct {
		Vectors []struct {
			Metric     gen.Metric
			A, B       string
			Distance   *int
			Similarity float64
		}
	}
	readSource(t, &f, "rapidfuzz", "random-pairs.json")
	if len(f.Vectors) == 0 {
		t.Fatal("no vectors")
	}
	e := ops.NewEncoder(gen.UnitCodePoint, gen.PreprocessNone)
	for _, v := range f.Vectors {
		r := e.Compare(v.Metric, v.A, v.B)
		if r.Similarity != v.Similarity || v.Distance != nil && r.Distance.Or(-1) != *v.Distance {
			t.Errorf("%s %q %q: own %v, RapidFuzz %v %v", v.Metric, v.A, v.B, r, v.Distance, v.Similarity)
		}
	}
}

// TestPhoneticAgainstCommonsCodec compares every algorithm with Apache Commons Codec 1.23.0, the reference, on random
// names that tests/sources/commons-codec/random.py wrote.
func TestPhoneticAgainstCommonsCodec(t *testing.T) {
	var f struct {
		Vectors []struct {
			Algorithm gen.PhoneticAlgorithm
			Value     string
			Codes     []string
		}
	}
	readSource(t, &f, "commons-codec", "random-names.json")
	if len(f.Vectors) == 0 {
		t.Fatal("no vectors")
	}
	for _, v := range f.Vectors {
		if got := ops.Phonetic(v.Algorithm, v.Value).Codes; !slices.Equal(got, v.Codes) {
			t.Errorf("%s %q: own %q, Commons Codec %q", v.Algorithm, v.Value, got, v.Codes)
		}
	}
}
