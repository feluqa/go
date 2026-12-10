package forms

import (
	"go.feluqa.numerimondes.com/panel/dsl/wire"
)

// parent is a builder with child nodes: layouts, tabs, container fields.
type parent interface {
	ChildList() []any
}

// actionParent is a builder whose actions (and their modal bodies) contain nested nodes.
type actionParent interface {
	ActionChildren() []any
}

// embedParent is a richtext whose embeds contain fields of their own.
type embedParent interface {
	embedFields() []any
}

// children is the tree's one traversal: the included child nodes of a builder.
func Children(value any) []any {
	switch v := value.(type) {
	case Field:
		return wire.IncludedList(nil, v.CoreState().ChildFields())
	case parent:
		return wire.IncludedList(nil, v.ChildList())
	case *wire.RawNode:
		return wire.NodeChildren(v.Options, false)
	}

	return nil
}

// actionSearchChildren widens children to action lists and modal bodies.
func ActionSearchChildren(value any) []any {
	out := Children(value)
	switch v := value.(type) {
	case actionParent:
		out = append(out, wire.IncludedList(nil, v.ActionChildren())...)
	case *wire.RawNode:
		out = wire.NodeChildren(v.Options, true)
	}

	return out
}

// find is the first node (root included, embed fields too) the predicate accepts.
func Find(root any, matches func(any) bool) any {
	if !wire.Includes(nil, root) {
		return nil
	}
	if matches(root) {
		return root
	}
	next := Children(root)
	if e, ok := root.(embedParent); ok {
		next = append(next, e.embedFields()...)
	}
	for _, child := range next {
		if found := Find(child, matches); found != nil {
			return found
		}
	}

	return nil
}

// findIn is find over a list of roots.
func FindIn(roots []any, matches func(any) bool) any {
	for _, root := range roots {
		if found := Find(root, matches); found != nil {
			return found
		}
	}

	return nil
}

// collect is every node (root included) the predicate accepts.
func collect(root any, matches func(any) bool) []any {
	if !wire.Includes(nil, root) {
		return nil
	}
	out := []any{}
	if matches(root) {
		out = append(out, root)
	}
	for _, child := range Children(root) {
		out = append(out, collect(child, matches)...)
	}

	return out
}

// collectAll is collect over a list of roots.
func collectAll(roots []any, matches func(any) bool) []any {
	out := []any{}
	for _, root := range roots {
		out = append(out, collect(root, matches)...)
	}

	return out
}

// collectFields is every included field below the roots, containers included.
func collectFields(roots []any) []Field {
	out := []Field{}
	for _, found := range collectAll(roots, isField) {
		out = append(out, found.(Field))
	}

	return out
}

func isField(value any) bool {
	_, ok := value.(Field)

	return ok
}

// findPath is the field at a dotted path of field names (items.product: the
// product field of the items repeater), layouts walked through: a field not
// on the path is not descended into, so a same-named field of another
// container never answers.
func FindPath(root any, path []string, matches func(any) bool) any {
	if !wire.Includes(nil, root) {
		return nil
	}
	if f, ok := root.(Field); ok {
		if f.FieldName() != path[0] {
			return nil
		}
		if len(path) == 1 {
			if matches(root) {
				return root
			}

			return nil
		}
		path = path[1:]
	}
	for _, child := range Children(root) {
		if found := FindPath(child, path, matches); found != nil {
			return found
		}
	}

	return nil
}
