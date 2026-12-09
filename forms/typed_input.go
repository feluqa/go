package forms

import (
	"encoding"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"time"
)

// TypedField describes the parts of a serialized field needed to verify a
// typed form. Implementations may keep their builder and request context local.
type TypedField interface {
	InputName() string
	InputKind() string
	InputTranslatable() bool
	InputValueType() reflect.Type
	InputMultiple() bool
	InputChildren() []TypedField
}

// ValidateInput verifies the correspondence between a field tree and a Go
// input struct. Map and interface inputs remain intentionally untyped.
func ValidateInput(fields []TypedField, t reflect.Type) error {
	return checkTypedInput(fields, t, "")
}

func checkTypedInput(fields []TypedField, t reflect.Type, path string) error {
	t = Dereference(t)
	if t.Kind() == reflect.Map || t.Kind() == reflect.Interface {
		return nil
	}
	if t.Kind() != reflect.Struct {
		return fmt.Errorf("%s: input is %s; a form's input is a struct or a map", rootPath(path), t)
	}
	byName := map[string]InputField{}
	for _, field := range StructFields(t) {
		byName[field.Name] = field
	}
	seen := []string{}
	for _, field := range fields {
		name := field.InputName()
		sf, ok := byName[name]
		if !ok {
			return fmt.Errorf("field %q has no %s field with json name %q", Join(path, name), t, name)
		}
		seen = append(seen, name)
		if err := checkTypedField(field, sf.Type, Join(path, name)); err != nil {
			return err
		}
	}
	for name := range byName {
		if !slices.Contains(seen, name) {
			return fmt.Errorf("%s.%s (json %q) matches no form field; tag it json:\"-\" if it isn't input", t, name, Join(path, name))
		}
	}
	return nil
}

func checkTypedField(field TypedField, t reflect.Type, path string) error {
	t = Dereference(t)
	if t.Kind() == reflect.Interface {
		return nil
	}
	if field.InputTranslatable() {
		if t.Kind() != reflect.Map || t.Key().Kind() != reflect.String {
			return fmt.Errorf("field %q is translatable, so its input is a map of locale to value, not %s", path, t)
		}
		t = Dereference(t.Elem())
	}
	if declared := field.InputValueType(); declared != nil {
		if t != declared {
			return fmt.Errorf("field %q declares %s, but the input field is %s", path, declared, t)
		}
		return nil
	}
	kind := field.InputKind()
	if kind == "repeater" {
		if t.Kind() != reflect.Slice {
			return fmt.Errorf("repeater %q is a list of rows, not %s", path, t)
		}
		return checkTypedInput(field.InputChildren(), t.Elem(), path+".*")
	}
	if alwaysMultiple[kind] || field.InputMultiple() {
		if t.Kind() != reflect.Slice {
			return fmt.Errorf("field %q holds several values, so its input is a slice, not %s", path, t)
		}
		t = Dereference(t.Elem())
	}
	accepts, known := kindAccepts[kind]
	if !known || accepts(t) {
		return nil
	}
	return fmt.Errorf("field %q of kind %s can't decode into %s", path, kind, t)
}

func rootPath(path string) string {
	if path == "" {
		return "the form"
	}
	return path
}

// Dereference returns the type reached by repeatedly following pointer types.
func Dereference(t reflect.Type) reflect.Type {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t
}

var alwaysMultiple = map[string]bool{"checkboxlist": true, "tags": true, "in": true}

func acceptsText(t reflect.Type) bool {
	return t.Kind() == reflect.String || reflect.PointerTo(t).Implements(reflect.TypeFor[encoding.TextUnmarshaler]())
}
func acceptsNumber(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	}
	return false
}
func acceptsKey(t reflect.Type) bool {
	return acceptsText(t) || (acceptsNumber(t) && t.Kind() != reflect.Float32 && t.Kind() != reflect.Float64)
}
func acceptsJSON(t reflect.Type) bool {
	return t.Kind() == reflect.Map || t.Kind() == reflect.Struct || t.Kind() == reflect.Slice ||
		reflect.PointerTo(t).Implements(reflect.TypeFor[json.Unmarshaler]())
}

var kindAccepts = map[string]func(reflect.Type) bool{
	"text": acceptsText, "textarea": acceptsText, "password": acceptsText, "otp": acceptsText,
	"slug": acceptsText, "colorpicker": acceptsText,
	"richtext": func(t reflect.Type) bool { return acceptsText(t) || acceptsJSON(t) },
	"number":   acceptsNumber, "slider": acceptsNumber,
	"boolean":       func(t reflect.Type) bool { return t.Kind() == reflect.Bool },
	"checkbox":      func(t reflect.Type) bool { return t.Kind() == reflect.Bool },
	"date":          func(t reflect.Type) bool { return t == reflect.TypeFor[time.Time]() || acceptsText(t) },
	"datetime":      func(t reflect.Type) bool { return t == reflect.TypeFor[time.Time]() || acceptsText(t) },
	"time":          func(t reflect.Type) bool { return t == reflect.TypeFor[time.Time]() || acceptsText(t) },
	"select":        acceptsKey,
	"radio":         func(t reflect.Type) bool { return acceptsKey(t) || t.Kind() == reflect.Bool },
	"togglebuttons": func(t reflect.Type) bool { return acceptsKey(t) || t.Kind() == reflect.Bool },
	"relation":      acceptsKey, "checkboxlist": acceptsKey, "tags": acceptsKey, "in": acceptsKey,
	"upload": acceptsText, "media": acceptsKey, "keyvalue": acceptsJSON, "daterange": acceptsJSON,
}
