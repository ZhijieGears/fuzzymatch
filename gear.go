package fuzzymatch

import (
	"context"
	_ "embed"
	"errors"
	"net/http"

	gearkit "github.com/ZhijieGears/gearkit/go"

	"github.com/ZhijieGears/fuzzymatch/data"
	"github.com/ZhijieGears/fuzzymatch/gen"
	"github.com/ZhijieGears/fuzzymatch/ops"
)

//go:embed gear.yaml
var Manifest []byte

type Gear struct {
	forms *data.Forms
}

var _ gen.Handler = (*Gear)(nil)

// New builds the Gear on the data installed in dataDir. Everything it builds from code or data is a load unit
// registered in the returned Units (launchpad docs/platform/performance.md section 2): the data packages
// legalforms and libpostal through Units.Data, the Daitch-Mokotoff rules through gearkit.Unit; nothing is built at
// package initialization.
func New(dataDir string, c gearkit.Config) (*Gear, *gearkit.Units, error) {
	units := gearkit.NewUnits(c)
	s, err := units.Data(dataDir, Manifest)
	if err != nil {
		return nil, nil, err
	}
	gearkit.Unit(units, daitchMokotoffUnit, func() (struct{}, error) {
		ops.LoadDaitchMokotoff()
		return struct{}{}, nil
	})
	g := &Gear{forms: data.NewForms(s)}
	if err := units.Start(); err != nil {
		return nil, nil, err
	}
	return g, units, nil
}

const daitchMokotoffUnit = "daitch_mokotoff"

func Open(dataDir string, c gearkit.Config) (http.Handler, error) {
	g, _, err := New(dataDir, c)
	if err != nil {
		return nil, err
	}
	return Handler(g)
}

func (g *Gear) CompareStrings(_ context.Context, req *gen.CompareRequest) (*gen.CompareStringsOK, error) {
	e := ops.NewEncoder(req.Unit.Or(gen.UnitCodePoint), req.Preprocess.Or(gen.PreprocessNone))
	out := make([]gen.CompareResult, len(req.Pairs))
	for i, p := range req.Pairs {
		out[i] = e.Compare(req.Metric, p.A, p.B)
	}
	return &gen.CompareStringsOK{Results: out}, nil
}

func (g *Gear) MatchStrings(_ context.Context, req *gen.MatchRequest) (*gen.MatchStringsOK, error) {
	e := ops.NewEncoder(req.Unit.Or(gen.UnitCodePoint), req.Preprocess.Or(gen.PreprocessNone))
	o := ops.MatchOptions{Metric: req.Metric, Limit: req.Limit.Or(5), Cutoff: req.Cutoff.Or(0)}
	return &gen.MatchStringsOK{Results: e.Match(o, req.Queries, req.Choices)}, nil
}

func (g *Gear) EncodePhonetic(_ context.Context, req *gen.PhoneticRequest) (*gen.EncodePhoneticOK, error) {
	out := make([]gen.PhoneticResult, len(req.Values))
	for i, v := range req.Values {
		out[i] = ops.Phonetic(req.Algorithm, v)
	}
	return &gen.EncodePhoneticOK{Results: out}, nil
}

func (g *Gear) MatchAbbreviations(_ context.Context, req *gen.AbbreviationRequest) (*gen.MatchAbbreviationsOK, error) {
	out := make([]gen.AbbreviationResult, len(req.Pairs))
	for i, p := range req.Pairs {
		out[i] = ops.Abbreviation(p.Short, p.Long)
	}
	return &gen.MatchAbbreviationsOK{Results: out}, nil
}

func (g *Gear) CompareEntities(_ context.Context, req *gen.EntityRequest) (*gen.CompareEntitiesOK, error) {
	forms, none, err := g.forms.Scopes(req.Kind, req.Country.Or(""), req.Languages)
	if err != nil {
		return nil, err
	}
	out := make([]gen.EntityResult, len(req.Pairs))
	for i, p := range req.Pairs {
		out[i] = forms.Compare(req.Kind, p.A, p.B)
	}
	return &gen.CompareEntitiesOK{Results: out, NoDataFor: none}, nil
}

func (g *Gear) DedupRecords(ctx context.Context, req *gen.DedupRequest) (*gen.DedupResult, error) {
	return ops.Dedup(ctx, req)
}

func (g *Gear) NewError(ctx context.Context, err error) *gen.ProblemStatusCode {
	p := gearkit.ProblemFor(ctx, err)
	return &gen.ProblemStatusCode{StatusCode: p.Status, Response: gen.Problem{
		Type: "about:blank", Status: p.Status, Code: p.Code, Retryable: p.Retryable,
		Detail: gen.NewOptString(p.Detail),
	}}
}

func Handler(g *Gear) (http.Handler, error) {
	srv, err := gen.NewServer(g,
		gen.WithErrorHandler(gearkit.ErrorHandler),
		gen.WithNotFound(gearkit.NotFound),
		gen.WithMethodNotAllowed(gearkit.MethodNotAllowed),
	)
	if err != nil {
		return nil, err
	}
	// ogen v1.27.0 generates no router, so no ServeHTTP, for a contract without operations.
	h, ok := any(srv).(http.Handler)
	if !ok {
		return nil, errors.New("contract/openapi.yaml has no operations yet")
	}
	return h, nil
}
