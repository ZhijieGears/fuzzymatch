package compare

import (
	"encoding/json"
	"sync"

	"github.com/ZhijieGears/fuzzymatch/bench/entities"
	"github.com/ZhijieGears/fuzzymatch/data"
	"github.com/ZhijieGears/fuzzymatch/gen"
)

var sets = sync.OnceValue(func() *data.EntitySets { return entities.Load("..") })

func ownEntity(c map[string]any) string {
	kind := gen.EntityKind(param(c, "kind", ""))
	f, err := sets().Forms(kind, param(c, "country", ""), strs(param[any](c, "languages", nil)))
	if err != nil {
		panic(err)
	}
	r := f.Compare(kind, str(c["a_text"]), str(c["b_text"]))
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
