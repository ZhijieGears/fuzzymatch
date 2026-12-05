package fuzzymatch

import (
	"context"
	_ "embed"
	"errors"
	"net/http"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/fuzzymatch/data"

	"github.com/ZhijieGears/fuzzymatch/gen"
	"github.com/ZhijieGears/fuzzymatch/ops"
)

//go:embed gear.yaml
var Manifest []byte

type Gear struct {
	entities        *ops.EntityForms
	entitiesMissing error
}

var _ gen.Handler = (*Gear)(nil)

func New(dataDir string) (*Gear, error) {
	s, err := datapack.Load(dataDir, Manifest)
	if err != nil {
		return nil, err
	}
	g := &Gear{}
	switch p, err := s.Get("entityforms"); {
	case errors.Is(err, datapack.ErrMissing):
		g.entitiesMissing = err
	case err != nil:
		return nil, err
	default:
		if g.entities, err = data.EntityFormsOf(p); err != nil {
			return nil, err
		}
	}
	return g, nil
}

func Open(dataDir string) (http.Handler, error) {
	g, err := New(dataDir)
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
	if g.entities == nil {
		return nil, g.entitiesMissing
	}
	out := make([]gen.EntityResult, len(req.Pairs))
	for i, p := range req.Pairs {
		out[i] = g.entities.Compare(req.Kind, p.A, p.B)
	}
	return &gen.CompareEntitiesOK{Results: out}, nil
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

var ErrNoOperations = errors.New("contract/openapi.yaml has no operations yet")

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
		return nil, ErrNoOperations
	}
	return h, nil
}
