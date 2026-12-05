package compare

import (
	"strconv"
	"unicode/utf8"

	"github.com/adrg/strutil/metrics"
	"github.com/agnivade/levenshtein"
	"github.com/charlesvdv/fuzmatch"
	edlib "github.com/hbollon/go-edlib"
	"github.com/xrash/smetrics"
)

func round(x float64) float64 {
	r, _ := strconv.ParseFloat(strconv.FormatFloat(x, 'f', 6, 64), 64)
	return r
}

func runes(s string) int { return utf8.RuneCountInString(s) }

func byDistance(f func(metric, a, b string) (int, bool)) func(c map[string]any) string {
	return func(c map[string]any) string {
		m, a, b := param(c, "metric", ""), str(c["a"]), str(c["b"])
		d, ok := f(m, a, b)
		if !ok {
			return "unsupported"
		}
		most := max(runes(a), runes(b))
		if m == "indel" {
			most = runes(a) + runes(b)
		}
		s := 1.0
		if most > 0 {
			s = 1 - float64(d)/float64(most)
		}
		return encode(map[string]any{"distance": d, "similarity": round(s)})
	}
}

func bySimilarity(f func(metric, a, b string) (float64, bool)) func(c map[string]any) string {
	return func(c map[string]any) string {
		s, ok := f(param(c, "metric", ""), str(c["a"]), str(c["b"]))
		if !ok {
			return "unsupported"
		}
		return encode(map[string]any{"similarity": round(s)})
	}
}

func agnivadeDistance(m, a, b string) (int, bool) {
	return levenshtein.ComputeDistance(a, b), m == "levenshtein"
}

func edlibDistance(m, a, b string) (int, bool) {
	switch m {
	case "levenshtein":
		return edlib.LevenshteinDistance(a, b), true
	case "damerau_levenshtein":
		return edlib.DamerauLevenshteinDistance(a, b), true
	case "osa":
		return edlib.OSADamerauLevenshteinDistance(a, b), true
	case "hamming":
		d, err := edlib.HammingDistance(a, b)
		return d, err == nil
	case "lcs":
		return max(runes(a), runes(b)) - edlib.LCS(a, b), true
	case "indel":
		return edlib.LCSEditDistance(a, b), true
	}
	return 0, false
}

var (
	strutilLevenshtein = metrics.NewLevenshtein()
	strutilHamming     = metrics.NewHamming()
	strutilJaro        = metrics.NewJaro()
	strutilJaroWinkler = metrics.NewJaroWinkler()
)

func strutilDistance(m, a, b string) (int, bool) {
	switch m {
	case "levenshtein":
		return strutilLevenshtein.Distance(a, b), true
	case "hamming":
		return strutilHamming.Distance(a, b), true
	}
	return 0, false
}

func smetricsDistance(m, a, b string) (int, bool) {
	switch m {
	case "levenshtein":
		return smetrics.WagnerFischer(a, b, 1, 1, 1), true
	case "hamming":
		d, err := smetrics.Hamming(a, b)
		return d, err == nil
	}
	return 0, false
}

func edlibSimilarity(m, a, b string) (float64, bool) {
	switch m {
	case "jaro":
		return float64(edlib.JaroSimilarity(a, b)), true
	case "jaro_winkler":
		return float64(edlib.JaroWinklerSimilarity(a, b)), true
	}
	return 0, false
}

func strutilSimilarity(m, a, b string) (float64, bool) {
	switch m {
	case "jaro":
		return strutilJaro.Compare(a, b), true
	case "jaro_winkler":
		return strutilJaroWinkler.Compare(a, b), true
	}
	return 0, false
}

func smetricsSimilarity(m, a, b string) (float64, bool) {
	switch m {
	case "jaro":
		return smetrics.Jaro(a, b), true
	case "jaro_winkler":
		return smetrics.JaroWinkler(a, b, 0.7, 4), true
	}
	return 0, false
}

func fuzmatchSimilarity(m, a, b string) (float64, bool) {
	var r int
	switch m {
	case "ratio":
		r = fuzmatch.Ratio(a, b)
	case "partial_ratio":
		r = fuzmatch.PartialRatio(a, b)
	case "token_sort_ratio":
		r = fuzmatch.TokenSortRatio(a, b)
	case "token_set_ratio":
		r = fuzmatch.TokenSetRatio(a, b)
	default:
		return 0, false
	}
	return float64(r) / 100, true
}
