package rustcall

/*
// The C interface of bench/lang/rust/src/lib.rs, built on rapidfuzz-rs 0.5.0 by bench/rustcall/build.sh.
#cgo LDFLAGS: ${SRCDIR}/../lang/rust/target/release/libfuzzymatch_rs.a -ldl -lm -lpthread
#include <stdint.h>
typedef struct { uint32_t index, pad; double similarity; } Match;
int32_t match_batch(const uint8_t *query, uint32_t query_len, const uint8_t *input, const uint32_t *offsets,
	uint32_t n, uint32_t metric, uint32_t preprocess, uint32_t limit, double cutoff, Match *out);
*/
import "C"

import (
	"context"
	_ "embed"
	"encoding/binary"
	"errors"
	"fmt"
	"math"

	"github.com/tetratelabs/wazero"

	"github.com/ZhijieGears/fuzzymatch/gen"
)

const matchSize = 16

var ErrUnsupported = errors.New("rapidfuzz-rs has no such metric, unit or preprocessing")

type Options struct {
	Metric     gen.Metric
	Unit       gen.Unit
	Preprocess gen.Preprocess
	Limit      int
	Cutoff     float64
}

func (o Options) codes() (metric, preprocess uint32, err error) {
	switch o.Metric {
	case gen.MetricRatio:
	case gen.MetricJaroWinkler:
		metric = 1
	case gen.MetricLevenshtein, gen.MetricDamerauLevenshtein, gen.MetricOsa, gen.MetricHamming, gen.MetricLcs,
		gen.MetricIndel, gen.MetricJaro, gen.MetricPartialRatio, gen.MetricTokenSortRatio, gen.MetricTokenSetRatio,
		gen.MetricTokenRatio, gen.MetricPartialTokenSortRatio, gen.MetricPartialTokenSetRatio,
		gen.MetricPartialTokenRatio, gen.MetricWratio:
		return 0, 0, ErrUnsupported
	default:
		return 0, 0, ErrUnsupported
	}
	switch o.Preprocess {
	case gen.PreprocessNone:
	case gen.PreprocessDefault:
		preprocess = 1
	default:
		return 0, 0, ErrUnsupported
	}
	if o.Unit != gen.UnitCodePoint {
		return 0, 0, ErrUnsupported
	}
	return metric, preprocess, nil
}

func pack(choices []string) ([]byte, []uint32) {
	offsets := make([]uint32, len(choices)+1)
	size := 0
	for i, c := range choices {
		size += len(c)
		offsets[i+1] = uint32(size)
	}
	input := make([]byte, 0, size+1)
	for _, c := range choices {
		input = append(input, c...)
	}
	return append(input, 0), offsets
}

func round(x float64) float64 { return math.Round(x*1e6) / 1e6 }

func Cgo(_ context.Context, o Options, query string, choices []string) ([]gen.Match, error) {
	metric, preprocess, err := o.codes()
	if err != nil {
		return nil, err
	}
	input, offsets := pack(choices)
	q := append([]byte(query), 0)
	out := make([]C.Match, o.Limit)
	n := C.match_batch((*C.uint8_t)(&q[0]), C.uint32_t(len(query)), (*C.uint8_t)(&input[0]), (*C.uint32_t)(&offsets[0]),
		C.uint32_t(len(choices)), C.uint32_t(metric), C.uint32_t(preprocess), C.uint32_t(o.Limit), C.double(o.Cutoff), &out[0])
	if n < 0 {
		return nil, fmt.Errorf("match_batch: %d", n)
	}
	ms := make([]gen.Match, n)
	for i := range ms {
		ms[i] = gen.Match{Index: int(out[i].index), Similarity: round(float64(out[i].similarity))}
	}
	return ms, nil
}

//go:embed fuzzymatch_rs.wasm
var module []byte

func Wasm(maxChoices, maxBytes, maxLimit int) (func(context.Context, Options, string, []string) ([]gen.Match, error), error) {
	ctx := context.Background()
	rt := wazero.NewRuntime(ctx)
	mod, err := rt.Instantiate(ctx, module)
	if err != nil {
		return nil, err
	}
	alloc, call, mem := mod.ExportedFunction("alloc"), mod.ExportedFunction("match_batch"), mod.Memory()
	var ptrs [4]uint32
	for i, size := range []int{maxBytes, maxBytes + 1, 4 * (maxChoices + 1), matchSize * maxLimit} {
		r, err := alloc.Call(ctx, uint64(size))
		if err != nil {
			return nil, err
		}
		ptrs[i] = uint32(r[0])
	}
	qPtr, inPtr, offPtr, outPtr := ptrs[0], ptrs[1], ptrs[2], ptrs[3]
	stack := make([]uint64, 10)
	off := make([]byte, 4*(maxChoices+1))
	return func(_ context.Context, o Options, query string, choices []string) ([]gen.Match, error) {
		metric, preprocess, err := o.codes()
		if err != nil {
			return nil, err
		}
		input, offsets := pack(choices)
		if len(query) > maxBytes || len(input) > maxBytes+1 || len(choices) > maxChoices || o.Limit > maxLimit {
			return nil, errors.New("request larger than the wasm buffers")
		}
		mem.Write(qPtr, []byte(query))
		mem.Write(inPtr, input)
		for i, v := range offsets {
			binary.LittleEndian.PutUint32(off[4*i:], v)
		}
		mem.Write(offPtr, off[:4*len(offsets)])
		stack[0], stack[1], stack[2], stack[3], stack[4] = uint64(qPtr), uint64(len(query)), uint64(inPtr), uint64(offPtr), uint64(len(choices))
		stack[5], stack[6], stack[7], stack[8], stack[9] = uint64(metric), uint64(preprocess), uint64(o.Limit), math.Float64bits(o.Cutoff), uint64(outPtr)
		if err := call.CallWithStack(ctx, stack); err != nil {
			return nil, err
		}
		n := int32(uint32(stack[0]))
		if n < 0 {
			return nil, fmt.Errorf("match_batch: %d", n)
		}
		raw, ok := mem.Read(outPtr, uint32(matchSize*int(n)))
		if !ok {
			return nil, errors.New("wasm result out of range")
		}
		ms := make([]gen.Match, n)
		for i := range ms {
			r := raw[i*matchSize:]
			ms[i] = gen.Match{
				Index:      int(binary.LittleEndian.Uint32(r)),
				Similarity: round(math.Float64frombits(binary.LittleEndian.Uint64(r[8:]))),
			}
		}
		return ms, nil
	}, nil
}
