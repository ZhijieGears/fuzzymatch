// Package agnivade adapts github.com/agnivade/levenshtein v1.2.2: the Levenshtein distance of code points.
package agnivade

import (
	"github.com/agnivade/levenshtein"

	"github.com/ZhijieGears/fuzzymatch/bench/adapt/value"
)

func Run(in any) any {
	p, _ := in.(value.Pair)
	if p.Metric != "levenshtein" {
		return nil
	}
	return value.FromDistance(p.Metric, p.A, p.B, levenshtein.ComputeDistance(p.A, p.B))
}
