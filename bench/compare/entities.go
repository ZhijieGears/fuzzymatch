package compare

import (
	"encoding/json"
	"sync"

	"github.com/ZhijieGears/fuzzymatch/bench/entities"
	"github.com/ZhijieGears/fuzzymatch/gen"
	"github.com/ZhijieGears/fuzzymatch/ops"
)

var forms = sync.OnceValue(func() *ops.EntityForms { return entities.Load("..") })

func ownEntity(c map[string]any) string {
	r := forms().Compare(gen.EntityKind(param(c, "kind", "")), str(c["a_text"]), str(c["b_text"]))
	b, err := json.Marshal(r)
	if err != nil {
		panic(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		panic(err)
	}
	for k, v := range m {
		if v == nil {
			delete(m, k)
		}
	}
	return encode(m)
}
