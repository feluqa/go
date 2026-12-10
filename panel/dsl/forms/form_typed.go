package forms

import (
	"fmt"
	actionspkg "go.feluqa.numerimondes.com/actions"
	formspkg "go.feluqa.numerimondes.com/forms"
	actionview "go.feluqa.numerimondes.com/panel/dsl/actions"
	"reflect"
	"slices"
)

// expectInput binds the form's input type; untyped maps bind nothing.
func (f *FormBuilder) ExpectInput(t reflect.Type) {
	if untypedInput(t) {
		return
	}
	if f.InputType != nil && f.InputType != t {
		panic(fmt.Sprintf("panel: form %q reads %s, not %s", f.name, f.InputType, t))
	}
	f.InputType = t
}

func untypedInput(t reflect.Type) bool {
	return t == reflect.TypeFor[map[string]any]() || t.Kind() == reflect.Interface
}

// Record is the initial data: a map, or a struct read by its JSON names (the
// input F itself, or the model being edited); explicit keys win over field defaults.
func (f *FormBuilder) Record[R any](record R) *FormBuilder {
	if m, ok := any(record).(map[string]any); ok {
		f.RecordValue = m

		return f
	}
	data, err := formspkg.RecordOf(record)
	if err != nil {
		panic(fmt.Sprintf("panel: form %q: Record: %v", f.name, err))
	}
	f.RecordValue = data

	return f
}

// OnSubmit runs after validation with the validated input as F: a map for
// untyped forms, else the form's input type (a value that does not fit answers
// 422 on its field). The handler returns effects or a actionspkg.Redirect.
func (f *FormBuilder) OnSubmit[F any](handler func(ctx *actionview.ActionCtx, in F) (actionspkg.Outcome, error)) *FormBuilder {
	f.ExpectInput(reflect.TypeFor[F]())
	f.Submit = func(ctx *actionview.ActionCtx) (actionspkg.Outcome, error) {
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
	return slices.DeleteFunc(TopLevelFields(f.Children), func(field Field) bool {
		return slices.Contains(f.Added, field.FieldName())
	})
}

// assertInput panics when the form's fields and its input type disagree.
func (f *FormBuilder) assertInput() {
	if f.InputType == nil || f.inputChecked {
		return
	}
	if err := formspkg.ValidateInput(typedPanelFieldList(f.ownFields()), f.InputType); err != nil {
		panic(fmt.Sprintf("panel: form %q: %v", f.name, err))
	}
	f.inputChecked = true
}

// panelInput adapts panel field builders to the lower-level typed validator.
type panelInput struct{ Field }

func (f panelInput) InputName() string { return f.FieldName() }

func (f panelInput) InputKind() string { return f.FieldKind() }

func (f panelInput) InputTranslatable() bool { return f.CoreState().IsTranslatable() }

func (f panelInput) InputValueType() reflect.Type { return f.CoreState().ValueType }

func (f panelInput) InputMultiple() bool { return f.CoreState().Opts["multiple"] == true }

func (f panelInput) InputChildren() []formspkg.TypedField {
	return typedPanelFields(f.CoreState().ChildFields())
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
