package forms

import (
	"go.feluqa.numerimondes.com/panel/dsl/wire"

	"go.feluqa.numerimondes.com/schemas"
)

// EditLists applies an edit to each mutable node list in traversal order.
func (f *FormBuilder) EditLists(fn func([]any) []any) { f.Children = fn(f.Children) }

// EditChildren applies an edit to the content children.
func (f *FormBuilder) EditChildren(fn func([]any) []any) {
	f.Children = fn(f.Children)
}

// EditLists applies an edit to each mutable node list in traversal order.
func (c *FieldCore) EditLists(fn func([]any) []any) {
	for _, key := range schemas.ChildListKeys() {
		if _, ok := c.Opts[key]; ok {
			c.Opts[key] = fn(wire.AsList(c.Opts[key]))
		}
	}
}

// CloseGate removes the node from subsequent rendering and endpoint lookup.
func (c *FieldCore) CloseGate() { c.gate.Set(false) }
