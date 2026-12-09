package tables

import (
	"reflect"
	"testing"

	"go.feluqa.numerimondes.com/data"
)

func TestFilterClauses(t *testing.T) {
	tests := []struct {
		name, kind string
		value      any
		want       []data.Clause
	}{
		{"substring", "text", "acme", []data.Clause{{Target: data.Target{Field: "name"}, Op: "contains", Value: "acme"}}},
		{"equality", "number", 4, []data.Clause{{Target: data.Target{Field: "name"}, Op: "=", Value: 4}}},
		{"membership", "tags", []any{"a", map[string]any{"x": 1}, "b"}, []data.Clause{{Target: data.Target{Field: "name"}, Op: "in", Value: []any{"a", "b"}}}},
		{"boolean", "boolean", "YES", []data.Clause{{Target: data.Target{Field: "name"}, Op: "=", Value: true}}},
		{"date range", "daterange", map[string]any{"from": "2026-01-01", "to": "2026-01-31"}, []data.Clause{{Target: data.Target{Field: "name"}, Op: ">=", Value: "2026-01-01"}, {Target: data.Target{Field: "name"}, Op: "dateLte", Value: "2026-01-31"}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := FilterClauses("name", test.kind, test.value)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("FilterClauses() = %#v, want %#v", got, test.want)
			}
		})
	}
}

func TestFilterValueShape(t *testing.T) {
	if got := FilterValueShape("text"); got != "string, matched as a substring" {
		t.Fatalf("FilterValueShape(text) = %q", got)
	}
	if got := FilterValueShape("daterange"); got == "" {
		t.Fatal("FilterValueShape(daterange) is empty")
	}
}
