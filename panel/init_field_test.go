package panel_test

import (
	"encoding/json"
	"strings"
	"testing"

	panelpkg "go.feluqa.numerimondes.com/panel"
)

// picker is a field kind of another package, on the exported FieldBase.
type picker struct{ panelpkg.FieldBase[*picker] }

func newPicker(name string) *picker {
	p := &picker{}

	return panelpkg.InitField(p, &p.FieldBase, "picker", name)
}

func (p *picker) Single() *picker { return p.Set("single", true) }

// A kind built with InitField chains its own and the shared setters in any
// order and serializes like a built-in field.
func TestInitFieldBuildsAFieldKindOfAnotherPackage(t *testing.T) {
	var f panelpkg.Field = newPicker("author").Label("Author").Single().Required()
	if f.FieldKind() != "picker" || f.FieldName() != "author" {
		t.Fatalf("kind %q, name %q", f.FieldKind(), f.FieldName())
	}
	wire, err := f.Wire(&panelpkg.Ctx{Locale: "en"})
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(wire)
	for _, want := range []string{`"kind":"picker"`, `"label":"Author"`, `"single":true`, `"required":true`} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("%s lacks %s", raw, want)
		}
	}
}
