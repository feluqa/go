package admin_test

import (
	"testing"

	"go.feluqa.numerimondes.com/panels/admin"
)

func TestReplaceFieldsReachesEveryDepth(t *testing.T) {
	s := admin.NewS(nil)
	nodes := []admin.Node{
		s.Text("title"),
		s.Section(s.Text("intro")),
		s.Tabs(s.Tab("Main").Children(s.Text("tabbed"))),
		s.Repeater("rows").Fields(
			s.Text("cell"),
			s.Repeater("nested").Fields(s.Section(s.Text("deep"))),
		),
	}
	replaced := map[string]bool{}
	out := admin.ReplaceFields(nodes, func(f admin.Field) admin.Field {
		if _, ok := f.(*admin.TextField); !ok {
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
	fields := admin.FieldsByKey(toAny(out), "")
	for _, key := range []string{"title", "intro", "tabbed", "rows.*.cell", "rows.*.nested.*.deep"} {
		if _, ok := fields[key].(*admin.SelectField); !ok {
			t.Fatalf("%s is not the new field in the tree: %v", key, fields)
		}
	}
}

func toAny(nodes []admin.Node) []any {
	out := make([]any, len(nodes))
	for i, n := range nodes {
		out[i] = n
	}

	return out
}
