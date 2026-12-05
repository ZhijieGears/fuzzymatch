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

const mergedLimit = 64

type EntitySets struct {
	dir     string
	units   map[string]func() (*ops.EntityForms, error)
	mu      sync.RWMutex
	merged  map[string]formsOrError
	combos  int
	pending sync.Mutex
}

type formsOrError struct {
	forms *ops.EntityForms
	err   error
}

func NewEntitySets(dir string, manifest []byte, lazy func(unit string) bool) (*EntitySets, error) {
	m, err := datapack.ParseManifest(manifest)
	if err != nil {
		return nil, err
	}
	e := &EntitySets{dir: dir, units: map[string]func() (*ops.EntityForms, error){}, merged: map[string]formsOrError{}}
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
	eager := false
	for _, name := range slices.Sorted(maps.Keys(e.units)) {
		if lazy(name) {
			continue
		}
		eager = true
		if _, err := e.units[name](); err != nil {
			return nil, err
		}
	}
	if eager {
		for _, prefix := range []string{EntityformsCountry, EntityformsLang} {
			if _, err := e.get(prefix, nil); err != nil && !errors.Is(err, datapack.ErrMissing) {
				return nil, err
			}
		}
	}
	return e, nil
}

func (e *EntitySets) Forms(kind gen.EntityKind, country string, languages []string) (*ops.EntityForms, error) {
	if kind == gen.EntityKindCompany {
		if country == "" {
			return e.get(EntityformsCountry, nil)
		}
		return e.get(EntityformsCountry, []string{country})
	}
	return e.get(EntityformsLang, languages)
}

func (e *EntitySets) get(prefix string, codes []string) (*ops.EntityForms, error) {
	if len(codes) == 1 {
		unit := e.units[prefix+codes[0]]
		if unit == nil {
			return nil, fmt.Errorf("%w: %s%s", datapack.ErrMissing, prefix, codes[0])
		}
		return unit()
	}
	key := prefix + "*"
	if len(codes) > 1 {
		codes = slices.Compact(slices.Sorted(slices.Values(codes)))
		key = prefix + strings.Join(codes, ",")
	}
	e.mu.RLock()
	f, ok := e.merged[key]
	e.mu.RUnlock()
	if ok {
		return f.forms, f.err
	}
	e.pending.Lock()
	defer e.pending.Unlock()
	e.mu.RLock()
	f, ok = e.merged[key]
	e.mu.RUnlock()
	if ok {
		return f.forms, f.err
	}
	f.forms, f.err = e.merge(prefix, codes)
	e.mu.Lock()
	defer e.mu.Unlock()
	if len(codes) > 1 {
		if e.combos == mergedLimit {
			for k := range e.merged {
				if strings.Contains(k, ",") {
					delete(e.merged, k)
				}
			}
			e.combos = 0
		}
		e.combos++
	}
	e.merged[key] = f
	return f.forms, f.err
}

func (e *EntitySets) merge(prefix string, codes []string) (*ops.EntityForms, error) {
	var names []string
	for _, c := range codes {
		names = append(names, prefix+c)
	}
	if len(codes) == 0 {
		for name := range e.units {
			if strings.HasPrefix(name, prefix) {
				names = append(names, name)
			}
		}
		slices.Sort(names)
		if len(names) == 0 {
			return nil, fmt.Errorf("%w: no %s*", datapack.ErrMissing, prefix)
		}
	}
	if len(names) == 1 {
		if unit := e.units[names[0]]; unit != nil {
			return unit()
		}
	}
	f := ops.NewEntityForms()
	for _, name := range names {
		unit := e.units[name]
		if unit == nil {
			return nil, fmt.Errorf("%w: %s", datapack.ErrMissing, name)
		}
		g, err := unit()
		if err != nil {
			return nil, err
		}
		f.Merge(g)
	}
	return f, nil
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
