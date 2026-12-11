package actions

import (
	"feluqa.com/panel/dsl/layout"
	"feluqa.com/panel/dsl/wire"
)

// EditLists applies an edit to each mutable node list in traversal order.
func (a *ActionBuilder) EditLists(fn func([]any) []any) {
	if body := a.ModalBody(); body != nil {
		a.spec["body"] = layout.OneNode(wire.LayoutRenderer, fn([]any{body}))
	}
}
