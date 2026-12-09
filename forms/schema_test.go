package forms

import (
	"encoding/json"
	"testing"
)

func TestSchemaUsesPanelFormNodeWireShape(t *testing.T) {
	got, err := json.Marshal(Schema{Kind: "form", Name: "login", Options: map[string]any{"name": "login", "children": []any{map[string]any{"kind": "email", "name": "email", "options": map[string]any{"required": true}, "meta": map[string]any{}}}}, Meta: map[string]any{}})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"kind":"form","options":{"children":[{"kind":"email","meta":{},"name":"email","options":{"required":true}}],"name":"login"},"meta":{},"name":"login"}`
	if string(got) != want {
		t.Fatalf("wire = %s, want %s", got, want)
	}
}

func TestDataString(t *testing.T) {
	d := Data{"email": "a@example.test", "bad": 42}
	if d.String("email") != "a@example.test" || d.String("bad") != "" || d.String("missing") != "" {
		t.Fatal("Data.String did not safely read a string field")
	}
}
