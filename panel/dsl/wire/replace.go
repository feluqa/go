package wire

import (
	"go.feluqa.numerimondes.com/panel/dsl/node"
	"go.feluqa.numerimondes.com/schemas"
)

// ReplaceChildren replaces each content child in place.
func (n *RawNode) ReplaceChildren(fn func(any) any) {
	for _, key := range schemas.ChildListKeys() {
		if _, ok := n.Options[key]; !ok {
			continue
		}
		list := AsList(n.Options[key])
		node.ReplaceList(list, fn)
		n.Options[key] = list
	}
	for _, key := range ChildKeys {
		if child, ok := n.Options[key]; ok && child != nil {
			n.Options[key] = fn(child)
		}
	}
}
