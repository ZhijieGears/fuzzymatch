package data

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/fuzzymatch/gen"
	"github.com/ZhijieGears/fuzzymatch/ops"
)

func Recipes() map[string]build.Recipe {
	return map[string]build.Recipe{LegalformsTable: legalformsRecipe(), LibpostalTable: libpostalRecipe()}
}

// A forms package (legalforms, libpostal) is searched in place (launchpad docs/platform/gears.md section 3.3): one
// exact index over the column key, whose values are
//
//	s|<scope>                      the scope exists
//	m|<scope>|<kind>               the most words (or letters) of a phrase of kind, the most bytes of a joined suffix
//	p|<scope>|<kind>|<phrase>      the forms of a phrase (collapsed), in forms
//	j|<scope>|<suffix>             the forms of a joined suffix, fixed "1" when it never stands apart
//
// where a scope is a country (legalforms) or a language (libpostal), and the scope * merges them all as a
// comparison over several scopes would. Forms are joined by |, which no word holds.
const (
	allScopes = "*"
	sep       = "|"
)

type group struct {
	kind  ops.EntityFormKind
	head  string
	keys  []string
	plain []string
}

type phrases struct {
	forms map[string][]string
	most  int
}

type joined struct {
	suffix string
	forms  []string
	fixed  bool
}

// scopeForms are the forms of one scope as the build adds them, the rows in the order of kind, key and form.
type scopeForms struct {
	kinds  map[ops.EntityFormKind]*phrases
	joined []joined
}

func newScopeForms(groups []group) *scopeForms {
	type entry struct{ kind, key, form string }
	seen := map[entry]bool{}
	var entries []entry
	add := func(e entry) {
		if !seen[e] {
			seen[e] = true
			entries = append(entries, e)
		}
	}
	for _, g := range groups {
		for _, k := range g.keys {
			add(entry{string(g.kind), k, g.head})
		}
		for _, k := range g.plain {
			add(entry{string(g.kind), k, ops.EntityText(k)})
		}
	}
	slices.SortFunc(entries, func(a, b entry) int {
		return cmp.Or(strings.Compare(a.kind, b.kind), strings.Compare(a.key, b.key), strings.Compare(a.form, b.form))
	})
	f := &scopeForms{kinds: map[ops.EntityFormKind]*phrases{}}
	for _, e := range entries {
		f.add(ops.EntityFormKind(e.kind), e.key, e.form)
	}
	return f
}

func (f *scopeForms) add(kind ops.EntityFormKind, key, form string) {
	if kind == ops.FormJoined || kind == ops.FormJoinedFixed {
		fixed := kind == ops.FormJoinedFixed
		i := slices.IndexFunc(f.joined, func(j joined) bool { return j.suffix == key && j.fixed == fixed })
		if i < 0 {
			f.joined = append(f.joined, joined{suffix: key, fixed: fixed})
			i = len(f.joined) - 1
		}
		f.joined[i].forms = sortedAdd(f.joined[i].forms, form)
		return
	}
	p := f.kinds[kind]
	if p == nil {
		p = &phrases{forms: map[string][]string{}}
		f.kinds[kind] = p
	}
	p.most = max(p.most, len(ops.EntityWords(key)), utf8.RuneCountInString(strings.ReplaceAll(key, " ", "")))
	c := ops.Collapse(key)
	forms := sortedAdd(p.forms[c], form)
	if kind == ops.FormAddress && len(forms) > 1 {
		forms = sortedAdd(forms, ops.EntityText(key))
	}
	p.forms[c] = forms
}

// first is the joined suffix a word ending in suffix takes in this scope: of the entries for it, the one added
// first (separable before inseparable, the order of kinds).
func (f *scopeForms) first() map[string]joined {
	out := map[string]joined{}
	for _, j := range f.joined {
		if _, ok := out[j.suffix]; !ok {
			out[j.suffix] = j
		}
	}
	return out
}

func sortedAdd(list []string, s string) []string {
	if i, ok := slices.BinarySearch(list, s); !ok {
		list = slices.Insert(list, i, s)
	}
	return list
}

func union(a, b []string) []string {
	out := slices.Clone(a)
	for _, s := range b {
		out = sortedAdd(out, s)
	}
	return out
}

// merged is what a comparison over all scopes finds (ops.FormSet): a phrase's forms from every scope that has it,
// with an address phrase found in several scopes and several forms keeping itself as written; a joined suffix
// the way the first scope having it takes it, with the forms of the scopes taking it the same way.
func merged(scopes []string, forms map[string]*scopeForms) *scopeForms {
	m := &scopeForms{kinds: map[ops.EntityFormKind]*phrases{}}
	found := map[string]int{}
	firsts := map[string]joined{}
	for _, s := range scopes {
		f := forms[s]
		for kind, p := range f.kinds {
			mp := m.kinds[kind]
			if mp == nil {
				mp = &phrases{forms: map[string][]string{}}
				m.kinds[kind] = mp
			}
			mp.most = max(mp.most, p.most)
			for key, fs := range p.forms {
				mp.forms[key] = union(mp.forms[key], fs)
				if kind == ops.FormAddress {
					found[key]++
				}
			}
		}
		for suffix, j := range f.first() {
			b, ok := firsts[suffix]
			switch {
			case !ok:
				firsts[suffix] = j
			case b.fixed == j.fixed:
				b.forms = union(b.forms, j.forms)
				firsts[suffix] = b
			}
		}
	}
	if p := m.kinds[ops.FormAddress]; p != nil {
		for key, fs := range p.forms {
			if found[key] > 1 && len(fs) > 1 {
				p.forms[key] = sortedAdd(fs, ops.EntityText(key))
			}
		}
	}
	for _, suffix := range slices.Sorted(maps.Keys(firsts)) {
		m.joined = append(m.joined, firsts[suffix])
	}
	return m
}

func formRows(scopes []string, groups map[string][]group, extra map[string]string) (datapack.Meta, []datapack.Row, error) {
	forms := map[string]*scopeForms{}
	for _, s := range scopes {
		if len(groups[s]) == 0 {
			return datapack.Meta{}, nil, fmt.Errorf("scope %s: no forms", s)
		}
		forms[s] = newScopeForms(groups[s])
	}
	forms[allScopes] = merged(scopes, forms)
	row := func(values map[string]string) datapack.Row {
		return datapack.Row{From: datapack.OpenFrom, To: datapack.OpenTo, Values: values}
	}
	var rows []datapack.Row
	for _, k := range slices.Sorted(maps.Keys(extra)) {
		rows = append(rows, row(map[string]string{"key": k, "forms": extra[k]}))
	}
	for _, s := range append([]string{allScopes}, scopes...) {
		f := forms[s]
		rows = append(rows, row(map[string]string{"key": "s" + sep + s}))
		for _, kind := range slices.Sorted(maps.Keys(f.kinds)) {
			p := f.kinds[kind]
			rows = append(rows, row(map[string]string{"key": strings.Join([]string{"m", s, string(kind)}, sep), "forms": strconv.Itoa(p.most)}))
			for _, key := range slices.Sorted(maps.Keys(p.forms)) {
				rows = append(rows, row(map[string]string{
					"key": strings.Join([]string{"p", s, string(kind), key}, sep), "forms": strings.Join(p.forms[key], sep),
				}))
			}
		}
		most := 0
		first := f.first()
		for _, suffix := range slices.Sorted(maps.Keys(first)) {
			j := first[suffix]
			most = max(most, len(suffix))
			v := map[string]string{"key": strings.Join([]string{"j", s, suffix}, sep), "forms": strings.Join(j.forms, sep)}
			if j.fixed {
				v["fixed"] = "1"
			}
			rows = append(rows, row(v))
		}
		if most > 0 {
			rows = append(rows, row(map[string]string{"key": strings.Join([]string{"m", s, "joined"}, sep), "forms": strconv.Itoa(most)}))
		}
	}
	return datapack.Meta{Columns: []string{"key", "forms", "fixed"}, Keys: map[string][]string{"key": {"key"}}}, rows, nil
}

// Forms reads the forms of a comparison from the installed packages.
type Forms struct{ set *datapack.Set }

func NewForms(s *datapack.Set) *Forms { return &Forms{set: s} }

// Scopes gives the scopes a comparison of kind uses and the requested ones the package has no forms for.
func (f *Forms) Scopes(kind gen.EntityKind, country string, languages []string) (ops.FormSet, []string, error) {
	table, wanted := LibpostalTable, languages
	if kind == gen.EntityKindCompany {
		table, wanted = LegalformsTable, nil
		if country != "" {
			wanted = []string{country}
		}
	}
	p, err := f.set.Get(table)
	if err != nil {
		return nil, nil, err
	}
	if len(wanted) == 0 {
		wanted = []string{allScopes}
	}
	set := make(ops.FormSet, 0, len(wanted))
	var none []string
	for _, w := range wanted {
		if slices.ContainsFunc(set, func(s ops.FormScope) bool { return s.(*scope).name == w }) {
			continue
		}
		s, ok, err := newScope(p, w)
		switch {
		case err != nil:
			return nil, nil, err
		case ok:
			set = append(set, s)
		case !slices.Contains(none, w):
			none = append(none, w)
		}
	}
	return set, none, nil
}

type scope struct {
	p                                     *datapack.Pack
	name                                  string
	company, title, suffix, address, join int
}

func newScope(p *datapack.Pack, name string) (*scope, bool, error) {
	s := &scope{p: p, name: name}
	if _, _, ok := s.value("s" + sep + name); !ok {
		return nil, false, nil
	}
	for _, c := range []struct {
		kind string
		n    *int
	}{
		{string(ops.FormCompany), &s.company}, {string(ops.FormTitle), &s.title}, {string(ops.FormSuffix), &s.suffix},
		{string(ops.FormAddress), &s.address}, {"joined", &s.join},
	} {
		v, _, ok := s.value(strings.Join([]string{"m", name, c.kind}, sep))
		if !ok {
			continue
		}
		n, err := strconv.Atoi(v)
		if err != nil {
			return nil, false, fmt.Errorf("%s: scope %s: count of %s: %w", p.Meta.Name, name, c.kind, err)
		}
		*c.n = n
	}
	return s, true, nil
}

func (s *scope) value(key string) (string, string, bool) {
	var buf [1]int
	rows := s.p.Find("key", key, buf[:0])
	if len(rows) == 0 {
		return "", "", false
	}
	return s.p.Value(rows[0], "forms"), s.p.Value(rows[0], "fixed"), true
}

func (s *scope) Most(kind ops.EntityFormKind) int {
	switch kind {
	case ops.FormCompany:
		return s.company
	case ops.FormTitle:
		return s.title
	case ops.FormSuffix:
		return s.suffix
	case ops.FormAddress:
		return s.address
	}
	return 0
}

func (s *scope) Forms(kind ops.EntityFormKind, phrase string) []string {
	v, _, ok := s.value(strings.Join([]string{"p", s.name, string(kind), phrase}, sep))
	if !ok {
		return nil
	}
	return strings.Split(v, sep)
}

func (s *scope) Joined(word string) (string, []string, bool, bool) {
	for i := max(1, len(word)-s.join); i < len(word); i++ {
		if v, fixed, ok := s.value(strings.Join([]string{"j", s.name, word[i:]}, sep)); ok {
			return word[i:], strings.Split(v, sep), fixed == "1", true
		}
	}
	return "", nil, false, false
}
