package schemas

import (
	"reflect"
	"testing"
)

func TestTabSchemaValueOmitsUnsetOptions(t *testing.T) {
	badge := "3"
	tab := Tab{Name: "main", Label: "Main", Body: "body", Icon: map[string]any{"name": "star"}, Badge: &badge, Active: true}
	want := map[string]any{
		"name": "main", "label": "Main", "body": "body",
		"icon": map[string]any{"name": "star"}, "badge": "3", "active": true,
	}
	if got := tab.SchemaValue(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Tab.SchemaValue() = %#v, want %#v", got, want)
	}
	if got := (Tab{Label: "Fallback", Body: "body"}).SchemaValue(); !reflect.DeepEqual(got, map[string]any{"label": "Fallback", "body": "body"}) {
		t.Fatalf("unset tab options were serialized: %#v", got)
	}
}
