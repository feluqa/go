package forms

import (
	"go.feluqa.numerimondes.com/panel/dsl/node"
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/schemas"
)

// childReplacer is a builder whose children can be swapped in place.
type childReplacer interface {
	ReplaceChildren(fn func(any) any)
}

// ReplaceFields is nodes with each field replaced by fn(field), at any
// depth; containers are changed in place. fn sees a container field after its
// children were replaced.
func ReplaceFields[N any](nodes []N, fn func(Field) Field) []N {
	out := make([]N, len(nodes))
	for i, n := range nodes {
		replaced, ok := replaceNode(n, fn).(N)
		if !ok {
			replaced = n
		}
		out[i] = replaced
	}

	return out
}

func replaceNode(node any, fn func(Field) Field) any {
	if r, ok := node.(childReplacer); ok {
		r.ReplaceChildren(func(child any) any { return replaceNode(child, fn) })
	}
	if f, ok := node.(Field); ok {
		if next := fn(f); next != nil {
			return next
		}
	}

	return node
}

// ReplaceChildren replaces each content child in place.
func (c *FieldCore) ReplaceChildren(fn func(any) any) {
	for _, key := range schemas.ChildListKeys() {
		if _, ok := c.Opts[key]; !ok {
			continue
		}
		list := wire.AsList(c.Opts[key])
		node.ReplaceList(list, fn)
		c.Opts[key] = list
	}
}

// ReplaceChildren replaces each content child in place.
func (f *FormBuilder) ReplaceChildren(fn func(any) any) { node.ReplaceList(f.Children, fn) }
