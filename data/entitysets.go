package data

import (
	"errors"
	"fmt"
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
	listed  map[string]bool
	mu      sync.RWMutex
	forms   map[string]formsOrError
	merged  int
	pending sync.Mutex
}

type formsOrError struct {
	forms *ops.EntityForms
	err   error
}

func NewEntitySets(dir string, manifest []byte) (*EntitySets, error) {
	m, err := datapack.ParseManifest(manifest)
	if err != nil {
		return nil, err
	}
	e := &EntitySets{dir: dir, listed: map[string]bool{}, forms: map[string]formsOrError{}}
	for _, d := range m.Data {
		if strings.HasPrefix(d.Name, EntityformsTable+"-") {
			e.listed[d.Name] = true
		}
	}
	return e, nil
}

func (e *EntitySets) Forms(kind gen.EntityKind, country string, languages []string) (*ops.EntityForms, error) {
	prefix, codes := EntityformsLang, languages
	if kind == gen.EntityKindCompany {
		prefix, codes = EntityformsCountry, nil
		if country != "" {
			codes = []string{country}
		}
	}
	var key string
	switch len(codes) {
	case 0:
		key = prefix + "*"
	case 1:
		key = prefix + codes[0]
	default:
		codes = slices.Compact(slices.Sorted(slices.Values(codes)))
		key = prefix + strings.Join(codes, ",")
	}
	e.mu.RLock()
	f, ok := e.forms[key]
	e.mu.RUnlock()
	if ok {
		return f.forms, f.err
	}
	e.pending.Lock()
	defer e.pending.Unlock()
	e.mu.RLock()
	f, ok = e.forms[key]
	e.mu.RUnlock()
	if ok {
		return f.forms, f.err
	}
	f.forms, f.err = e.derive(prefix, codes)
	e.mu.Lock()
	defer e.mu.Unlock()
	if len(codes) > 1 {
		if e.merged == mergedLimit {
			for k := range e.forms {
				if strings.Contains(k, ",") {
					delete(e.forms, k)
				}
			}
			e.merged = 0
		}
		e.merged++
	}
	e.forms[key] = f
	return f.forms, f.err
}

func (e *EntitySets) derive(prefix string, codes []string) (*ops.EntityForms, error) {
	var names []string
	if len(codes) == 0 {
		for name := range e.listed {
			if !strings.HasPrefix(name, prefix) {
				continue
			}
			switch _, err := os.Stat(filepath.Join(e.dir, name+".gpk")); {
			case err == nil:
				names = append(names, name)
			case !errors.Is(err, os.ErrNotExist):
				return nil, err
			}
		}
		if len(names) == 0 {
			return nil, fmt.Errorf("%w: no %s*", datapack.ErrMissing, prefix)
		}
		slices.Sort(names)
	} else {
		for _, c := range codes {
			names = append(names, prefix+c)
		}
	}
	f, seen := ops.NewEntityForms(), map[string]string{}
	for _, name := range names {
		if err := e.add(f, name, seen); err != nil {
			return nil, err
		}
	}
	return f, nil
}

func (e *EntitySets) add(f *ops.EntityForms, name string, seen map[string]string) error {
	if !e.listed[name] || e.dir == "" {
		return fmt.Errorf("%w: %s", datapack.ErrMissing, name)
	}
	p, err := datapack.Open(e.dir, name+".gpk")
	switch {
	case errors.Is(err, os.ErrNotExist):
		return fmt.Errorf("%w: %s", datapack.ErrMissing, name)
	case err != nil:
		return fmt.Errorf("data package %s: %w", name, err)
	}
	defer func() { _ = p.Close() }()
	if p.Meta.Name != name {
		return fmt.Errorf("data package %s.gpk holds %s", name, p.Meta.Name)
	}
	addEntityForms(f, p, seen)
	return nil
}
