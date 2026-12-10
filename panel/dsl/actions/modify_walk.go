package actions

import (
	"go.feluqa.numerimondes.com/panel/dsl/layout"
	"go.feluqa.numerimondes.com/panel/dsl/wire"
)

// EditLists applies an edit to each mutable node list in traversal order.
func (a *ActionBuilder) EditLists(fn func([]any) []any) {
	if body := a.ModalBody(); body != nil {
		a.spec["body"] = layout.OneNode(wire.LayoutRenderer, fn([]any{body}))
	}
}
