package tables

import (
	"go.feluqa.numerimondes.com/panel/dsl/wire"
)

// EditLists applies an edit to each mutable node list in traversal order.
func (t *TableBuilder) EditLists(fn func([]any) []any) {
	opts := t.Options()
	for _, key := range []string{"headerActions", "rowActions", "bulkActions"} {
		if _, ok := opts[key]; ok {
			opts[key] = fn(wire.AsList(opts[key]))
		}
	}
}
