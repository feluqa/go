package testkit

import (
	"sort"
	"strings"

	panelpkg "go.feluqa.numerimondes.com/panel"
)

// entry is a wire node with the form and modal action it sits in.
type entry struct {
	node  Bag
	form  string
	modal string
}

func (e entry) name() string { s, _ := e.node["name"].(string); return s }

func (e entry) kind() string { s, _ := e.node["kind"].(string); return s }

func (e entry) options() Bag { b, _ := e.node["options"].(map[string]any); return b }

func (e entry) meta() Bag { b, _ := e.node["meta"].(map[string]any); return b }

// spec is an action node's spec: type, needs, body, query, form.
func (e entry) spec() Bag { b, _ := e.options()["spec"].(map[string]any); return b }

func (e entry) specType() string { s, _ := e.spec()["type"].(string); return s }

func (e entry) needs() []string {
	list, _ := e.spec()["needs"].([]any)
	out := make([]string, 0, len(list))
	for _, n := range list {
		if s, ok := n.(string); ok {
			out = append(out, s)
		}
	}

	return out
}

func isNode(v any) bool {
	m, ok := v.(map[string]any)
	if !ok {
		return false
	}
	_, kind := m["kind"].(string)
	_, options := m["options"]
	_, meta := m["meta"]

	return kind && (options || meta)
}

// nodes is every node under tree: what the client receives, after every when()
// and authorize() verdict.
func nodes(tree any, form, modal string) []entry {
	out := []entry{}
	switch v := tree.(type) {
	case map[string]any:
		inForm, inModal := form, modal
		if isNode(v) {
			e := entry{node: v, form: form, modal: modal}
			out = append(out, e)
			if e.kind() == "form" {
				inForm = e.name()
			}
			if e.kind() == "action" && e.specType() == "modal" {
				inModal = e.name()
			}
		}
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			out = append(out, nodes(v[k], inForm, inModal)...)
		}
	case []any:
		for _, child := range v {
			out = append(out, nodes(child, form, modal)...)
		}
	}

	return out
}

func ofKind(tree any, kind string) []entry {
	out := []entry{}
	for _, e := range nodes(tree, "", "") {
		if e.kind() == kind {
			out = append(out, e)
		}
	}

	return out
}

func named(tree any, kind, name string) []entry {
	out := []entry{}
	for _, e := range ofKind(tree, kind) {
		if e.name() == name {
			out = append(out, e)
		}
	}

	return out
}

// fields are field nodes inside a form; only those named name when given.
func fields(tree any, name string) []entry {
	out := []entry{}
	for _, e := range nodes(tree, "", "") {
		if e.form != "" && panelpkg.IsFieldKind(e.kind()) && e.name() != "" && (name == "" || e.name() == name) {
			out = append(out, e)
		}
	}

	return out
}

// bulkTable is the table whose bulk actions include the action, as the browser names it.
func bulkTable(tree any, action string) string {
	for _, e := range ofKind(tree, "table") {
		if len(named(e.options()["bulkActions"], "action", action)) > 0 {
			return e.name()
		}
	}

	return ""
}

func nameList(entries []entry) string {
	seen, names := map[string]bool{}, []string{}
	for _, e := range entries {
		if n := e.name(); n != "" && !seen[n] {
			seen[n] = true
			names = append(names, n)
		}
	}
	if len(names) == 0 {
		return "none"
	}

	return strings.Join(names, ", ")
}
