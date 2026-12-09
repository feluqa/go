package schemas

import (
	"reflect"
	"testing"
)

func TestConditionProvidesWireValueWithoutPanelContext(t *testing.T) {
	condition := CondAll(CondEq("kind", "person"), CondEmpty("company"))
	want := map[string]any{"op": "all", "conds": []any{
		map[string]any{"op": "eq", "field": "kind", "value": "person"},
		map[string]any{"op": "empty", "field": "company"},
	}}
	if got := condition.SchemaValue(); !reflect.DeepEqual(got, want) {
		t.Fatalf("SchemaValue() = %#v, want %#v", got, want)
	}
}
