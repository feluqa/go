package forms

import (
	formspkg "go.feluqa.numerimondes.com/forms"
	"go.feluqa.numerimondes.com/panel/dsl/node"
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/panel/request"
	"go.feluqa.numerimondes.com/support/enum"
)

// RadioField is a fixed-option radio group.
type RadioField struct {
	FieldBase[*RadioField]
}

// Options is the fixed option list.
func (f *RadioField) Options(choices ...formspkg.Choice) *RadioField {
	return f.Set("options", formspkg.ChoicesWire(choices))
}

// Enum is E's cases as the option list.
func (f *RadioField) Enum[E enum.Enum[E]]() *RadioField {
	return f.Options(formspkg.EnumChoices[E]()...)
}

// Inline lays the options out horizontally.
func (f *RadioField) Inline(state ...bool) *RadioField { return f.Set("inline", node.Enabled(state)) }

// Boolean is the Yes/No shorthand ("1"/"0"); a no-op once Options is set.
func (f *RadioField) Boolean() *RadioField {
	if _, ok := f.Opts["options"]; ok {
		return f
	}

	return f.Options(formspkg.Opt("1", "Yes"), formspkg.Opt("0", "No"))
}

// Ternary is the Any/Yes/No filter of a boolean column; "Any" is the empty value.
func (f *RadioField) Ternary(labels ...string) *RadioField {
	if _, ok := f.Opts["options"]; ok {
		return f
	}
	names := []string{"Any", "Yes", "No"}
	copy(names, labels)
	return f.Options(formspkg.Opt("", names[0]), formspkg.Opt("1", names[1]), formspkg.Opt("0", names[2]))
}

// CheckboxListField is a checkbox per option; it submits the checked values.
type CheckboxListField struct {
	FieldBase[*CheckboxListField]
}

// Options is the fixed option list.
func (f *CheckboxListField) Options(choices ...formspkg.Choice) *CheckboxListField {
	return f.Set("options", formspkg.ChoicesWire(choices))
}

// Enum is E's cases as the option list.
func (f *CheckboxListField) Enum[E enum.Enum[E]]() *CheckboxListField {
	return f.Options(formspkg.EnumChoices[E]()...)
}

// ToggleButtonsField is segmented buttons, single or multiple.
type ToggleButtonsField struct {
	FieldBase[*ToggleButtonsField]
	formspkg.MultipleValues[*ToggleButtonsField]
}

// Options is the fixed option list.
func (f *ToggleButtonsField) Options(choices ...formspkg.Choice) *ToggleButtonsField {
	return f.Set("options", formspkg.ChoicesWire(choices))
}

// Enum is E's cases as the option list.
func (f *ToggleButtonsField) Enum[E enum.Enum[E]]() *ToggleButtonsField {
	return f.Options(formspkg.EnumChoices[E]()...)
}

// InFilterField is a filter-bar only multi-value WHERE IN.
type InFilterField struct {
	FieldBase[*InFilterField]
}

// Options is the fixed option list.
func (f *InFilterField) Options(choices ...formspkg.Choice) *InFilterField {
	return f.Set("options", formspkg.ChoicesWire(choices))
}

// Enum is E's cases as the option list.
func (f *InFilterField) Enum[E enum.Enum[E]]() *InFilterField {
	return f.Options(formspkg.EnumChoices[E]()...)
}

// CreateOption saves a creatable select's mini-form and returns the new choice.
type CreateOption func(ctx *request.Ctx, validated map[string]any) (formspkg.Choice, error)

// SelectField is a dropdown: static options, an async query, creatable.
type SelectField struct {
	FieldBase[*SelectField]
	Affixes[*SelectField]
	formspkg.DatabaseRules[*SelectField]
	formspkg.Dependencies[*SelectField]
	formspkg.MultipleValues[*SelectField]
	SearchFn     OptionsSearch
	limit        int
	CreateFn     CreateOption
	createFields []Field
}

// Options is the fixed option list.
func (f *SelectField) Options(choices ...formspkg.Choice) *SelectField {
	return f.Set("options", formspkg.ChoicesWire(choices))
}

// Enum is E's cases as the option list.
func (f *SelectField) Enum[E enum.Enum[E]]() *SelectField {
	return f.Options(formspkg.EnumChoices[E]()...)
}

// Searchable makes a filterable combobox; with Search the term reaches the closure.
func (f *SelectField) Searchable(state ...bool) *SelectField {
	return f.Set("searchable", node.Enabled(state))
}

// Creatable adds a "+ Create" mini-form; using saves it and returns the new choice.
func (f *SelectField) Creatable(fields []Field, using CreateOption) *SelectField {
	f.CreateFn = using
	f.createFields = fields
	f.Core.AnyValue = true

	return f
}

// SearchClosure is the async options search, nil when static.
func (f *SelectField) SearchClosure() OptionsSearch { return f.SearchFn }

// SearchLimitValue is the search cap.
func (f *SelectField) SearchLimitValue() int { return cmpOr(f.limit, defaultSearchLimit) }

// CreateClosure is the creatable save closure, nil when not creatable.
func (f *SelectField) CreateClosure() CreateOption { return f.CreateFn }

// CreateFields are the creatable mini-form's fields.
func (f *SelectField) CreateFields() []Field { return f.createFields }

// StaticOptions is the wire option list, nil for an async select.
func (f *SelectField) StaticOptions() []any {
	options, _ := f.Opts["options"].([]any)

	return options
}

// StringBag converts dependency strings into a general value map.
func StringBag(in map[string]string) map[string]any {
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}

	return out
}

// NewRadio creates a radio choice field.
func NewRadio(name string) *RadioField {
	f := &RadioField{}

	return build(f, &f.FieldBase, "radio", name)
}

// NewCheckboxList creates a choice list rendered as checkboxes.
func NewCheckboxList(name string) *CheckboxListField {
	f := &CheckboxListField{}

	return build(f, &f.FieldBase, "checkboxlist", name)
}

// NewToggleButtons creates a choice field rendered as buttons.
func NewToggleButtons(name string) *ToggleButtonsField {
	f := &ToggleButtonsField{}

	return build(f, &f.FieldBase, "togglebuttons", name, &f.MultipleValues)
}

// NewInFilter creates a table filter matching the selected choices.
func NewInFilter(name string) *InFilterField {
	f := &InFilterField{}

	return build(f, &f.FieldBase, "in", name)
}

// NewSelect creates a select choice field.
func NewSelect(name string) *SelectField {
	f := &SelectField{}
	build(f, &f.FieldBase, "select", name, &f.Affixes, &f.DatabaseRules, &f.Dependencies, &f.MultipleValues)
	f.beforeWire = func(ctx *request.Ctx) error {
		if f.CreateFn != nil {
			f.Opts["create"] = map[string]any{"fields": wire.IncludedList(ctx, f.createFields)}
		}

		return nil
	}

	return f
}
