package wire

import (
	"go.feluqa.numerimondes.com/schemas"
)

// ActionListKeys names the wire options containing action lists.
var ActionListKeys = []string{"headerActions", "rowActions", "bulkActions", "actions"}

// EditLists applies an edit to each mutable node list in traversal order.
func (n *RawNode) EditLists(fn func([]any) []any) {
	for _, key := range append(schemas.ChildListKeys(), ActionListKeys...) {
		if _, ok := n.Options[key]; ok {
			n.Options[key] = fn(AsList(n.Options[key]))
		}
	}
}

// EditChildren applies an edit to the content children.
func (n *RawNode) EditChildren(fn func([]any) []any) {
	n.Options["children"] = fn(AsList(n.Options["children"]))
}

// CloseGate removes the node from subsequent rendering and endpoint lookup.
func (n *RawNode) CloseGate() { n.gate.Set(false) }
