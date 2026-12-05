package fuzzymatch

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/fuzzymatch/data"
)

func dataDir(t *testing.T, packages ...string) string {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	dir := t.TempDir()
	if len(packages) == 0 {
		packages = slices.Sorted(maps.Keys(data.Recipes()))
	}
	for _, p := range packages {
		args := []string{"build", p, filepath.Join("data", data.EntityformsSources(p)), dir}
		if err := build.Run(Manifest, data.Recipes(), args, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func testServer(t *testing.T) *httptest.Server {
	t.Helper()
	return serverWith(t, dataDir(t), Config{})
}

var loadModes = map[string]Config{"eager": {}, "lazy": {Lazy: []string{"*"}}}

func serverWith(t *testing.T, dir string, c Config) *httptest.Server {
	t.Helper()
	g, err := New(dir, c)
	if err != nil {
		t.Fatal(err)
	}
	h, err := Handler(g)
	if err != nil {
		t.Fatal(err)
	}
	s := httptest.NewServer(gearkit.Mux(gearkit.Gear{Name: "fuzzymatch", Version: "test", Manifest: Manifest, Handler: h},
		false, slog.New(slog.NewJSONHandler(io.Discard, nil))))
	t.Cleanup(s.Close)
	return s
}

func paths(t *testing.T) map[string]string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("contract", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	path := ""
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "  /") && strings.HasSuffix(line, ":") {
			path = strings.TrimSuffix(strings.TrimSpace(line), ":")
		} else if id, ok := strings.CutPrefix(strings.TrimSpace(line), "operationId: "); ok {
			out[id] = path
		}
	}
	return out
}

var batch = map[string]struct {
	field string
	item  []string
}{
	"compareStrings":     {"pairs", []string{"a", "b"}},
	"matchStrings":       {"queries", []string{"query"}},
	"encodePhonetic":     {"values", []string{"value"}},
	"matchAbbreviations": {"pairs", []string{"short", "long"}},
	"compareEntities":    {"pairs", []string{"a_text:a", "b_text:b"}},
	"dedupRecords":       {"", nil},
}

func item(c map[string]any, keys []string) any {
	if len(keys) == 1 {
		return c[keys[0]]
	}
	m := map[string]any{}
	for _, k := range keys {
		from, to, ok := strings.Cut(k, ":")
		if !ok {
			to = from
		}
		m[to] = c[from]
	}
	return m
}

func results(c map[string]any, keys []string) map[string]any {
	r := map[string]any{}
	for k, v := range c {
		if k != "params" && !slices.ContainsFunc(keys, func(key string) bool { return strings.Split(key, ":")[0] == k }) {
			r[k] = v
		}
	}
	return r
}

func post(t *testing.T, url string, body any) (int, string, []byte) {
	t.Helper()
	b, _ := json.Marshal(body)
	resp, err := http.Post(url, "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	out, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header.Get("Content-Type"), out
}

func TestManifestListsEveryOperation(t *testing.T) {
	if !strings.Contains(string(Manifest), "name: fuzzymatch\n") {
		t.Fatalf("manifest: %s", Manifest)
	}
	for op := range paths(t) {
		if !strings.Contains(string(Manifest), "  "+op+":") {
			t.Errorf("gear.yaml does not list %s", op)
		}
	}
}

func TestCasesOverHTTP(t *testing.T) {
	dir := dataDir(t)
	for mode, c := range loadModes {
		t.Run(mode, func(t *testing.T) { casesOverHTTP(t, serverWith(t, dir, c)) })
	}
}

func casesOverHTTP(t *testing.T, s *httptest.Server) {
	paths := paths(t)
	files, _ := filepath.Glob(filepath.Join("tests", "cases", "*.json"))
	if len(files) != len(paths) {
		t.Fatalf("%d case files for %d operations", len(files), len(paths))
	}
	for _, path := range files {
		raw, _ := os.ReadFile(path)
		var f struct {
			Operation string           `json:"operation"`
			Cases     []map[string]any `json:"cases"`
		}
		if err := json.Unmarshal(raw, &f); err != nil {
			t.Fatal(err)
		}
		in, ok := batch[f.Operation]
		if !ok {
			t.Fatalf("%s: no batch field for %s", path, f.Operation)
		}
		if in.field == "" {
			for _, c := range f.Cases {
				code, _, body := post(t, s.URL+paths[f.Operation], c["request"])
				var got map[string]any
				if code != 200 || json.Unmarshal(body, &got) != nil {
					t.Fatalf("%s: status %d %s", f.Operation, code, body)
				}
				want := maps.Clone(c)
				delete(want, "request")
				if !reflect.DeepEqual(got, want) {
					t.Errorf("%s:\n got  %v\n want %v", f.Operation, got, want)
				}
			}
			continue
		}
		batches := map[string][]map[string]any{}
		var order []string
		for _, c := range f.Cases {
			key, _ := json.Marshal(c["params"])
			if _, ok := batches[string(key)]; !ok {
				order = append(order, string(key))
			}
			batches[string(key)] = append(batches[string(key)], c)
		}
		for _, key := range order {
			cases := batches[key]
			req := map[string]any{}
			if p, ok := cases[0]["params"].(map[string]any); ok {
				for k, v := range p {
					req[k] = v
				}
			}
			items := []any{}
			for _, c := range cases {
				items = append(items, item(c, in.item))
			}
			req[in.field] = items
			code, _, body := post(t, s.URL+paths[f.Operation], req)
			if code != 200 {
				t.Fatalf("%s: status %d %s", f.Operation, code, body)
			}
			var got struct{ Results []map[string]any }
			if err := json.Unmarshal(body, &got); err != nil {
				t.Fatal(err)
			}
			for i, c := range cases {
				if want := results(c, in.item); !reflect.DeepEqual(got.Results[i], want) {
					t.Errorf("%s %v %v:\n got  %v\n want %v", f.Operation, item(c, in.item), c["params"], got.Results[i], want)
				}
			}
		}
	}
}

func TestRejectedRequests(t *testing.T) {
	s := testServer(t)
	pair := map[string]string{"a": "x", "b": "y"}
	cases := []struct {
		name, path string
		body       any
	}{
		{"no pairs", "/strings/compare", map[string]any{"metric": "ratio"}},
		{"empty batch", "/strings/compare", map[string]any{"metric": "ratio", "pairs": []any{}}},
		{"too many pairs", "/strings/compare", map[string]any{"metric": "ratio", "pairs": make([]map[string]string, 1001)}},
		{"string too long", "/strings/compare", map[string]any{"metric": "ratio", "pairs": []any{map[string]string{"a": strings.Repeat("字", 257), "b": ""}}}},
		{"no metric", "/strings/compare", map[string]any{"pairs": []any{pair}}},
		{"unknown metric", "/strings/compare", map[string]any{"metric": "cosine", "pairs": []any{pair}}},
		{"unknown unit", "/strings/compare", map[string]any{"metric": "ratio", "unit": "byte", "pairs": []any{pair}}},
		{"no choices", "/strings/match", map[string]any{"metric": "ratio", "queries": []string{"x"}}},
		{"too many choices", "/strings/match", map[string]any{"metric": "ratio", "queries": []string{"x"}, "choices": make([]string, 10001)}},
		{"limit 0", "/strings/match", map[string]any{"metric": "ratio", "queries": []string{"x"}, "choices": []string{"y"}, "limit": 0}},
		{"cutoff above 1", "/strings/match", map[string]any{"metric": "ratio", "queries": []string{"x"}, "choices": []string{"y"}, "cutoff": 1.5}},
		{"not json", "/strings/compare", "{"},
		{"weight 0", "/records/dedup", map[string]any{"fields": []any{map[string]any{"name": "n", "metric": "ratio", "weight": 0}}, "threshold": 0.5, "records": []any{map[string]string{}}}},
		{"no threshold", "/records/dedup", map[string]any{"fields": []any{map[string]any{"name": "n", "metric": "ratio"}}, "records": []any{map[string]string{}}}},
		{"unknown blocking", "/records/dedup", map[string]any{"fields": []any{map[string]any{"name": "n", "metric": "ratio"}}, "blocking": []any{map[string]any{"field": "n", "method": "sorted"}}, "threshold": 0.5, "records": []any{map[string]string{}}}},
		{"too many records", "/records/dedup", map[string]any{"fields": []any{map[string]any{"name": "n", "metric": "ratio"}}, "threshold": 0.5, "records": make([]map[string]string, 10001)}},
		{"no kind", "/entities/compare", map[string]any{"pairs": []any{pair}}},
	}
	for _, c := range cases {
		code, ct, body := post(t, s.URL+c.path, c.body)
		var p map[string]any
		_ = json.Unmarshal(body, &p)
		if code != 400 || ct != "application/problem+json" || p["code"] != gearkit.CodeInvalidRequest || p["retryable"] != false {
			t.Errorf("%s: %d %s %s", c.name, code, ct, body)
		}
	}
	code, _, body := post(t, s.URL+"/nope", map[string]any{})
	if code != 404 || !strings.Contains(string(body), gearkit.CodeNotFound) {
		t.Errorf("unknown path: %d %s", code, body)
	}
}

func TestManifest(t *testing.T) {
	s := testServer(t)
	resp, err := http.Get(s.URL + "/manifest")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	if !bytes.Equal(b, Manifest) {
		t.Fatalf("manifest: %s", b)
	}
}

func TestWithoutEntityData(t *testing.T) {
	s := serverWith(t, t.TempDir(), Config{})
	pair := []map[string]string{{"a": "Acme Inc.", "b": "Acme Incorporated"}}
	code, _, body := post(t, s.URL+"/entities/compare", map[string]any{"kind": "company", "pairs": pair})
	if code != 503 || !strings.Contains(string(body), gearkit.CodeDataMissing) {
		t.Errorf("entities without their data package: %d %s", code, body)
	}
	code, _, body = post(t, s.URL+"/strings/compare", map[string]any{"metric": "levenshtein", "pairs": pair})
	if code != 200 {
		t.Errorf("strings without data packages: %d %s", code, body)
	}
}

func TestManifestListsTheBuiltPackages(t *testing.T) {
	dir := dataDir(t)
	for p := range data.Recipes() {
		if err := build.Run(Manifest, data.Recipes(), []string{"release", p, filepath.Join(dir, p+".gpk")}, io.Discard); err != nil {
			t.Error(err)
		}
	}
}

func TestEntitiesOfPackagesNotInstalled(t *testing.T) {
	dir := dataDir(t, "entityforms-country-DE", "entityforms-lang-de")
	for mode, c := range loadModes {
		t.Run(mode, func(t *testing.T) { entitiesNotInstalled(t, serverWith(t, dir, c)) })
	}
}

func entitiesNotInstalled(t *testing.T, s *httptest.Server) {
	pair := []map[string]string{{"a": "Siemens AG", "b": "Siemens Aktiengesellschaft"}}
	for _, c := range []struct {
		body map[string]any
		code int
	}{
		{map[string]any{"kind": "company", "country": "DE", "pairs": pair}, 200},
		{map[string]any{"kind": "company", "pairs": pair}, 200},
		{map[string]any{"kind": "company", "country": "CN", "pairs": pair}, 503},
		{map[string]any{"kind": "person", "languages": []string{"de"}, "pairs": pair}, 200},
		{map[string]any{"kind": "address", "languages": []string{"de", "en"}, "pairs": pair}, 503},
	} {
		code, _, body := post(t, s.URL+"/entities/compare", c.body)
		if code != c.code || code == 503 && !strings.Contains(string(body), gearkit.CodeDataMissing) {
			t.Errorf("%v: %d %s", c.body, code, body)
		}
	}
}

func TestDedupStopsWhenTheTimeRunsOut(t *testing.T) {
	s := testServer(t)
	records := make([]map[string]string, 10000)
	for i := range records {
		records[i] = map[string]string{"n": strings.Repeat("ab", i%100+1)}
	}
	b, _ := json.Marshal(map[string]any{"fields": []any{map[string]any{"name": "n", "metric": "levenshtein"}}, "threshold": 0.9, "records": records})
	req, _ := http.NewRequest(http.MethodPost, s.URL+"/records/dedup", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(gearkit.TimeoutHeader, "100")
	start := time.Now()
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 504 || !strings.Contains(string(body), gearkit.CodeTimeout) || time.Since(start) > 5*time.Second {
		t.Errorf("dedup past its time budget: %d %s after %v", resp.StatusCode, body, time.Since(start))
	}
}

func TestDamagedPackage(t *testing.T) {
	dir := dataDir(t, "entityforms-lang-de")
	if err := os.WriteFile(filepath.Join(dir, "entityforms-lang-de.gpk"), []byte("damaged"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := New(dir, Config{}); err == nil {
		t.Error("eager: start-up accepted a damaged package")
	}
	s := serverWith(t, dir, loadModes["lazy"])
	pair := []map[string]string{{"a": "Hans Müller", "b": "Hans Mueller"}}
	if code, _, body := post(t, s.URL+"/entities/compare", map[string]any{"kind": "person", "pairs": pair}); code != 500 {
		t.Errorf("lazy: %d %s", code, body)
	}
}

func TestConfigFromEnv(t *testing.T) {
	for v, ok := range map[string]bool{"": true, `{"lazy":["entityforms-*"]}`: true, `{"lazy":["["]}`: false, `{"eager":true}`: false} {
		t.Setenv(ConfigEnv, v)
		if _, err := ConfigFromEnv(); (err == nil) != ok {
			t.Errorf("%q: %v", v, err)
		}
	}
	if !(Config{Lazy: []string{"entityforms-lang-*"}}).lazy("entityforms-lang-de") || (Config{}).lazy(DaitchMokotoffUnit) {
		t.Error("lazy patterns")
	}
}
