package ops

import (
	"slices"
	"testing"
)

type fakeScope struct {
	most   int
	forms  map[string][]string
	joined map[string]fakeJoined
}

type fakeJoined struct {
	suffix string
	forms  []string
	fixed  bool
}

func (f fakeScope) Most(EntityFormKind) int { return f.most }

func (f fakeScope) Forms(_ EntityFormKind, phrase string) []string { return f.forms[phrase] }

func (f fakeScope) Joined(word string) (string, []string, bool, bool) {
	j, ok := f.joined[word]
	return j.suffix, j.forms, j.fixed, ok
}

func TestFormSetAcrossScopes(t *testing.T) {
	street := append(make([]string, 0, 4), "street")
	a := fakeScope{2, map[string][]string{"st": street, "ab cd": {"abcd"}, "rd": {"road"}, "": {"none"}}, nil}
	b := fakeScope{1, map[string][]string{"st": {"saint"}, "rd": {"road"}}, nil}
	set := FormSet{a, b}
	for _, c := range []struct {
		name  string
		kind  EntityFormKind
		words []string
		n     int
		forms []string
	}{
		{"a phrase as long as a scope's most", FormAddress, []string{"x", "ab", "cd"}, 2, []string{"abcd"}},
		{"an address word two scopes read differently keeps itself", FormAddress, []string{"main", "st"}, 1, []string{"saint", "st", "street"}},
		{"forms of other kinds do not keep the word", FormCompany, []string{"main", "st"}, 1, []string{"saint", "street"}},
		{"the same form in two scopes is one", FormAddress, []string{"main", "rd"}, 1, []string{"road"}},
		{"no form", FormAddress, []string{"main", "ave"}, 0, nil},
	} {
		n, forms := set.longest(c.kind, c.words, 0, len(c.words), true)
		if n != c.n || !slices.Equal(forms, c.forms) {
			t.Errorf("%s: got %d %q, want %d %q", c.name, n, forms, c.n, c.forms)
		}
	}
	one := FormSet{fakeScope{1, map[string][]string{"st": {"saint", "street"}}, nil}}
	if _, forms := one.longest(FormAddress, []string{"st"}, 0, 1, true); !slices.Equal(forms, []string{"saint", "street"}) {
		t.Errorf("one scope's forms of an address word: %q", forms)
	}
	if !slices.Equal(street, []string{"street"}) {
		t.Errorf("merging changed a scope's forms: %q", street)
	}
}

func TestFormSetStripAndWhole(t *testing.T) {
	set := FormSet{fakeScope{1, map[string][]string{"dr": {"doctor"}, "jr": {"junior"}, "phd": {"phd"}}, nil}}
	rest, start, end := set.strip(FormTitle, []string{"dr", "dr", "ann", "lee", "jr", "phd"}, true, true)
	if !slices.Equal(rest, []string{"ann", "lee"}) || len(start) != 2 || len(end) != 2 || end[0].key != "jr" || end[1].key != "phd" {
		t.Errorf("strip: %q %v %v", rest, start, end)
	}
	if rest, start, end := set.strip(FormTitle, []string{"dr"}, true, true); !slices.Equal(rest, []string{"dr"}) || start != nil || end != nil {
		t.Errorf("a name that is all forms keeps them: %q %v %v", rest, start, end)
	}
	if forms, ok := set.whole(FormTitle, []string{"dr", "jr"}); !ok || len(forms) != 2 || forms[0].key != "dr" || forms[1].key != "jr" {
		t.Errorf("whole: %v %v", forms, ok)
	}
	if _, ok := set.whole(FormTitle, []string{"dr", "ann"}); ok {
		t.Error("whole of a phrase with a word that is no form")
	}
}

func TestJoinedSuffixAcrossScopes(t *testing.T) {
	strasse := append(make([]string, 0, 4), "straße")
	scope := func(suffix string, fixed bool, forms ...string) fakeScope {
		return fakeScope{0, nil, map[string]fakeJoined{"hauptstr": {suffix, forms, fixed}}}
	}
	for _, c := range []struct {
		name string
		set  FormSet
		want []taken
	}{
		{
			"the same suffix in two scopes",
			FormSet{fakeScope{0, nil, map[string]fakeJoined{"hauptstr": {"str", strasse, false}}}, scope("str", false, "strasse")},
			[]taken{{"haupt", []string{"haupt"}}, {"str", []string{"strasse", "straße"}}},
		},
		{
			"the longer suffix",
			FormSet{scope("r", false, "x"), scope("str", false, "straße")},
			[]taken{{"haupt", []string{"haupt"}}, {"str", []string{"straße"}}},
		},
		{
			"the longer suffix first",
			FormSet{scope("str", false, "straße"), scope("r", false, "x")},
			[]taken{{"haupt", []string{"haupt"}}, {"str", []string{"straße"}}},
		},
		{
			"the first scope's way of joining",
			FormSet{scope("str", false, "straße"), scope("str", true, "strasse")},
			[]taken{{"haupt", []string{"haupt"}}, {"str", []string{"straße"}}},
		},
		{
			"an inseparable suffix",
			FormSet{scope("str", true, "straße", "strasse")},
			[]taken{{"hauptstr", []string{"hauptstraße", "hauptstrasse"}}},
		},
		{"no suffix", FormSet{fakeScope{}}, []taken{{"hauptstr", []string{"hauptstr"}}}},
	} {
		got := c.set.split("hauptstr")
		if !slices.EqualFunc(got, c.want, func(a, b taken) bool { return a.key == b.key && slices.Equal(a.forms, b.forms) }) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
	if !slices.Equal(strasse, []string{"straße"}) {
		t.Errorf("merging changed a scope's forms: %q", strasse)
	}
}
