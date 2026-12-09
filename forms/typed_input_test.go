package forms

import (
	"reflect"
	"strings"
	"testing"
)

type typedFieldFixture struct {
	name, kind             string
	translatable, multiple bool
	valueType              reflect.Type
	children               []TypedField
}

func (f typedFieldFixture) InputName() string            { return f.name }
func (f typedFieldFixture) InputKind() string            { return f.kind }
func (f typedFieldFixture) InputTranslatable() bool      { return f.translatable }
func (f typedFieldFixture) InputValueType() reflect.Type { return f.valueType }
func (f typedFieldFixture) InputMultiple() bool          { return f.multiple }
func (f typedFieldFixture) InputChildren() []TypedField  { return f.children }

func TestValidateInputChecksNamesAndKinds(t *testing.T) {
	type input struct {
		Title  string `json:"title"`
		Active bool   `json:"active"`
	}
	fields := []TypedField{
		typedFieldFixture{name: "title", kind: "text"},
		typedFieldFixture{name: "active", kind: "checkbox"},
	}
	if err := ValidateInput(fields, reflect.TypeFor[input]()); err != nil {
		t.Fatal(err)
	}
	if err := ValidateInput(fields[:1], reflect.TypeFor[input]()); err == nil || !strings.Contains(err.Error(), "matches no form field") {
		t.Fatalf("expected missing-field error, got %v", err)
	}
}

func TestValidateInputChecksRepeaterRows(t *testing.T) {
	type row struct {
		Name string `json:"name"`
	}
	type input struct {
		Rows []row `json:"rows"`
	}
	fields := []TypedField{typedFieldFixture{name: "rows", kind: "repeater", children: []TypedField{typedFieldFixture{name: "name", kind: "text"}}}}
	if err := ValidateInput(fields, reflect.TypeFor[input]()); err != nil {
		t.Fatal(err)
	}
}
