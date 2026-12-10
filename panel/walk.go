package panel

import "go.feluqa.numerimondes.com/schemas"

// parent is a builder with child nodes: layouts, tabs, container fields.
type parent interface {
	ChildList() []any
}

// actionParent is a builder whose actions (and their modal bodies) contain nested nodes.
type actionParent interface {
	actionChildren() []any
}

// embedParent is a richtext whose embeds contain fields of their own.
type embedParent interface {
	embedFields() []any
}

var actionListKeys = []string{"headerActions", "rowActions", "bulkActions", "actions"}

// children is the tree's one traversal: the included child nodes of a builder.
func children(value any) []any {
	switch v := value.(type) {
	case Field:
		return includedList(nil, v.core().ChildFields())
	case parent:
		return includedList(nil, v.ChildList())
	case *RawNode:
		return nodeChildren(v.Options, false)
	}

	return nil
}

// actionSearchChildren widens children to action lists and modal bodies.
func actionSearchChildren(value any) []any {
	out := children(value)
	switch v := value.(type) {
	case actionParent:
		out = append(out, includedList(nil, v.actionChildren())...)
	case *RawNode:
		out = nodeChildren(v.Options, true)
	}

	return out
}

func nodeChildren(options map[string]any, withActions bool) []any {
	keys := schemas.ChildListKeys()
	if withActions {
		keys = append(schemas.ChildListKeys(), actionListKeys...)
	}
	out := []any{}
	for _, key := range keys {
		out = append(out, includedList(nil, options[key])...)
	}
	for _, key := range childKeys {
		if child, ok := options[key]; ok && child != nil {
			out = append(out, child)
		}
	}
	for _, tab := range asList(options["tabs"]) {
		if m, ok := tab.(map[string]any); ok && m["body"] != nil {
			out = append(out, m["body"])
		}
	}

	return out
}

// find is the first node (root included, embed fields too) the predicate accepts.
func find(root any, matches func(any) bool) any {
	if !includes(nil, root) {
		return nil
	}
	if matches(root) {
		return root
	}
	next := children(root)
	if e, ok := root.(embedParent); ok {
		next = append(next, e.embedFields()...)
	}
	for _, child := range next {
		if found := find(child, matches); found != nil {
			return found
		}
	}

	return nil
}

// findIn is find over a list of roots.
func findIn(roots []any, matches func(any) bool) any {
	for _, root := range roots {
		if found := find(root, matches); found != nil {
			return found
		}
	}

	return nil
}

// collect is every node (root included) the predicate accepts.
func collect(root any, matches func(any) bool) []any {
	if !includes(nil, root) {
		return nil
	}
	out := []any{}
	if matches(root) {
		out = append(out, root)
	}
	for _, child := range children(root) {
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
func findPath(root any, path []string, matches func(any) bool) any {
	if !includes(nil, root) {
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
	for _, child := range children(root) {
		if found := findPath(child, path, matches); found != nil {
			return found
		}
	}

	return nil
}
