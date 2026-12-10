package page

import formsview "go.feluqa.numerimondes.com/panel/dsl/forms"

import "go.feluqa.numerimondes.com/panel/dsl/wire"
import (
	"testing"
)

func TestReplaceFieldsReachesEveryDepth(t *testing.T) {
	s := NewPageBuilder(nil)
	nodes := []wire.Node{
		s.Text("title"),
		s.Section(s.Text("intro")),
		s.Tabs(s.Tab("Main").Children(s.Text("tabbed"))),
		s.Repeater("rows").Fields(
			s.Text("cell"),
			s.Repeater("nested").Fields(s.Section(s.Text("deep"))),
		),
	}
	replaced := map[string]bool{}
	out := formsview.ReplaceFields(nodes, func(f formsview.Field) formsview.Field {
		if _, ok := f.(*formsview.TextField); !ok {
			return f
		}
		replaced[f.FieldName()] = true

		return s.Select(f.FieldName())
	})
	for _, name := range []string{"title", "intro", "tabbed", "cell", "deep"} {
		if !replaced[name] {
			t.Fatalf("%s was not replaced: %v", name, replaced)
		}
	}
	fields := formsview.FieldsByKey(toAny(out), "")
	for _, key := range []string{"title", "intro", "tabbed", "rows.*.cell", "rows.*.nested.*.deep"} {
		if _, ok := fields[key].(*formsview.SelectField); !ok {
			t.Fatalf("%s is not the new field in the tree: %v", key, fields)
		}
	}
}

func toAny(nodes []wire.Node) []any {
	out := make([]any, len(nodes))
	for i, n := range nodes {
		out[i] = n
	}

	return out
}
