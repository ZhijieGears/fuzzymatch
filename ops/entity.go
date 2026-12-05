package ops

import (
	"cmp"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/cases"

	"github.com/ZhijieGears/fuzzymatch/gen"
)

var folders = sync.Pool{New: func() any { c := cases.Fold(); return &c }}

func EntityWords(s string) []string {
	s = fold(s)
	var words []string
	start := -1
	flush := func(i int) {
		if start >= 0 {
			words = append(words, s[start:i])
			start = -1
		}
	}
	for i, r := range s {
		switch {
		case unspaced(r):
			flush(i)
			words = append(words, string(r))
		case alnum(r) || unicode.IsMark(r):
			if start < 0 {
				start = i
			}
		case r == '&':
			flush(i)
			words = append(words, "&")
		default:
			flush(i)
		}
	}
	flush(len(s))
	return words
}

func EntityKey(s string) string { return strings.Join(EntityWords(s), " ") }

func collapse(key string) string {
	words := strings.Split(key, " ")
	out := words[:0:0]
	run := false
	for _, w := range words {
		single := utf8.RuneCountInString(w) == 1 && !unspacedWord(w) && w != "&"
		if single && run {
			out[len(out)-1] += w
		} else {
			out = append(out, w)
		}
		run = single
	}
	return strings.Join(out, " ")
}

func EntityText(s string) string { return joinWords(EntityWords(s)) }

func joinWords(words []string) string {
	var b strings.Builder
	for i, w := range words {
		if i > 0 && (!unspacedWord(words[i-1]) || !unspacedWord(w)) {
			b.WriteByte(' ')
		}
		b.WriteString(w)
	}
	return b.String()
}

func unspacedWord(w string) bool {
	for _, r := range w {
		return unspaced(r)
	}
	return false
}

type EntityFormKind string

const (
	FormCompany EntityFormKind = "company"
	FormTitle   EntityFormKind = "title"
	FormSuffix  EntityFormKind = "suffix"
	FormAddress EntityFormKind = "address"
	// FormJoined and FormJoinedFixed are libpostal v1.1.4's concatenated_suffixes_separable and _inseparable.
	FormJoined      EntityFormKind = "joined"
	FormJoinedFixed EntityFormKind = "joined_fixed"
)

type phrases struct {
	forms map[string][]string
	most  int
}

type joined struct {
	suffix string
	forms  []string
	fixed  bool
}

type EntityForms struct {
	kinds  map[EntityFormKind]*phrases
	joined []joined
}

func NewEntityForms() *EntityForms { return &EntityForms{kinds: map[EntityFormKind]*phrases{}} }

func (f *EntityForms) Add(kind EntityFormKind, key, form string) {
	if kind == FormJoined || kind == FormJoinedFixed {
		f.addJoined(key, kind == FormJoinedFixed, form)
		return
	}
	p := f.phrases(kind)
	p.most = max(p.most, len(EntityWords(key)), utf8.RuneCountInString(strings.ReplaceAll(key, " ", "")))
	forms := sortedAdd(p.forms[collapse(key)], form)
	if kind == FormAddress && len(forms) > 1 {
		forms = sortedAdd(forms, EntityText(key))
	}
	p.forms[collapse(key)] = forms
}

func (f *EntityForms) addJoined(suffix string, fixed bool, form string) {
	i := slices.IndexFunc(f.joined, func(j joined) bool { return j.suffix == suffix && j.fixed == fixed })
	if i < 0 {
		f.joined = append(f.joined, joined{suffix: suffix, fixed: fixed})
		slices.SortStableFunc(f.joined, func(a, b joined) int { return cmp.Compare(len(b.suffix), len(a.suffix)) })
		i = slices.IndexFunc(f.joined, func(j joined) bool { return j.suffix == suffix && j.fixed == fixed })
	}
	f.joined[i].forms = sortedAdd(f.joined[i].forms, form)
}

func (f *EntityForms) phrases(kind EntityFormKind) *phrases {
	p := f.kinds[kind]
	if p == nil {
		p = &phrases{forms: map[string][]string{}}
		f.kinds[kind] = p
	}
	return p
}

func sortedAdd(list []string, s string) []string {
	if i, ok := slices.BinarySearch(list, s); !ok {
		list = slices.Insert(list, i, s)
	}
	return list
}

func (f *EntityForms) Len() int {
	n := len(f.joined)
	for _, p := range f.kinds {
		n += len(p.forms)
	}
	return n
}

type FormSet []*EntityForms

func (s FormSet) longest(kind EntityFormKind, words []string, from, to int, atEnd bool) (int, []string) {
	most := 0
	for _, u := range s {
		if p := u.kinds[kind]; p != nil {
			most = max(most, p.most)
		}
	}
	for n := min(most, to-from); n > 0; n-- {
		i := from
		if atEnd {
			i = to - n
		}
		key := collapse(strings.Join(words[i:i+n], " "))
		var forms []string
		found := 0
		for _, u := range s {
			p := u.kinds[kind]
			if p == nil || p.most < n {
				continue
			}
			f, ok := p.forms[key]
			if !ok {
				continue
			}
			found++
			if found == 1 {
				forms = f
				continue
			}
			if found == 2 {
				forms = slices.Clone(forms)
			}
			for _, form := range f {
				forms = sortedAdd(forms, form)
			}
		}
		if found > 1 && kind == FormAddress && len(forms) > 1 {
			forms = sortedAdd(forms, EntityText(key))
		}
		if found > 0 {
			return n, forms
		}
	}
	return 0, nil
}

type taken struct {
	key   string
	forms []string
}

func (s FormSet) strip(kind EntityFormKind, words []string, atStart, atEnd bool) (rest []string, start, end []taken) {
	for atEnd {
		n, forms := s.longest(kind, words, 0, len(words), true)
		if n == 0 || n == len(words) {
			break
		}
		end = append([]taken{{strings.Join(words[len(words)-n:], " "), forms}}, end...)
		words = words[:len(words)-n]
	}
	for atStart {
		n, forms := s.longest(kind, words, 0, len(words), false)
		if n == 0 || n == len(words) {
			break
		}
		start = append(start, taken{strings.Join(words[:n], " "), forms})
		words = words[n:]
	}
	return words, start, end
}

func (s FormSet) whole(kind EntityFormKind, words []string) ([]taken, bool) {
	var forms []taken
	for len(words) > 0 {
		n, f := s.longest(kind, words, 0, len(words), true)
		if n == 0 {
			return nil, false
		}
		forms = append([]taken{{strings.Join(words[len(words)-n:], " "), f}}, forms...)
		words = words[:len(words)-n]
	}
	return forms, true
}

func (f FormSet) company(s string) ([]string, []taken) {
	words, start, end := f.strip(FormCompany, EntityWords(s), true, true)
	return words, append(start, end...)
}

func (f FormSet) person(s string) ([]string, []taken) {
	var parts [][]string
	for _, p := range strings.Split(s, ",") {
		if w := EntityWords(p); len(w) > 0 {
			parts = append(parts, w)
		}
	}
	var trailing []taken
	for len(parts) > 1 {
		forms, ok := f.whole(FormSuffix, parts[len(parts)-1])
		if !ok {
			break
		}
		parts = parts[:len(parts)-1]
		trailing = append(forms, trailing...)
	}
	if len(parts) == 2 {
		parts[0], parts[1] = parts[1], parts[0]
	}
	words := slices.Concat(parts...)
	words, titles, _ := f.strip(FormTitle, words, true, false)
	words, _, end := f.strip(FormSuffix, words, false, true)
	return words, slices.Concat(titles, end, trailing)
}

func (f FormSet) address(s string) []taken {
	words := EntityWords(s)
	var out []taken
	for i := 0; i < len(words); {
		if n, forms := f.longest(FormAddress, words, i, len(words), false); n > 0 {
			out = append(out, taken{joinWords(words[i : i+n]), forms})
			i += n
			continue
		}
		out = append(out, f.split(words[i])...)
		i++
	}
	return out
}

func (f FormSet) split(w string) []taken {
	if unspacedWord(w) {
		return []taken{{w, []string{w}}}
	}
	var best *joined
	var forms []string
	for _, u := range f {
		for i := range u.joined {
			j := &u.joined[i]
			if best != nil && len(j.suffix) < len(best.suffix) {
				break
			}
			stem, ok := strings.CutSuffix(w, j.suffix)
			if !ok || stem == "" {
				continue
			}
			switch {
			case best == nil || len(j.suffix) > len(best.suffix):
				best, forms = j, j.forms
			case j.suffix == best.suffix && j.fixed == best.fixed:
				forms = slices.Clone(forms)
				for _, form := range j.forms {
					forms = sortedAdd(forms, form)
				}
			}
			break
		}
	}
	if best == nil {
		return []taken{{w, []string{w}}}
	}
	stem := strings.TrimSuffix(w, best.suffix)
	if best.fixed {
		out := make([]string, len(forms))
		for i, form := range forms {
			out[i] = stem + form
		}
		return []taken{{w, out}}
	}
	return []taken{{stem, []string{stem}}, {best.suffix, forms}}
}

func resolve(words, other []taken) []string {
	sure, may := map[string]bool{}, map[string]bool{}
	for _, w := range other {
		for _, form := range w.forms {
			may[form] = true
		}
		if len(w.forms) == 1 {
			sure[w.forms[0]] = true
		}
	}
	out := make([]string, len(words))
	for i, w := range words {
		out[i] = w.forms[0]
		if _, ok := slices.BinarySearch(w.forms, w.key); ok {
			out[i] = w.key
		}
		if j := slices.IndexFunc(w.forms, func(f string) bool { return sure[f] }); j >= 0 {
			out[i] = w.forms[j]
		} else if j := slices.IndexFunc(w.forms, func(f string) bool { return may[f] }); j >= 0 {
			out[i] = w.forms[j]
		}
	}
	return out
}

func keys(t []taken) []string {
	out := make([]string, len(t))
	for i, x := range t {
		out[i] = joinWords(strings.Fields(x.key))
	}
	return out
}

func formsMatch(a, b []taken) bool {
	for _, x := range a {
		for _, y := range b {
			if collapse(x.key) == collapse(y.key) {
				return true
			}
			for _, form := range x.forms {
				if _, ok := slices.BinarySearch(y.forms, form); ok {
					return true
				}
			}
		}
	}
	return false
}

func numbers(words []string) []string {
	var out []string
	for _, w := range words {
		if strings.ContainsFunc(w, unicode.IsDigit) {
			out = append(out, w)
		}
	}
	slices.Sort(out)
	return out
}

func (f FormSet) Compare(kind gen.EntityKind, a, b string) gen.EntityResult {
	e := NewEncoder(gen.UnitCodePoint, gen.PreprocessNone)
	form := func(words, forms []string) gen.EntityForm {
		if forms == nil {
			forms = []string{}
		}
		return gen.EntityForm{Core: joinWords(words), Forms: forms}
	}
	switch kind {
	case gen.EntityKindCompany:
		wa, fa := f.company(a)
		wb, fb := f.company(b)
		ra, rb := form(wa, keys(fa)), form(wb, keys(fb))
		r := gen.EntityResult{Similarity: e.Similarity(gen.MetricTokenSortRatio, []rune(ra.Core), []rune(rb.Core)), A: ra, B: rb}
		if len(fa) > 0 && len(fb) > 0 {
			r.FormsMatch = gen.NewOptBool(formsMatch(fa, fb))
		}
		return r
	case gen.EntityKindPerson:
		wa, fa := f.person(a)
		wb, fb := f.person(b)
		return gen.EntityResult{Similarity: round(nameSimilarity(wa, wb)), A: form(wa, keys(fa)), B: form(wb, keys(fb))}
	case gen.EntityKindAddress:
		fa, fb := f.address(a), f.address(b)
		wa, wb := resolve(fa, fb), resolve(fb, fa)
		ra, rb := form(wa, nil), form(wb, nil)
		return gen.EntityResult{
			Similarity: e.Similarity(gen.MetricTokenSortRatio, []rune(ra.Core), []rune(rb.Core)), A: ra, B: rb,
			NumbersMatch: gen.NewOptBool(slices.Equal(numbers(wa), numbers(wb))),
		}
	}
	panic("unknown entity kind " + string(kind))
}

func wordScore(a, b string) float64 {
	ra, rb := []rune(a), []rune(b)
	if !unspacedWord(a) && !unspacedWord(b) && (len(ra) == 1 && rb[0] == ra[0] || len(rb) == 1 && ra[0] == rb[0]) {
		return 1
	}
	return jaroWinkler(ra, rb)
}

func unpaired(words []string, used []bool, out []string) []string {
	for i, w := range words {
		if !used[i] {
			out = append(out, w)
		}
	}
	return out
}

func nameSimilarity(a, b []string) float64 {
	if len(a) == 0 || len(b) == 0 {
		if len(a) == len(b) {
			return 1
		}
		return 0
	}
	type pair struct {
		i, j  int
		score float64
	}
	pairs := make([]pair, 0, len(a)*len(b))
	for i, x := range a {
		for j, y := range b {
			pairs = append(pairs, pair{i, j, wordScore(x, y)})
		}
	}
	slices.SortStableFunc(pairs, func(p, q pair) int { return cmp.Compare(q.score, p.score) })
	usedA, usedB := make([]bool, len(a)), make([]bool, len(b))
	sum, n := 0.0, 0
	for _, p := range pairs {
		if !usedA[p.i] && !usedB[p.j] {
			usedA[p.i], usedB[p.j] = true, true
			sum += p.score
			n++
		}
	}
	for _, w := range unpaired(a, usedA, unpaired(b, usedB, nil)) {
		if unspacedWord(w) || utf8.RuneCountInString(w) > 1 {
			n++
		}
	}
	return sum / float64(n)
}

func fold(s string) string {
	c, ok := folders.Get().(*cases.Caser)
	if !ok {
		f := cases.Fold()
		c = &f
	}
	out := c.String(s)
	c.Reset()
	folders.Put(c)
	return out
}
