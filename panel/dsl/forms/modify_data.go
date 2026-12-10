package forms

import (
	formspkg "go.feluqa.numerimondes.com/forms"

	"reflect"
	"slices"
)

// inputHolds reports a typed form whose input struct has a field named name.
func (f *FormBuilder) InputHolds(name string) bool {
	if f.InputType == nil || formspkg.Dereference(f.InputType).Kind() != reflect.Struct {
		return false
	}

	return slices.ContainsFunc(formspkg.StructFields(formspkg.Dereference(f.InputType)), func(sf formspkg.InputField) bool { return sf.Name == name })
}
