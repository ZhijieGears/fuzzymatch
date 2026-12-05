package ops

import (
	"slices"
)

// The scorers of RapidFuzz 3.14's fuzz module (fuzz_py.py), on its scale 0 to 100 and with its order of floating
// point operations, so that the rounded similarities agree.

func normSim(dist, lensum int) float64 {
	if lensum == 0 {
		return 1
	}
	return 1 - float64(dist)/float64(lensum)
}

func normDistance100(dist, lensum int) float64 {
	if lensum == 0 {
		return 100
	}
	return 100 - 100*float64(dist)/float64(lensum)
}

func ratio(a, b []rune) float64 { return normSim(indel(a, b), len(a)+len(b)) * 100 }

func partialRatio(a, b []rune) float64 {
	if len(a) == 0 && len(b) == 0 {
		return 100
	}
	short, long := a, b
	if len(a) > len(b) {
		short, long = b, a
	}
	s := partialRatioImpl(short, long)
	if s != 100 && len(a) == len(b) {
		s = max(s, partialRatioImpl(long, short))
	}
	return s
}

func partialRatioImpl(s1, s2 []rune) float64 {
	n1, n2 := len(s1), len(s2)
	if n1 == 0 {
		return 0
	}
	in := make(map[rune]bool, n1)
	for _, r := range s1 {
		in[r] = true
	}
	var pm pattern
	pm.init(s1)
	best := 0.0
	try := func(window []rune) bool {
		r := normSim(n1+len(window)-2*pm.lcsLen(n1, window), n1+len(window))
		if r > best {
			best = r
		}
		return best == 1
	}
	for i := 1; i < n1; i++ {
		if in[s2[i-1]] && try(s2[:i]) {
			return 100
		}
	}
	for i := 0; i < n2-n1; i++ {
		if in[s2[i+n1-1]] && try(s2[i:i+n1]) {
			return 100
		}
	}
	for i := max(n2-n1, 0); i < n2; i++ {
		if in[s2[i]] && try(s2[i:]) {
			return 100
		}
	}
	return best * 100
}

func (e *Encoder) split(s []rune) [][]rune {
	var out [][]rune
	start := -1
	for i, r := range s {
		if e.isSpace(r) {
			if start >= 0 {
				out = append(out, s[start:i])
				start = -1
			}
		} else if start < 0 {
			start = i
		}
	}
	if start >= 0 {
		out = append(out, s[start:])
	}
	return out
}

func (e *Encoder) sorted(tokens [][]rune) [][]rune {
	t := slices.Clone(tokens)
	slices.SortFunc(t, func(x, y []rune) int {
		switch {
		case e.less(x, y):
			return -1
		case e.less(y, x):
			return 1
		}
		return 0
	})
	return t
}

func join(tokens [][]rune) []rune {
	var out []rune
	for i, t := range tokens {
		if i > 0 {
			out = append(out, ' ')
		}
		out = append(out, t...)
	}
	return out
}

func (e *Encoder) sortedJoin(s []rune) []rune { return join(e.sorted(e.split(s))) }

func (e *Encoder) tokenSortRatio(a, b []rune) float64 {
	return ratio(e.sortedJoin(a), e.sortedJoin(b))
}

func (e *Encoder) partialTokenSortRatio(a, b []rune) float64 {
	return partialRatio(e.sortedJoin(a), e.sortedJoin(b))
}

type tokenSets struct {
	intersect, ab, ba [][]rune
	all               int
}

func (e *Encoder) tokenSets(a, b []rune) (ta, tb [][]rune, s tokenSets) {
	ta, tb = e.dedup(e.split(a)), e.dedup(e.split(b))
	has := func(set [][]rune, t []rune) bool {
		return slices.ContainsFunc(set, func(x []rune) bool { return slices.Equal(x, t) })
	}
	for _, t := range ta {
		if has(tb, t) {
			s.intersect = append(s.intersect, t)
		} else {
			s.ab = append(s.ab, t)
		}
	}
	for _, t := range tb {
		if !has(ta, t) {
			s.ba = append(s.ba, t)
		}
	}
	return ta, tb, s
}

func (e *Encoder) dedup(tokens [][]rune) [][]rune {
	t := e.sorted(tokens)
	return slices.CompactFunc(t, func(x, y []rune) bool { return slices.Equal(x, y) })
}

func (e *Encoder) tokenSetRatio(a, b []rune) float64 {
	ta, tb, s := e.tokenSets(a, b)
	if len(ta) == 0 || len(tb) == 0 {
		return 0
	}
	if len(s.intersect) > 0 && (len(s.ab) == 0 || len(s.ba) == 0) {
		return 100
	}
	ab, ba := join(s.ab), join(s.ba)
	sect := len(join(s.intersect))
	sep := 0
	if sect != 0 {
		sep = 1
	}
	sectAB, sectBA := sect+sep+len(ab), sect+sep+len(ba)
	result := normDistance100(indel(ab, ba), sectAB+sectBA)
	if sect == 0 {
		return result
	}
	return max(result, normDistance100(sep+len(ab), sect+sectAB), normDistance100(sep+len(ba), sect+sectBA))
}

func (e *Encoder) tokenRatio(a, b []rune) float64 {
	return max(e.tokenSetRatio(a, b), e.tokenSortRatio(a, b))
}

func (e *Encoder) partialTokenSetRatio(a, b []rune) float64 {
	ta, tb, s := e.tokenSets(a, b)
	if len(ta) == 0 || len(tb) == 0 {
		return 0
	}
	if len(s.intersect) > 0 {
		return 100
	}
	return partialRatio(join(s.ab), join(s.ba))
}

func (e *Encoder) partialTokenRatio(a, b []rune) float64 {
	splitA, splitB := e.split(a), e.split(b)
	_, _, s := e.tokenSets(a, b)
	if len(s.intersect) > 0 {
		return 100
	}
	result := partialRatio(join(e.sorted(splitA)), join(e.sorted(splitB)))
	if len(splitA) == len(s.ab) && len(splitB) == len(s.ba) {
		return result
	}
	return max(result, partialRatio(join(s.ab), join(s.ba)))
}

func (e *Encoder) wratio(a, b []rune) float64 {
	const unbase = 0.95
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	l1, l2 := float64(len(a)), float64(len(b))
	lenRatio := l2 / l1
	if l1 > l2 {
		lenRatio = l1 / l2
	}
	end := ratio(a, b)
	if lenRatio < 1.5 {
		return max(end, e.tokenRatio(a, b)*unbase)
	}
	partial := 0.9
	if lenRatio > 8 {
		partial = 0.6
	}
	end = max(end, partialRatio(a, b)*partial)
	return max(end, e.partialTokenRatio(a, b)*unbase*partial)
}
