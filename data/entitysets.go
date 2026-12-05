package data

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/fuzzymatch/gen"
	"github.com/ZhijieGears/fuzzymatch/ops"
)

type EntitySets struct {
	dir   string
	units map[string]func() (*ops.EntityForms, error)
	names map[string][]string
}

func NewEntitySets(dir string, manifest []byte, lazy func(unit string) bool) (*EntitySets, error) {
	m, err := datapack.ParseManifest(manifest)
	if err != nil {
		return nil, err
	}
	e := &EntitySets{dir: dir, units: map[string]func() (*ops.EntityForms, error){}, names: map[string][]string{}}
	for _, d := range m.Data {
		if !strings.HasPrefix(d.Name, EntityformsTable+"-") || dir == "" {
			continue
		}
		switch _, err := os.Stat(filepath.Join(dir, d.Name+".gpk")); {
		case errors.Is(err, os.ErrNotExist):
			continue
		case err != nil:
			return nil, err
		}
		e.units[d.Name] = sync.OnceValues(func() (*ops.EntityForms, error) { return e.load(d.Name) })
	}
	for _, name := range slices.Sorted(maps.Keys(e.units)) {
		for _, prefix := range []string{EntityformsCountry, EntityformsLang} {
			if strings.HasPrefix(name, prefix) {
				e.names[prefix] = append(e.names[prefix], name)
			}
		}
		if lazy(name) {
			continue
		}
		if _, err := e.units[name](); err != nil {
			return nil, err
		}
	}
	return e, nil
}

func (e *EntitySets) Forms(kind gen.EntityKind, country string, languages []string) (ops.FormSet, error) {
	prefix, codes := EntityformsLang, languages
	if kind == gen.EntityKindCompany {
		prefix, codes = EntityformsCountry, nil
		if country != "" {
			codes = []string{country}
		}
	}
	names := e.names[prefix]
	if len(codes) > 0 {
		names = make([]string, len(codes))
		for i, c := range codes {
			names[i] = prefix + c
		}
	} else if len(names) == 0 {
		return nil, fmt.Errorf("%w: no %s*", datapack.ErrMissing, prefix)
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

func (e *EntitySets) load(name string) (*ops.EntityForms, error) {
	p, err := datapack.Open(e.dir, name+".gpk")
	if err != nil {
		return nil, fmt.Errorf("data package %s: %w", name, err)
	}
	defer func() { _ = p.Close() }()
	if p.Meta.Name != name {
		return nil, fmt.Errorf("data package %s.gpk holds %s", name, p.Meta.Name)
	}
	f := ops.NewEntityForms()
	addEntityForms(f, p, map[string]string{})
	return f, nil
}
