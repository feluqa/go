package wire

import "go.feluqa.numerimondes.com/schemas"

// ChildList returns the raw node content for traversal.
func (n *RawNode) ChildList() []any { return NodeChildren(n.Options, false) }

// NodeChildren collects raw options children and optional actions.
func NodeChildren(options map[string]any, withActions bool) []any {
	keys := schemas.ChildListKeys()
	if withActions {
		keys = append(schemas.ChildListKeys(), ActionListKeys...)
	}
	out := []any{}
	for _, key := range keys {
		out = append(out, IncludedList(nil, options[key])...)
	}
	for _, key := range ChildKeys {
		if child, ok := options[key]; ok && child != nil {
			out = append(out, child)
		}
	}
	for _, tab := range AsList(options["tabs"]) {
		if m, ok := tab.(map[string]any); ok && m["body"] != nil {
			out = append(out, m["body"])
		}
	}

	return out
}
