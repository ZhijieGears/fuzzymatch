package data

import (
	"fmt"
	"slices"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/fuzzymatch/gen"
	"github.com/ZhijieGears/fuzzymatch/ops"
)

type EntitySets struct {
	units     map[string]func() (*ops.EntityForms, error)
	countries []string
	languages []string
}

func NewEntitySets(s *datapack.Set, units *gearkit.Units) *EntitySets {
	e := &EntitySets{
		units:     map[string]func() (*ops.EntityForms, error){},
		countries: s.Installed(datapack.CountryPackage(EntityformsTable, "")),
		languages: s.Installed(datapack.LangPackage(EntityformsTable, "")),
	}
	for _, name := range slices.Concat(e.countries, e.languages) {
		e.units[name] = gearkit.Unit(units, name, func() (*ops.EntityForms, error) {
			p, err := s.Get(name)
			if err != nil {
				return nil, err
			}
			f := ops.NewEntityForms()
			addEntityForms(f, p, map[string]string{})
			return f, nil
		})
	}
	return e
}

func (e *EntitySets) Forms(kind gen.EntityKind, country string, languages []string) (ops.FormSet, error) {
	names := e.languages
	switch {
	case kind == gen.EntityKindCompany && country != "":
		names = []string{datapack.CountryPackage(EntityformsTable, country)}
	case kind == gen.EntityKindCompany:
		names = e.countries
	case len(languages) > 0:
		names = make([]string, len(languages))
		for i, l := range languages {
			names[i] = datapack.LangPackage(EntityformsTable, l)
		}
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("%w: no %s package for %s", datapack.ErrMissing, EntityformsTable, kind)
	}
	set := make(ops.FormSet, 0, len(names))
	for _, name := range names {
		unit := e.units[name]
		if unit == nil {
			return nil, fmt.Errorf("%w: %s", datapack.ErrMissing, name)
		}
		f, err := unit()
		if err != nil {
			return nil, err
		}
		if !slices.Contains(set, f) {
			set = append(set, f)
		}
	}
	return set, nil
}
