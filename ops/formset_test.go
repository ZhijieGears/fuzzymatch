package ops

import (
	"slices"
	"testing"
)

type fakeScope struct {
	most  int
	forms map[string][]string
}

func (f fakeScope) Most(EntityFormKind) int { return f.most }

func (f fakeScope) Forms(_ EntityFormKind, phrase string) []string { return f.forms[phrase] }

func (fakeScope) Joined(string) (string, []string, bool, bool) { return "", nil, false, false }

func TestFormSetAcrossScopes(t *testing.T) {
	street := []string{"street"}
	a := fakeScope{2, map[string][]string{"st": street, "ab cd": {"abcd"}, "rd": {"road"}}}
	b := fakeScope{1, map[string][]string{"st": {"saint"}, "rd": {"road"}}}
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
	one := FormSet{fakeScope{1, map[string][]string{"st": {"saint", "street"}}}}
	if _, forms := one.longest(FormAddress, []string{"st"}, 0, 1, true); !slices.Equal(forms, []string{"saint", "street"}) {
		t.Errorf("one scope's forms of an address word: %q", forms)
	}
	if !slices.Equal(street, []string{"street"}) {
		t.Errorf("merging changed a scope's forms: %q", street)
	}
}

func TestFormSetStripAndWhole(t *testing.T) {
	set := FormSet{fakeScope{1, map[string][]string{"dr": {"doctor"}, "jr": {"junior"}, "phd": {"phd"}}}}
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
