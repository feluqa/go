package panel

import (
	"fmt"
	actionspkg "go.feluqa.numerimondes.com/actions"
	formspkg "go.feluqa.numerimondes.com/forms"
	"reflect"
	"slices"
)

/* Typed form input: PageBuilder.FormFor[F] and OnSubmit(func(ctx, in F)). The form's
fields are checked against F when the page is built (a name, a type or a
repeater's rows that don't match panic), and the validated data is decoded
into F on submit (see decode.go). */

// FormFor is a form whose input is F: its fields are checked against F, OnSubmit gets one.
func (s *PageBuilder) FormFor[F any](name string, children ...Node) *FormBuilder {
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
	if err := formspkg.ValidateInput(typedPanelFieldList(f.ownFields()), f.inputType); err != nil {
		panic(fmt.Sprintf("panel: form %q: %v", f.name, err))
	}
	f.inputChecked = true
}

// panelInput adapts panel field builders to the lower-level typed validator.
type panelInput struct{ Field }

func (f panelInput) InputName() string            { return f.FieldName() }
func (f panelInput) InputKind() string            { return f.FieldKind() }
func (f panelInput) InputTranslatable() bool      { return f.core().IsTranslatable() }
func (f panelInput) InputValueType() reflect.Type { return f.core().ValueType }
func (f panelInput) InputMultiple() bool          { return f.core().Opts["multiple"] == true }
func (f panelInput) InputChildren() []formspkg.TypedField {
	return typedPanelFields(f.core().ChildFields())
}

func typedPanelFieldList(fields []Field) []formspkg.TypedField {
	out := make([]formspkg.TypedField, 0, len(fields))
	for _, field := range fields {
		out = append(out, panelInput{Field: field})
	}
	return out
}

func typedPanelFields(values []any) []formspkg.TypedField {
	out := []formspkg.TypedField{}
	for _, value := range values {
		if field, ok := value.(Field); ok {
			out = append(out, panelInput{Field: field})
		}
	}
	return out
}

// Accepts declares the Go type a field's value decodes into, for custom kinds
// and fields with their own format: typed forms check their input against it.
func (f *FieldBase[F]) Accepts[V any]() F {
	f.ValueType = reflect.TypeFor[V]()

	return f.Self()
}
