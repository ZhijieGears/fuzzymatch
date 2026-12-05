package data

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/fuzzymatch/gen"
	"github.com/ZhijieGears/fuzzymatch/ops"
)

type EntitySets struct {
	countries, languages map[string]*datapack.Pack
	mu                   sync.Mutex
	merged               map[string]*ops.EntityForms
}

func LoadEntitySets(s *datapack.Set) (*EntitySets, error) {
	e := &EntitySets{
		countries: map[string]*datapack.Pack{}, languages: map[string]*datapack.Pack{},
		merged: map[string]*ops.EntityForms{},
	}
	for name := range Recipes {
		code, ok := strings.CutPrefix(name, EntityformsTable+"-")
		if !ok {
			continue
		}
		p, err := s.Get(name)
		switch {
		case err == nil:
		case errors.Is(err, datapack.ErrMissing):
			continue
		default:
			return nil, err
		}
		if unicode.IsUpper(rune(code[0])) {
			e.countries[code] = p
		} else {
			e.languages[code] = p
		}
	}
	return e, nil
}

func (e *EntitySets) Forms(kind gen.EntityKind, country string, languages []string) (*ops.EntityForms, error) {
	installed, asked, what := e.languages, languages, "language"
	if kind == gen.EntityKindCompany {
		installed, asked, what = e.countries, nil, "country"
		if country != "" {
			asked = []string{country}
		}
	}
	if len(asked) == 0 {
		asked = slices.Sorted(maps.Keys(installed))
		if len(asked) == 0 {
			return nil, fmt.Errorf("%w: no %s of %s installed", datapack.ErrMissing, what, EntityformsTable)
		}
	}
	asked = slices.Compact(slices.Sorted(slices.Values(asked)))
	for _, c := range asked {
		if installed[c] == nil {
			return nil, fmt.Errorf("%w: %s-%s", datapack.ErrMissing, EntityformsTable, c)
		}
	}
	key := what + ":" + strings.Join(asked, ",")
	e.mu.Lock()
	defer e.mu.Unlock()
	if f, ok := e.merged[key]; ok {
		return f, nil
	}
	f := ops.NewEntityForms()
	for _, c := range asked {
		AddEntityForms(f, installed[c])
	}
	e.merged[key] = f
	return f, nil
}
