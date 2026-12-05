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

// text is one side of a comparison with what the scorers derive from it built on first use: its pattern bit
// vectors and its tokens. One-to-many matching keeps the query's text for every choice, as RapidFuzz 3.14's
// cached scorers (CachedRatio, CachedWRatio) keep s1.
type text struct {
	e          *Encoder
	s          []rune
	pm         *pattern
	pmBuilt    bool
	tok        bool
	words      int
	sortedJoin *text
	set        [][]rune
	scratch    *scratch
	mem        *arena
}

type arena struct {
	tokens [][]rune
	runes  []rune
	texts  []text
}

func block(prev, n int) int { return max(n, min(max(2*prev, 64), 4096)) }

func (a *arena) tokenSlice(n int) [][]rune {
	if a == nil {
		return make([][]rune, 0, n)
	}
	if cap(a.tokens)-len(a.tokens) < n {
		a.tokens = make([][]rune, 0, block(cap(a.tokens), n))
	}
	i := len(a.tokens)
	a.tokens = a.tokens[:i+n]
	return a.tokens[i : i : i+n]
}

func (a *arena) runeSlice(n int) []rune {
	if a == nil {
		return make([]rune, 0, n)
	}
	if cap(a.runes)-len(a.runes) < n {
		a.runes = make([]rune, 0, block(cap(a.runes), n))
	}
	i := len(a.runes)
	a.runes = a.runes[:i+n]
	return a.runes[i : i : i+n]
}

func (a *arena) text(e *Encoder, s []rune) *text {
	if a == nil {
		return newText(e, s)
	}
	if len(a.texts) == cap(a.texts) {
		a.texts = make([]text, 0, block(cap(a.texts), 1)/16)
	}
	a.texts = append(a.texts, text{e: e, s: s})
	return &a.texts[len(a.texts)-1]
}

type scratch struct {
	sets   tokenSets
	ab, ba text
}

func newText(e *Encoder, s []rune) *text { return &text{e: e, s: s} }

func (t *text) pattern() *pattern {
	if !t.pmBuilt {
		if t.pm == nil {
			t.pm = new(pattern)
		}
		t.pm.init(t.s)
		t.pmBuilt = true
	}
	return t.pm
}

func (t *text) joinInto(tokens [][]rune) {
	if t.pmBuilt {
		t.pm.clear(t.s)
		t.pmBuilt = false
	}
	t.s = appendJoin(t.s[:0], tokens)
}

func (t *text) pairScratch() *scratch {
	if t.scratch == nil {
		t.scratch = &scratch{ab: text{e: t.e}, ba: text{e: t.e}}
	}
	return t.scratch
}

func (t *text) lcs(u []rune) int {
	if len(t.s) == 0 || len(u) == 0 {
		return 0
	}
	return t.pattern().lcsLen(len(t.s), u)
}

func (t *text) tokens() {
	if t.tok {
		return
	}
	t.tok = true
	sorted := t.e.split(t.s, t.mem)
	t.words = len(sorted)
	t.e.sortTokens(sorted)
	t.sortedJoin = t.mem.text(t.e, appendJoin(t.mem.runeSlice(joinLen(sorted)), sorted))
	t.set = sorted
	equal := func(x, y []rune) bool { return slices.Equal(x, y) }
	for i := 1; i < len(sorted); i++ {
		if equal(sorted[i-1], sorted[i]) {
			t.set = slices.CompactFunc(append(t.mem.tokenSlice(len(sorted)), sorted...), equal)
			break
		}
	}
}

func ratio(a, b []rune) float64 { return normSim(indel(a, b), len(a)+len(b)) * 100 }

func (t *text) ratio(u []rune) float64 {
	return normSim(len(t.s)+len(u)-2*t.lcs(u), len(t.s)+len(u)) * 100
}

func partialRatio(a, b []rune) float64 { return newText(nil, a).partialRatio(newText(nil, b)) }

func (t *text) partialRatio(u *text) float64 {
	if len(t.s) == 0 && len(u.s) == 0 {
		return 100
	}
	short, long := t, u
	if len(t.s) > len(u.s) {
		short, long = u, t
	}
	s := short.partialRatioIn(long.s)
	if s != 100 && len(t.s) == len(u.s) {
		s = max(s, long.partialRatioIn(short.s))
	}
	return s
}

// partialRatioIn is partial_ratio_impl of RapidFuzz 3.14 (fuzz_py.py) with t as the shorter string s1.
func (t *text) partialRatioIn(s2 []rune) float64 {
	n1, n2 := len(t.s), len(s2)
	if n1 == 0 {
		return 0
	}
	pm := t.pattern()
	best := 0.0
	try := func(window []rune) bool {
		if len(window) < n1 && normSim(n1-len(window), n1+len(window)) <= best {
			return false
		}
		r := normSim(n1+len(window)-2*pm.lcsLen(n1, window), n1+len(window))
		if r > best {
			best = r
		}
		return best == 1
	}
	for i := 1; i < n1; i++ {
		if pm.has(s2[i-1]) && try(s2[:i]) {
			return 100
		}
	}
	for i := 0; i < n2-n1; i++ {
		if pm.has(s2[i+n1-1]) && try(s2[i:i+n1]) {
			return 100
		}
	}
	for i := max(n2-n1, 0); i < n2; i++ {
		if pm.has(s2[i]) && try(s2[i:]) {
			return 100
		}
	}
	return best * 100
}

func (e *Encoder) split(s []rune, mem *arena) [][]rune {
	n, in := 0, false
	for _, r := range s {
		sp := e.isSpace(r)
		if !sp && !in {
			n++
		}
		in = !sp
	}
	out := mem.tokenSlice(n)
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

func (e *Encoder) sortTokens(t [][]rune) {
	slices.SortFunc(t, func(x, y []rune) int {
		switch {
		case e.less(x, y):
			return -1
		case e.less(y, x):
			return 1
		}
		return 0
	})
}

func join(tokens [][]rune) []rune { return appendJoin(make([]rune, 0, joinLen(tokens)), tokens) }

func appendJoin(out []rune, tokens [][]rune) []rune {
	for i, t := range tokens {
		if i > 0 {
			out = append(out, ' ')
		}
		out = append(out, t...)
	}
	return out
}

func joinLen(tokens [][]rune) int {
	n := max(len(tokens)-1, 0)
	for _, t := range tokens {
		n += len(t)
	}
	return n
}

func (t *text) tokenSortRatio(u *text) float64 {
	t.tokens()
	u.tokens()
	return t.sortedJoin.ratio(u.sortedJoin.s)
}

func (t *text) partialTokenSortRatio(u *text) float64 {
	t.tokens()
	u.tokens()
	return t.sortedJoin.partialRatio(u.sortedJoin)
}

type tokenSets struct {
	intersect, ab, ba [][]rune
}

func (t *text) tokenSets(u *text) tokenSets {
	t.tokens()
	u.tokens()
	sc := t.pairScratch()
	s := tokenSets{intersect: sc.sets.intersect[:0], ab: sc.sets.ab[:0], ba: sc.sets.ba[:0]}
	defer func() { sc.sets = s }()
	a, b := t.set, u.set
	for len(a) > 0 && len(b) > 0 {
		switch {
		case t.e.less(a[0], b[0]):
			s.ab, a = append(s.ab, a[0]), a[1:]
		case t.e.less(b[0], a[0]):
			s.ba, b = append(s.ba, b[0]), b[1:]
		default:
			s.intersect, a, b = append(s.intersect, a[0]), a[1:], b[1:]
		}
	}
	s.ab, s.ba = append(s.ab, a...), append(s.ba, b...)
	return s
}

func (t *text) tokenSetRatio(u *text) float64 {
	s := t.tokenSets(u)
	if len(t.set) == 0 || len(u.set) == 0 {
		return 0
	}
	if len(s.intersect) > 0 && (len(s.ab) == 0 || len(s.ba) == 0) {
		return 100
	}
	sc := t.pairScratch()
	sc.ab.joinInto(s.ab)
	sc.ba.joinInto(s.ba)
	ab, ba := sc.ab.s, sc.ba.s
	sect := joinLen(s.intersect)
	sep := 0
	if sect != 0 {
		sep = 1
	}
	sectAB, sectBA := sect+sep+len(ab), sect+sep+len(ba)
	result := normDistance100(len(ab)+len(ba)-2*sc.ab.lcs(ba), sectAB+sectBA)
	if sect == 0 {
		return result
	}
	return max(result, normDistance100(sep+len(ab), sect+sectAB), normDistance100(sep+len(ba), sect+sectBA))
}

func (t *text) tokenRatio(u *text) float64 {
	return max(t.tokenSetRatio(u), t.tokenSortRatio(u))
}

func (t *text) partialTokenSetRatio(u *text) float64 {
	s := t.tokenSets(u)
	if len(t.set) == 0 || len(u.set) == 0 {
		return 0
	}
	if len(s.intersect) > 0 {
		return 100
	}
	return t.differences(s)
}

func (t *text) partialTokenRatio(u *text) float64 {
	s := t.tokenSets(u)
	if len(s.intersect) > 0 {
		return 100
	}
	result := t.sortedJoin.partialRatio(u.sortedJoin)
	if t.words == len(s.ab) && u.words == len(s.ba) {
		return result
	}
	return max(result, t.differences(s))
}

func (t *text) wratio(u *text) float64 {
	const unbase = 0.95
	if len(t.s) == 0 || len(u.s) == 0 {
		return 0
	}
	l1, l2 := float64(len(t.s)), float64(len(u.s))
	lenRatio := l2 / l1
	if l1 > l2 {
		lenRatio = l1 / l2
	}
	end := t.ratio(u.s)
	if lenRatio < 1.5 {
		if end >= 100*unbase {
			return end
		}
		return max(end, t.tokenRatio(u)*unbase)
	}
	partial := 0.9
	if lenRatio > 8 {
		partial = 0.6
	}
	end = max(end, t.partialRatio(u)*partial)
	return max(end, t.partialTokenRatio(u)*unbase*partial)
}

func (t *text) differences(s tokenSets) float64 {
	sc := t.pairScratch()
	sc.ab.joinInto(s.ab)
	sc.ba.joinInto(s.ba)
	return sc.ab.partialRatio(&sc.ba)
}
