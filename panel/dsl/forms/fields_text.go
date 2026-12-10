package forms

import (
	"fmt"
	"go.feluqa.numerimondes.com/forms"
	"go.feluqa.numerimondes.com/panel/dsl/node"
	"go.feluqa.numerimondes.com/panel/request"
	supportformat "go.feluqa.numerimondes.com/support/format"
	"slices"
	"strconv"
	"strings"
)

// LocalePlaceholder is one placeholder per content locale ({"en": "Title", "uk": "Назва"}).
type LocalePlaceholder map[string]string

func placeholderValue(text any) any {
	switch v := text.(type) {
	case string:
		return v
	case LocalePlaceholder:
		return map[string]string(v)
	case map[string]string:
		return v
	}
	panic("panel: a placeholder is a string or a LocalePlaceholder")
}

// TextField is a single-line text input.
type TextField struct {
	FieldBase[*TextField]
	Affixes[*TextField]
	forms.DatabaseRules[*TextField]
	forms.Keyboard[*TextField]
	forms.StringRules[*TextField]
}

// Mask is a fixed input mask: 9 digit, a letter, * alphanumeric, anything else literal.
func (f *TextField) Mask(pattern string) *TextField { return f.Set("mask", pattern) }

// Placeholder is the empty-input hint: a string, or a LocalePlaceholder on a translatable field.
func (f *TextField) Placeholder(text any) *TextField {
	return f.Set("placeholder", placeholderValue(text))
}

// TextareaField is a multi-line text input.
type TextareaField struct {
	FieldBase[*TextareaField]
	forms.StringRules[*TextareaField]
}

// Placeholder is the empty-input hint: a string or a LocalePlaceholder.
func (f *TextareaField) Placeholder(text any) *TextareaField {
	return f.Set("placeholder", placeholderValue(text))
}

// PasswordField is a masked password input.
type PasswordField struct {
	FieldBase[*PasswordField]
	forms.StringRules[*PasswordField]
	secret, clearable bool
	previewFn         func(value string) string
	stored            any
}

// Secret keeps a stored value out of the browser: the form shows whether one is set,
// and a field left alone is absent from the submitted data.
func (f *PasswordField) Secret(state ...bool) *PasswordField {
	f.secret = node.Enabled(state)

	return f
}

// Clearable adds a Clear button to a secret field; clearing submits null. Implies Secret.
func (f *PasswordField) Clearable(state ...bool) *PasswordField {
	f.clearable = node.Enabled(state)
	if f.clearable {
		f.secret = true
	}

	return f
}

// Preview is a text shown beside the "Set" badge; only its result reaches the browser. Implies Secret.
func (f *PasswordField) Preview(fn func(value string) string) *PasswordField {
	f.previewFn = fn
	f.secret = true

	return f
}

// IsSecret reports Secret.
func (f *PasswordField) IsSecret() bool { return f.secret }

// IsClearable reports a secret field with a Clear button; a required secret never is.
func (f *PasswordField) IsClearable() bool {
	return f.secret && f.clearable && !slices.Contains(f.RuleList(), "required")
}

// HasStoredValue reports whether the seeded record holds a value for this field.
func (f *PasswordField) HasStoredValue() bool { return !forms.IsBlank(f.stored) }

// seedStored receives the record's raw value before the form strips it.
func (f *PasswordField) seedStored(value any) { f.stored = value }

func (f *PasswordField) secretRules(rules []string) []string {
	if !f.secret {
		return rules
	}
	marker := []string{"nullable"}
	if f.HasStoredValue() {
		marker = []string{"sometimes", "nullable"}
	}
	out := marker
	for _, rule := range rules {
		if !slices.Contains(out, rule) {
			out = append(out, rule)
		}
	}

	return out
}

func (f *PasswordField) secretState() map[string]any {
	state := map[string]any{"filled": f.HasStoredValue()}
	if f.IsClearable() {
		state["clearable"] = true
	}
	stored := f.stored
	switch v := stored.(type) {
	case int, int64, float64:
		stored = supportformat.ToString(v)
	}
	if text, ok := stored.(string); ok && text != "" && f.previewFn != nil {
		state["preview"] = f.previewFn(text)
	}

	return state
}

// SlugField is a URL slug generated from another field while typing.
type SlugField struct {
	FieldBase[*SlugField]
	forms.StringRules[*SlugField]
}

// FromField is the source field; "title.en" pins one locale.
func (f *SlugField) FromField(field string) *SlugField { return f.Set("fromField", field) }

// OtpField is a row of one-time code slots.
type OtpField struct {
	FieldBase[*OtpField]
}

// Length is the slot count; also a digits:N rule, replaced on a second call.
func (f *OtpField) Length(digits int) *OtpField {
	f.Set("length", digits)
	f.ReplaceRules(slices.DeleteFunc(f.RuleList(), func(rule string) bool { return strings.HasPrefix(rule, "digits:") }))

	return f.Rules("digits:" + strconv.Itoa(digits))
}

// Pattern is the client-side accepted-character regex (digits by default).
func (f *OtpField) Pattern(regex string) *OtpField { return f.Set("pattern", regex) }

// NumberField is a numeric input.
type NumberField struct {
	FieldBase[*NumberField]
	Affixes[*NumberField]
	forms.Keyboard[*NumberField]
	forms.NumericRules[*NumberField]
}

// Placeholder is the empty-input hint.
func (f *NumberField) Placeholder(text string) *NumberField { return f.Set("placeholder", text) }

// Step is the increment: a number, a numeric string ("0.01", shipped as a number) or "any".
func (f *NumberField) Step(step any) *NumberField {
	switch v := step.(type) {
	case int, int64, float64:
		return f.Set("step", v)
	case string:
		if v == "any" {
			return f.Set("step", v)
		}
		if n, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil {
			return f.Set("step", n)
		}
	}
	panic(fmt.Sprintf("panel: Number.Step only accepts a number, a numeric string or \"any\", got %v", step))
}

// SliderField is a range slider.
type SliderField struct {
	FieldBase[*SliderField]
	forms.NumericRules[*SliderField]
}

// Min is the lowest selectable value (the track range, not a rule).
func (f *SliderField) Min(v float64) *SliderField { return f.Set("min", v) }

// Max is the highest selectable value (the track range, not a rule).
func (f *SliderField) Max(v float64) *SliderField { return f.Set("max", v) }

// Step is the granularity of each thumb move.
func (f *SliderField) Step(v float64) *SliderField { return f.Set("step", v) }

// SimpleField is a kind with no options of its own: boolean, checkbox, colorpicker, keyvalue, tags.
type SimpleField struct {
	FieldBase[*SimpleField]
}

func simple(kind, name string) *SimpleField {
	f := &SimpleField{}

	return build(f, &f.FieldBase, kind, name)
}

// NewText creates a single-line text field.
func NewText(name string) *TextField {
	f := &TextField{}

	return build(f, &f.FieldBase, "text", name, &f.Affixes, &f.DatabaseRules, &f.Keyboard, &f.StringRules)
}

// NewTextarea creates a multiline text field.
func NewTextarea(name string) *TextareaField {
	f := &TextareaField{}

	return build(f, &f.FieldBase, "textarea", name, &f.StringRules)
}

// NewPassword creates a password field.
func NewPassword(name string) *PasswordField {
	f := &PasswordField{}
	build(f, &f.FieldBase, "password", name, &f.StringRules)
	f.RuleHook = f.secretRules
	f.beforeWire = func(*request.Ctx) error {
		if f.secret {
			f.Opts["secret"] = f.secretState()
		} else {
			delete(f.Opts, "secret")
		}

		return nil
	}

	return f
}

// NewSlug creates a slug field.
func NewSlug(name string) *SlugField {
	f := &SlugField{}

	return build(f, &f.FieldBase, "slug", name, &f.StringRules)
}

// NewOtp creates a one-time code field.
func NewOtp(name string) *OtpField {
	f := &OtpField{}

	return build(f, &f.FieldBase, "otp", name)
}

// NewNumber creates a numeric field.
func NewNumber(name string) *NumberField {
	f := &NumberField{}

	return build(f, &f.FieldBase, "number", name, &f.Affixes, &f.Keyboard, &f.NumericRules)
}

// NewSlider creates a numeric slider.
func NewSlider(name string) *SliderField {
	f := &SliderField{}

	return build(f, &f.FieldBase, "slider", name, &f.NumericRules)
}

// NewBoolean creates a boolean field.
func NewBoolean(name string) *SimpleField { return simple("boolean", name) }

// NewCheckbox creates a checkbox field.
func NewCheckbox(name string) *SimpleField { return simple("checkbox", name) }

// NewColorpicker creates a color picker.
func NewColorpicker(name string) *SimpleField { return simple("colorpicker", name) }

// NewKeyvalue creates a key and value field.
func NewKeyvalue(name string) *SimpleField { return simple("keyvalue", name) }

// NewTags creates a tag list field.
func NewTags(name string) *SimpleField { return simple("tags", name) }
