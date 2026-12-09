package panel

import (
	"encoding"
	"encoding/json"
	"fmt"
	actionspkg "go.feluqa.numerimondes.com/actions"
	formspkg "go.feluqa.numerimondes.com/forms"
	"reflect"
	"slices"
	"time"
)

/* Typed form input: S.FormFor[F] and OnSubmit(func(ctx, in F)). The form's
fields are checked against F when the page is built (a name, a type or a
repeater's rows that don't match panic), and the validated data is decoded
into F on submit (see decode.go). */

// FormFor is a form whose input is F: its fields are checked against F, OnSubmit gets one.
func (s *S) FormFor[F any](name string, children ...Node) *FormBuilder {
	f := s.Form(name, children...)
	f.expectInput(reflect.TypeFor[F]())

	return f
}

// expectInput binds the form's input type; untyped maps bind nothing.
func (f *FormBuilder) expectInput(t reflect.Type) {
	if untypedInput(t) {
		return
	}
	if f.inputType != nil && f.inputType != t {
		panic(fmt.Sprintf("panel: form %q reads %s, not %s", f.name, f.inputType, t))
	}
	f.inputType = t
}

func untypedInput(t reflect.Type) bool {
	return t == reflect.TypeFor[map[string]any]() || t.Kind() == reflect.Interface
}

// Record is the initial data: a map, or a struct read by its JSON names (the
// input F itself, or the model being edited); explicit keys win over field defaults.
func (f *FormBuilder) Record[R any](record R) *FormBuilder {
	if m, ok := any(record).(map[string]any); ok {
		f.record = m

		return f
	}
	data, err := formspkg.RecordOf(record)
	if err != nil {
		panic(fmt.Sprintf("panel: form %q: Record: %v", f.name, err))
	}
	f.record = data

	return f
}

// OnSubmit runs after validation with the validated input as F: a map for
// untyped forms, else the form's input type (a value that does not fit answers
// 422 on its field). The handler returns effects or a actionspkg.Redirect.
func (f *FormBuilder) OnSubmit[F any](handler func(ctx *ActionCtx, in F) (actionspkg.Outcome, error)) *FormBuilder {
	f.expectInput(reflect.TypeFor[F]())
	f.submit = func(ctx *ActionCtx) (actionspkg.Outcome, error) {
		in, err := formspkg.DecodeData[F](ctx.Ctx, ctx.Form)
		if err != nil {
			return nil, err
		}

		return handler(ctx, in)
	}

	return f
}

// ownFields are the form's top-level fields less those a page edit added.
func (f *FormBuilder) ownFields() []Field {
	return slices.DeleteFunc(topLevelFields(f.children), func(field Field) bool {
		return slices.Contains(f.added, field.FieldName())
	})
}

// assertInput panics when the form's fields and its input type disagree.
func (f *FormBuilder) assertInput() {
	if f.inputType == nil || f.inputChecked {
		return
	}
	if err := checkInput(f.ownFields(), f.inputType, ""); err != nil {
		panic(fmt.Sprintf("panel: form %q: %v", f.name, err))
	}
	f.inputChecked = true
}

// checkInput matches fields to the struct t both ways: every field has a
// struct field of a type its values decode into, and every struct field
// (but json:"-") is a field.
func checkInput(fields []Field, t reflect.Type, path string) error {
	t = deref(t)
	if t.Kind() == reflect.Map || t.Kind() == reflect.Interface {
		return nil
	}
	if t.Kind() != reflect.Struct {
		return fmt.Errorf("%s: input is %s; a form's input is a struct or a map", orRoot(path), t)
	}
	byName := map[string]formspkg.InputField{}
	for _, sf := range formspkg.StructFields(t) {
		byName[sf.Name] = sf
	}
	seen := []string{}
	for _, field := range fields {
		name := field.FieldName()
		sf, ok := byName[name]
		if !ok {
			return fmt.Errorf("field %q has no %s field with json name %q", formspkg.Join(path, name), t, name)
		}
		seen = append(seen, name)
		if err := checkField(field, sf.Type, formspkg.Join(path, name)); err != nil {
			return err
		}
	}
	for name := range byName {
		if !slices.Contains(seen, name) {
			return fmt.Errorf("%s.%s (json %q) matches no form field; tag it json:\"-\" if it isn't input", t, name, formspkg.Join(path, name))
		}
	}

	return nil
}

func orRoot(path string) string {
	if path == "" {
		return "the form"
	}

	return path
}

func deref(t reflect.Type) reflect.Type {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	return t
}

// checkField: a translatable field is a map per locale of its value; a
// multiple one a list of it; a repeater a list of rows matching its fields.
func checkField(field Field, t reflect.Type, path string) error {
	core := field.core()
	t = deref(t)
	if t.Kind() == reflect.Interface {
		return nil
	}
	if core.IsTranslatable() {
		if t.Kind() != reflect.Map || t.Key().Kind() != reflect.String {
			return fmt.Errorf("field %q is translatable, so its input is a map of locale to value, not %s", path, t)
		}
		t = deref(t.Elem())
	}
	if core.valueType != nil {
		if t != core.valueType {
			return fmt.Errorf("field %q declares %s, but the input field is %s", path, core.valueType, t)
		}

		return nil
	}
	kind := field.FieldKind()
	if kind == "repeater" {
		if t.Kind() != reflect.Slice {
			return fmt.Errorf("repeater %q is a list of rows, not %s", path, t)
		}

		return checkInput(fieldList(core.childFields()), t.Elem(), path+".*")
	}
	if listKinds[kind] || core.opts["multiple"] == true {
		if t.Kind() != reflect.Slice {
			return fmt.Errorf("field %q holds several values, so its input is a slice, not %s", path, t)
		}
		t = deref(t.Elem())
	}
	accepts, known := kindAccepts[kind]
	if !known || accepts(t) {
		return nil
	}

	return fmt.Errorf("field %q of kind %s can't decode into %s", path, kind, t)
}

func fieldList(values []any) []Field {
	out := []Field{}
	for _, v := range values {
		if f, ok := v.(Field); ok {
			out = append(out, f)
		}
	}

	return out
}

// listKinds always submit a list.
var listKinds = map[string]bool{"checkboxlist": true, "tags": true, "in": true}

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

// kindAccepts is the Go types each built-in kind decodes into; a custom kind
// is unchecked unless it declares its type with Accepts.
var kindAccepts = map[string]func(reflect.Type) bool{
	"text": acceptsText, "textarea": acceptsText, "password": acceptsText, "otp": acceptsText,
	"slug": acceptsText, "colorpicker": acceptsText,
	"richtext":      func(t reflect.Type) bool { return acceptsText(t) || acceptsJSON(t) },
	"number":        acceptsNumber,
	"slider":        acceptsNumber,
	"boolean":       func(t reflect.Type) bool { return t.Kind() == reflect.Bool },
	"checkbox":      func(t reflect.Type) bool { return t.Kind() == reflect.Bool },
	"date":          func(t reflect.Type) bool { return t == reflect.TypeFor[time.Time]() || acceptsText(t) },
	"datetime":      func(t reflect.Type) bool { return t == reflect.TypeFor[time.Time]() || acceptsText(t) },
	"time":          func(t reflect.Type) bool { return t == reflect.TypeFor[time.Time]() || acceptsText(t) },
	"select":        acceptsKey,
	"radio":         func(t reflect.Type) bool { return acceptsKey(t) || t.Kind() == reflect.Bool },
	"togglebuttons": func(t reflect.Type) bool { return acceptsKey(t) || t.Kind() == reflect.Bool },
	"relation":      acceptsKey,
	"checkboxlist":  acceptsKey,
	"tags":          acceptsKey,
	"in":            acceptsKey,
	"upload":        acceptsText,
	"media":         acceptsKey,
	"keyvalue":      acceptsJSON,
	"daterange":     acceptsJSON,
}

// Accepts declares the Go type a field's value decodes into, for custom kinds
// and fields with their own format: typed forms check their input against it.
func (f *FieldBase[F]) Accepts[V any]() F {
	f.valueType = reflect.TypeFor[V]()

	return f.self
}
