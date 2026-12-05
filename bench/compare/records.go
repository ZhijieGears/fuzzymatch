package compare

import (
	"context"
	"encoding/json"

	"github.com/ZhijieGears/fuzzymatch/gen"
	"github.com/ZhijieGears/fuzzymatch/ops"
)

func ownDedup(c map[string]any) string {
	b, err := json.Marshal(c["request"])
	if err != nil {
		panic(err)
	}
	var req gen.DedupRequest
	if err := req.UnmarshalJSON(b); err != nil {
		panic(err)
	}
	r, err := ops.Dedup(context.Background(), &req)
	if err != nil {
		panic(err)
	}
	out, err := r.MarshalJSON()
	if err != nil {
		panic(err)
	}
	var m map[string]any
	if err := json.Unmarshal(out, &m); err != nil {
		panic(err)
	}
	return encode(m)
}
