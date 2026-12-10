package forms

import (
	"fmt"
	"strings"

	"go.feluqa.numerimondes.com/schemas"
	supportformat "go.feluqa.numerimondes.com/support/format"
	"go.feluqa.numerimondes.com/support"
)

// Base is the pure fluent surface every field kind shares; F is the concrete
// kind for fluent returns. Its core points at the kind's embedded Core, so
// the package's request-aware state stays beside it.
type Base[F any] struct {
	core *Core
	self F
}

// init sets the kind's pure state and binds the base to it.
func (b *Base[F]) init(self F, core *Core, kind, name string) {
	b.self = self
	core.Kind = kind
	core.Name = name
	core.Opts = map[string]any{}
	b.core = core
}

// Self is the concrete kind, for the fluent methods the kind's package adds.
func (b *Base[F]) Self() F { return b.self }

// Set writes a key straight into the wire options (an escape hatch).
func (b *Base[F]) Set(key string, value any) F {
	b.core.Opts[key] = value

	return b.self
}

// Label is the text above the input; a humanized name when unset.
func (b *Base[F]) Label(label string) F { return b.Set("label", label) }

// HelperText is muted hint text below the input.
func (b *Base[F]) HelperText(text string) F { return b.Set("helperText", text) }

// Tooltip is text in an info-icon popover next to the label.
func (b *Base[F]) Tooltip(text string) F { return b.Set("tooltip", text) }

// Required flags the field required on the wire and adds a required rule.
func (b *Base[F]) Required() F {
	b.core.Opts["required"] = true

	return b.Rules("required")
}

// RequiredIf requires the field while the condition holds: meta.requiredIf
// for the client plus the matching server rule. Only =, !=, in, not in,
// empty, not empty and truthy have one: any other condition panics.
func (b *Base[F]) RequiredIf(cond schemas.Cond) F {
	b.core.meta.Put("requiredIf", cond)

	return b.Rules(schemas.RequiredRule(cond))
}

// MarkAsRequired shows the required marker without adding a rule.
func (b *Base[F]) MarkAsRequired(state ...bool) F { return b.Set("required", flag(state)) }

// Rules appends Laravel rules ("integer|min:0"); pass a regex rule as its own argument.
func (b *Base[F]) Rules(rules ...string) F {
	b.core.Rules = schemas.AppendRules(b.core.Name, b.core.Rules, rules)

	return b.self
}

func (b *Base[F]) replaceRules(rules []string) {
	b.core.Rules = rules
}

// Translatable stores the value as a per-locale map; on a repeater it cascades to the sub-fields.
func (b *Base[F]) Translatable(state ...bool) F {
	on := flag(state)
	b.core.Translatable = &on

	return b.self
}

// RulesForLocale replaces Rules for one locale of a translatable field.
func (b *Base[F]) RulesForLocale(locale string, rules ...string) F {
	if b.core.LocaleRules == nil {
		b.core.LocaleRules = map[string][]string{}
	}
	b.core.LocaleRules[locale] = schemas.AppendRules(b.core.Name, nil, rules)

	return b.self
}

// Default seeds the form value when the record has no key for this field.
func (b *Base[F]) Default(value any) F { return b.Set("default", value) }

// ColumnSpan is the field's span inside a grid.
func (b *Base[F]) ColumnSpan(span schemas.Columns) F {
	return b.Set("colSpan", schemas.ValidateColumns(span, "colSpan"))
}

// ColumnStart is the field's start column inside a grid.
func (b *Base[F]) ColumnStart(start schemas.Columns) F {
	return b.Set("colStart", schemas.ValidateColumns(start, "colStart"))
}

// Copyable adds a copy-to-clipboard button next to the value.
func (b *Base[F]) Copyable(message ...string) F {
	b.core.Copyable = copyableWire(message)

	return b.self
}

// SetMeta sets one node meta key directly.
func (b *Base[F]) SetMeta(key string, value any) F {
	b.core.meta.Put(key, value)

	return b.self
}

// Disabled is the server-decided initial disabled state; the value still submits.
func (b *Base[F]) Disabled(disabled ...bool) F { return b.SetMeta("disabled", flag(disabled)) }

// HiddenIf hides the field on the client while the condition holds; the value still submits.
func (b *Base[F]) HiddenIf(cond schemas.Cond) F { return b.SetMeta("hiddenIf", cond) }

// DisabledIf disables the field on the client while the condition holds.
func (b *Base[F]) DisabledIf(cond schemas.Cond) F { return b.SetMeta("disabledIf", cond) }

// Nullable lets the value be empty, skipping its other rules.
func (b *Base[F]) Nullable() F { return b.Rules("nullable") }

// Same requires the value to equal another field's.
func (b *Base[F]) Same(field string) F { return b.Rules("same:" + field) }

// Different requires the value to differ from another field's.
func (b *Base[F]) Different(field string) F { return b.Rules("different:" + field) }

// Confirmed requires a matching "<name>_confirmation" field.
func (b *Base[F]) Confirmed() F { return b.Rules("confirmed") }

// RequiredWith requires the field when any listed field is present.
func (b *Base[F]) RequiredWith(fields ...string) F {
	return b.Rules("required_with:" + strings.Join(fields, ","))
}

// RequiredWithout requires the field when any listed field is absent.
func (b *Base[F]) RequiredWithout(fields ...string) F {
	return b.Rules("required_without:" + strings.Join(fields, ","))
}

// In allows only the listed values.
func (b *Base[F]) In(values ...any) F { return b.Rules("in:" + joinValues(values)) }

// AllowAnyValue drops the `in` rule a choice field's fixed options add, for
// values the options don't list (a saved value or client-side addition).
func (b *Base[F]) AllowAnyValue() F {
	b.core.AnyValue = true

	return b.self
}

// NotIn forbids the listed values.
func (b *Base[F]) NotIn(values ...any) F { return b.Rules("not_in:" + joinValues(values)) }

func joinValues(values []any) string {
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = supportformat.ToString(value)
	}

	return strings.Join(parts, ",")
}

func flag(values []bool) bool {
	return len(values) == 0 || values[0]
}

// copyableWire is the wire shape of a Copyable button.
func copyableWire(message []string) map[string]any {
	text := "Copied"
	if len(message) > 0 {
		text = message[0]
	}

	return map[string]any{"message": text, "duration": 2000}
}

// mixin is the state a rule mixin reaches on the field it lands on.
type mixin[F any] struct {
	c    *Core
	self F
	add  func(rules ...string) F
}

func (m *mixin[F]) bind(c *Core, self F, add func(rules ...string) F) {
	m.c, m.self, m.add = c, self, add
}

func (m *mixin[F]) set(key string, value any) F {
	m.c.Opts[key] = value

	return m.self
}

// StringRules is text-like validation: min/max reach the client, the rest are server-only.
type StringRules[F any] struct{ m mixin[F] }

// BindTo binds the mixin to the field it lands on.
func (s *StringRules[F]) BindTo(c *Core, self F, add func(...string) F) { s.m.bind(c, self, add) }

// MinLength is the minimum character count.
func (s *StringRules[F]) MinLength(n int) F { return s.m.add(fmt.Sprintf("min:%d", n)) }

// MaxLength is the maximum character count.
func (s *StringRules[F]) MaxLength(n int) F { return s.m.add(fmt.Sprintf("max:%d", n)) }

// Length is the exact character count.
func (s *StringRules[F]) Length(n int) F { return s.m.add(fmt.Sprintf("size:%d", n)) }

// Regex requires a PCRE-style pattern such as /^[a-z]+$/.
func (s *StringRules[F]) Regex(pattern string) F { return s.m.add("regex:" + pattern) }

// Alpha allows letters only.
func (s *StringRules[F]) Alpha() F { return s.m.add("alpha") }

// AlphaNum allows letters and numbers only.
func (s *StringRules[F]) AlphaNum() F { return s.m.add("alpha_num") }

// AlphaDash allows letters, numbers, dashes and underscores only.
func (s *StringRules[F]) AlphaDash() F { return s.m.add("alpha_dash") }

// Email requires an email address.
func (s *StringRules[F]) Email() F { return s.m.add("email") }

// URL requires a URL.
func (s *StringRules[F]) URL() F { return s.m.add("url") }

// StartsWith requires one of the prefixes.
func (s *StringRules[F]) StartsWith(values ...string) F {
	return s.m.add("starts_with:" + strings.Join(values, ","))
}

// EndsWith requires one of the suffixes.
func (s *StringRules[F]) EndsWith(values ...string) F {
	return s.m.add("ends_with:" + strings.Join(values, ","))
}

// NumericRules is number-like validation; ranges pair with numeric.
type NumericRules[F any] struct{ m mixin[F] }

// BindTo binds the mixin to the field it lands on.
func (n *NumericRules[F]) BindTo(c *Core, self F, add func(...string) F) { n.m.bind(c, self, add) }

// MinValue is the smallest accepted value.
func (n *NumericRules[F]) MinValue(v float64) F { return n.m.add("numeric", "min:"+num(v)) }

// MaxValue is the largest accepted value.
func (n *NumericRules[F]) MaxValue(v float64) F { return n.m.add("numeric", "max:"+num(v)) }

// Between is an inclusive range.
func (n *NumericRules[F]) Between(lo, hi float64) F {
	return n.m.add("numeric", "between:"+num(lo)+","+num(hi))
}

// MultipleOf requires a multiple of the step.
func (n *NumericRules[F]) MultipleOf(v float64) F { return n.m.add("multiple_of:" + num(v)) }

// Integer requires an integer.
func (n *NumericRules[F]) Integer() F { return n.m.add("integer") }

// Numeric requires a number.
func (n *NumericRules[F]) Numeric() F { return n.m.add("numeric") }

func num(v float64) string { return supportformat.ToString(v) }

// DatabaseRules is table-backed validation; server-only.
type DatabaseRules[F any] struct{ m mixin[F] }

// BindTo binds the mixin to the field it lands on.
func (d *DatabaseRules[F]) BindTo(c *Core, self F, add func(...string) F) { d.m.bind(c, self, add) }

// Unique requires the value to be unique in table.column (column defaults to the field name).
func (d *DatabaseRules[F]) Unique(table string, column ...string) F {
	return d.m.add("unique:" + table + "," + orDefault(column, d.m.c.Name))
}

// Exists requires the value to exist in table.column (column defaults to the field name).
func (d *DatabaseRules[F]) Exists(table string, column ...string) F {
	return d.m.add("exists:" + table + "," + orDefault(column, d.m.c.Name))
}

// Ignore skips one record in the last Unique check (edit pages).
func (d *DatabaseRules[F]) Ignore(id any, idColumn ...string) F {
	rules := d.m.c.Rules
	for i := len(rules) - 1; i >= 0; i-- {
		if strings.HasPrefix(rules[i], "unique:") {
			rules[i] += "," + supportformat.ToString(id) + "," + orDefault(idColumn, "id")
			return d.m.self
		}
	}
	panic(fmt.Sprintf("forms: %q: call Unique() before Ignore()", d.m.c.Name))
}

// Dependencies are the parent fields whose values feed a field's server closure.
type Dependencies[F any] struct{ m mixin[F] }

// BindTo binds the mixin to the field it lands on.
func (d *Dependencies[F]) BindTo(c *Core, self F, add func(...string) F) { d.m.bind(c, self, add) }

// DependsOn declares the parent fields; their values reach the closure by name.
func (d *Dependencies[F]) DependsOn(fields ...string) F { return d.m.set("dependsOn", fields) }

// KeepValueOnParentChange keeps the value when a parent changes (default: reset).
func (d *Dependencies[F]) KeepValueOnParentChange(keep ...bool) F {
	if flag(keep) {
		return d.m.set("keepValue", true)
	}
	delete(d.m.c.Opts, "keepValue")

	return d.m.self
}

// WhenParentEmpty is "disabled" (default) or "empty" (enabled, empty list) while a parent is empty.
func (d *Dependencies[F]) WhenParentEmpty(mode string) F {
	if schemas.OneOf(mode, []string{"disabled", "empty"}, "WhenParentEmpty mode") == "empty" {
		return d.m.set("whenParentEmpty", "empty")
	}
	delete(d.m.c.Opts, "whenParentEmpty")

	return d.m.self
}

// MultipleValues allows more than one value.
type MultipleValues[F any] struct{ m mixin[F] }

// BindTo binds the mixin to the field it lands on.
func (mu *MultipleValues[F]) BindTo(c *Core, self F, add func(...string) F) { mu.m.bind(c, self, add) }

// Multiple allows selecting more than one value.
func (mu *MultipleValues[F]) Multiple(state ...bool) F { return mu.m.set("multiple", flag(state)) }

// IsMultiple reports Multiple.
func (mu *MultipleValues[F]) IsMultiple() bool { return mu.m.c.Opts["multiple"] == true }

// Keyboard is the virtual-keyboard hint shared by text and number.
type Keyboard[F any] struct{ m mixin[F] }

// BindTo binds the mixin to the field it lands on.
func (i *Keyboard[F]) BindTo(c *Core, self F, add func(...string) F) { i.m.bind(c, self, add) }

// InputMode picks the touch keyboard: none, text, decimal, numeric, tel, search, email, url.
// It does not validate the value.
func (i *Keyboard[F]) InputMode(mode string) F {
	return i.m.set("inputMode", schemas.OneOf(mode, []string{"none", "text", "decimal", "numeric", "tel", "search", "email", "url"}, "input mode"))
}

func orDefault(values []string, fallback string) string { return support.FirstOr(values, fallback) }
