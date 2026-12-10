package panel

import (
	"fmt"
	formspkg "go.feluqa.numerimondes.com/forms"
	"go.feluqa.numerimondes.com/schemas"
	supportformat "go.feluqa.numerimondes.com/support/format"
	"reflect"
	"slices"
	"strings"
)

// Field is any form field builder.
type Field interface {
	Node
	FieldName() string
	FieldKind() string
	core() *fieldCore
}

// fieldCore is the state every field kind shares.
type fieldCore struct {
	kind, name   string
	opts         map[string]any
	meta         metaBag
	rules        []string
	translatable *bool
	localeRules  map[string][]string
	gate         gate
	filter       FilterFunc
	copyable     map[string]any
	// beforeWire lets a kind refresh its options from server state (a secret's
	// stored value, a daterange's closure) right before it serializes.
	beforeWire func(ctx *Ctx) error
	// ruleHook lets a kind adjust its rule list (a secret password's nullable).
	ruleHook func(rules []string) []string
	// valueType is what Accepts declared, nil when the kind decides.
	valueType reflect.Type
	// source holds a submitted key to a From query; nil when none.
	source OptionsSearch
	// anyValue opts out of the in rule fixed options add.
	anyValue bool
}

// FilterFunc narrows a table query by a filter field's value.
// The query is whatever the table's driver works with.
type FilterFunc func(ctx *Ctx, query any, value any) (any, error)

func (c *fieldCore) core() *fieldCore { return c }

// FieldName is the field's name: its key in form data.
func (c *fieldCore) FieldName() string { return c.name }

// FieldKind is the field's wire kind.
func (c *fieldCore) FieldKind() string { return c.kind }

func (c *fieldCore) included(*Ctx) bool { return c.gate.open() }

// RuleList is the field's Laravel rules, as the validator reads them.
func (c *fieldCore) RuleList() []string {
	rules := slices.Clone(c.rules)
	if c.ruleHook != nil {
		rules = c.ruleHook(rules)
	}

	return rules
}

// LocaleRules is the per-locale rule override of a translatable field.
func (c *fieldCore) LocaleRules() map[string][]string { return c.localeRules }

// Filter is the server-side table filter, nil when none.
func (c *fieldCore) Filter() FilterFunc { return c.filter }

// DefaultValue is the value seeded when the record has no key for the field.
func (c *fieldCore) DefaultValue() any { return c.opts["default"] }

// LabelText is the field's label, empty when unset.
func (c *fieldCore) LabelText() string {
	label, _ := c.opts["label"].(string)

	return label
}

// Option reads one wire option.
func (c *fieldCore) Option(key string) any { return c.opts[key] }

// TranslatableFlag is the field's own Translatable() setting, a container's
// included: a translatable repeater makes its row fields translatable.
func (c *fieldCore) TranslatableFlag() bool {
	return c.translatable != nil && *c.translatable
}

// Rename gives f a new name and returns it: a package that places another
// package's fields in its own form under prefixed keys (a page editor that
// shows each block's fields as block_{id}_{field}) renames them. It changes f
// in place, so rename a field built for that form only.
func Rename(f Field, name string) Field {
	if name == "" {
		panic("panel: Rename needs a non-empty name")
	}
	f.core().name = name

	return f
}

// ReplaceRules rewrites f's rules, its per-locale rules included, with fn
// and returns f: a package that places another package's fields in its own
// form swaps a rule the declaring code could not know about (a page editor
// turns a subtype section's required into required_if:subtype,{key}, as the
// section shows only while that subtype is picked). fn gets the field's own
// rules, before a kind's adjustment, and a copy it may change. Like Rename it
// changes f in place, so use it on a field built for that form only.
func ReplaceRules(f Field, fn func(rules []string) []string) Field {
	c := f.core()
	c.rules = fn(slices.Clone(c.rules))
	for locale, rules := range c.localeRules {
		c.localeRules[locale] = fn(slices.Clone(rules))
	}

	return f
}

// IsTranslatable reports a per-locale value: translatable and not a container field.
func (c *fieldCore) IsTranslatable() bool {
	return c.translatable != nil && *c.translatable && len(c.childFields()) == 0
}

func (c *fieldCore) optedOutOfTranslatable() bool {
	return c.translatable != nil && !*c.translatable
}

// childFields are the sub-fields of a container field (a repeater's rows).
func (c *fieldCore) childFields() []any {
	out := []any{}
	for _, key := range childListKeys {
		out = append(out, asList(c.opts[key])...)
	}

	return out
}

func (c *fieldCore) childList() []any {
	out := []any{}
	for _, child := range c.childFields() {
		if c.translatable != nil && *c.translatable {
			cascadeTranslatable(child)
		}
		out = append(out, child)
	}

	return out
}

// Wire implements Node.
func (c *fieldCore) Wire(ctx *Ctx) (any, error) {
	if c.beforeWire != nil {
		if err := c.beforeWire(ctx); err != nil {
			return nil, fmt.Errorf("%s %q: %w", c.kind, c.name, err)
		}
	}
	options := copyMap(c.opts)
	if c.copyable != nil {
		options["copyable"] = c.copyable
	}
	if constraints := schemas.ToConstraints(c.RuleList()); len(constraints) > 0 {
		options["constraints"] = constraints
	}
	for _, key := range childListKeys {
		list := includedList(ctx, c.opts[key])
		if len(list) == 0 {
			delete(options, key)
			continue
		}
		if c.translatable != nil && *c.translatable {
			for _, child := range list {
				cascadeTranslatable(child)
			}
		}
		options[key] = list
	}
	if c.IsTranslatable() {
		options["translatable"] = true
	}

	return newNode(c.kind, options, c.name, c.meta.resolved(ctx)).Wire(ctx)
}

// cascadeTranslatable marks every field below as translatable, skipping explicit opt-outs.
func cascadeTranslatable(child any) {
	if f, ok := child.(Field); ok {
		core := f.core()
		if !core.optedOutOfTranslatable() && !core.IsTranslatable() {
			on := true
			core.translatable = &on
		}

		return
	}
	for _, grandchild := range children(child) {
		cascadeTranslatable(grandchild)
	}
}

// FieldBase holds the methods every field kind has; F is the concrete kind for fluent returns.
type FieldBase[F any] struct {
	fieldCore
	self F
}

func (f *FieldBase[F]) init(self F, kind, name string) {
	f.self = self
	f.kind = kind
	f.name = name
	f.opts = map[string]any{}
}

// Set writes a key straight into the wire options (an escape hatch).
func (f *FieldBase[F]) Set(key string, value any) F {
	f.opts[key] = value

	return f.self
}

// Label is the text above the input; a humanized name when unset.
func (f *FieldBase[F]) Label(label string) F { return f.Set("label", label) }

// HelperText is muted hint text below the input.
func (f *FieldBase[F]) HelperText(text string) F { return f.Set("helperText", text) }

// Tooltip is text in an info-icon popover next to the label.
func (f *FieldBase[F]) Tooltip(text string) F { return f.Set("tooltip", text) }

// Required flags the field required on the wire and adds a required rule.
func (f *FieldBase[F]) Required() F {
	f.opts["required"] = true

	return f.Rules("required")
}

// RequiredIf requires the field while the condition holds: meta.requiredIf
// for the client plus the matching server rule. Only =, !=, in, not in,
// empty, not empty and truthy have one: any other condition panics.
func (f *FieldBase[F]) RequiredIf(cond schemas.Cond) F {
	f.meta.put("requiredIf", cond)

	return f.Rules(schemas.RequiredRule(cond))
}

// MarkAsRequired shows the required marker without adding a rule.
func (f *FieldBase[F]) MarkAsRequired(state ...bool) F { return f.Set("required", flag(state)) }

// Rules appends Laravel rules ("integer|min:0"); pass a regex rule as its own argument.
func (f *FieldBase[F]) Rules(rules ...string) F {
	f.rules = schemas.AppendRules(f.name, f.rules, rules)

	return f.self
}

func (f *FieldBase[F]) replaceRules(rules []string) {
	f.rules = rules
}

// Translatable stores the value as a per-locale map; on a repeater it cascades to the sub-fields.
func (f *FieldBase[F]) Translatable(state ...bool) F {
	on := flag(state)
	f.translatable = &on

	return f.self
}

// RulesForLocale replaces Rules for one locale of a translatable field.
func (f *FieldBase[F]) RulesForLocale(locale string, rules ...string) F {
	if f.localeRules == nil {
		f.localeRules = map[string][]string{}
	}
	f.localeRules[locale] = schemas.AppendRules(f.name, nil, rules)

	return f.self
}

// Default seeds the form value when the record has no key for this field.
func (f *FieldBase[F]) Default(value any) F { return f.Set("default", value) }

// ColumnSpan is the field's span inside a grid.
func (f *FieldBase[F]) ColumnSpan(span schemas.Columns) F {
	return f.Set("colSpan", schemas.ValidateColumns(span, "colSpan"))
}

// ColumnStart is the field's start column inside a grid.
func (f *FieldBase[F]) ColumnStart(start schemas.Columns) F {
	return f.Set("colStart", schemas.ValidateColumns(start, "colStart"))
}

// FilterUsing is the server-side table filter: (query, value) → query. Never serialized.
func (f *FieldBase[F]) FilterUsing(fn FilterFunc) F {
	f.filter = fn

	return f.self
}

// Copyable adds a copy-to-clipboard button next to the value.
func (f *FieldBase[F]) Copyable(message ...string) F {
	f.copyable = copyableWire(message)

	return f.self
}

// SetMeta sets one node meta key directly.
func (f *FieldBase[F]) SetMeta(key string, value any) F {
	f.meta.put(key, value)

	return f.self
}

// Disabled is the server-decided initial disabled state; the value still submits.
func (f *FieldBase[F]) Disabled(disabled ...bool) F { return f.SetMeta("disabled", flag(disabled)) }

// DisabledUsing decides the initial disabled state per request.
func (f *FieldBase[F]) DisabledUsing(fn func(ctx *Ctx) bool) F {
	f.meta.disabledFn = fn

	return f.self
}

// HiddenIf hides the field on the client while the condition holds; the value still submits.
func (f *FieldBase[F]) HiddenIf(cond schemas.Cond) F { return f.SetMeta("hiddenIf", cond) }

// DisabledIf disables the field on the client while the condition holds.
func (f *FieldBase[F]) DisabledIf(cond schemas.Cond) F { return f.SetMeta("disabledIf", cond) }

// When is the server-side existence gate: false drops the field and 404s its endpoints.
func (f *FieldBase[F]) When(condition bool) F {
	f.gate.set(condition)

	return f.self
}

// Nullable lets the value be empty, skipping its other rules.
func (f *FieldBase[F]) Nullable() F { return f.Rules("nullable") }

// Same requires the value to equal another field's.
func (f *FieldBase[F]) Same(field string) F { return f.Rules("same:" + field) }

// Different requires the value to differ from another field's.
func (f *FieldBase[F]) Different(field string) F { return f.Rules("different:" + field) }

// Confirmed requires a matching "<name>_confirmation" field.
func (f *FieldBase[F]) Confirmed() F { return f.Rules("confirmed") }

// RequiredWith requires the field when any listed field is present.
func (f *FieldBase[F]) RequiredWith(fields ...string) F {
	return f.Rules("required_with:" + strings.Join(fields, ","))
}

// RequiredWithout requires the field when any listed field is absent.
func (f *FieldBase[F]) RequiredWithout(fields ...string) F {
	return f.Rules("required_without:" + strings.Join(fields, ","))
}

// In allows only the listed values.
func (f *FieldBase[F]) In(values ...any) F { return f.Rules("in:" + joinValues(values)) }

// AllowAnyValue drops the `in` rule a choice field's fixed options add, for
// values the options don't list (a saved value or client-side addition).
func (f *FieldBase[F]) AllowAnyValue() F {
	f.anyValue = true

	return f.self
}

// NotIn forbids the listed values.
func (f *FieldBase[F]) NotIn(values ...any) F { return f.Rules("not_in:" + joinValues(values)) }

func joinValues(values []any) string {
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = supportformat.ToString(value)
	}

	return strings.Join(parts, ",")
}

// mixin is the state a rule mixin reaches on the field it lands on.
type mixin[F any] struct {
	c    *fieldCore
	self F
	add  func(rules ...string) F
}

func (m *mixin[F]) bind(c *fieldCore, self F, add func(rules ...string) F) {
	m.c, m.self, m.add = c, self, add
}

func (m *mixin[F]) set(key string, value any) F {
	m.c.opts[key] = value

	return m.self
}

// StringRules is text-like validation: min/max reach the client, the rest are server-only.
type StringRules[F any] struct{ m mixin[F] }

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

// Unique requires the value to be unique in table.column (column defaults to the field name).
func (d *DatabaseRules[F]) Unique(table string, column ...string) F {
	return d.m.add("unique:" + table + "," + orDefault(column, d.m.c.name))
}

// Exists requires the value to exist in table.column (column defaults to the field name).
func (d *DatabaseRules[F]) Exists(table string, column ...string) F {
	return d.m.add("exists:" + table + "," + orDefault(column, d.m.c.name))
}

// Ignore skips one record in the last Unique check (edit pages).
func (d *DatabaseRules[F]) Ignore(id any, idColumn ...string) F {
	rules := d.m.c.rules
	for i := len(rules) - 1; i >= 0; i-- {
		if strings.HasPrefix(rules[i], "unique:") {
			rules[i] += "," + supportformat.ToString(id) + "," + orDefault(idColumn, "id")
			return d.m.self
		}
	}
	panic(fmt.Sprintf("panel: %q: call Unique() before Ignore()", d.m.c.name))
}

// Dependencies are the parent fields whose values feed a field's server closure.
type Dependencies[F any] struct{ m mixin[F] }

// DependsOn declares the parent fields; their values reach the closure by name.
func (d *Dependencies[F]) DependsOn(fields ...string) F { return d.m.set("dependsOn", fields) }

// KeepValueOnParentChange keeps the value when a parent changes (default: reset).
func (d *Dependencies[F]) KeepValueOnParentChange(keep ...bool) F {
	if flag(keep) {
		return d.m.set("keepValue", true)
	}
	delete(d.m.c.opts, "keepValue")

	return d.m.self
}

// WhenParentEmpty is "disabled" (default) or "empty" (enabled, empty list) while a parent is empty.
func (d *Dependencies[F]) WhenParentEmpty(mode string) F {
	if schemas.OneOf(mode, []string{"disabled", "empty"}, "WhenParentEmpty mode") == "empty" {
		return d.m.set("whenParentEmpty", "empty")
	}
	delete(d.m.c.opts, "whenParentEmpty")

	return d.m.self
}

func dependsOnFields(c *fieldCore) []string {
	fields, _ := c.opts["dependsOn"].([]string)

	return fields
}

// Affixes is content inside the control before/after the input.
type Affixes[F any] struct{ m mixin[F] }

// Prefix is content before the input: a string or a display node.
func (a *Affixes[F]) Prefix(content any) F { return a.affix("prefix", content) }

// Suffix is content after the input: a string or a display node.
func (a *Affixes[F]) Suffix(content any) F { return a.affix("suffix", content) }

func (a *Affixes[F]) affix(key string, content any) F {
	a.m.c.opts[key] = affixNode(fmt.Sprintf("field %q", a.m.c.name), key, content)

	return a.m.self
}

// affixNode turns a prefix/suffix argument into a display node; a field there panics.
func affixNode(owner, key string, content any) any {
	if text, ok := content.(string); ok {
		return newText(text)
	}
	assertDisplayOnly(owner+" "+key+"()", content)

	return content
}

func assertDisplayOnly(owner string, node any) {
	if f, ok := node.(Field); ok {
		panic(fmt.Sprintf("panel: %s received field %q; only display nodes are allowed", owner, f.FieldName()))
	}
	for _, child := range children(node) {
		assertDisplayOnly(owner, child)
	}
}

// MultipleValues allows more than one value.
type MultipleValues[F any] struct{ m mixin[F] }

// Multiple allows selecting more than one value.
func (mu *MultipleValues[F]) Multiple(state ...bool) F { return mu.m.set("multiple", flag(state)) }

// IsMultiple reports Multiple.
func (mu *MultipleValues[F]) IsMultiple() bool { return mu.m.c.opts["multiple"] == true }

// Keyboard is the virtual-keyboard hint shared by text and number.
type Keyboard[F any] struct{ m mixin[F] }

// InputMode picks the touch keyboard: none, text, decimal, numeric, tel, search, email, url.
// It does not validate the value.
func (i *Keyboard[F]) InputMode(mode string) F {
	return i.m.set("inputMode", schemas.OneOf(mode, []string{"none", "text", "decimal", "numeric", "tel", "search", "email", "url"}, "input mode"))
}

func orDefault(values []string, fallback string) string {
	if len(values) > 0 && values[0] != "" {
		return values[0]
	}

	return fallback
}

// binder is a rule mixin that needs the field it lands on.
type binder[F any] interface {
	bindTo(c *fieldCore, self F, add func(rules ...string) F)
}

func (s *StringRules[F]) bindTo(c *fieldCore, self F, add func(...string) F)  { s.m.bind(c, self, add) }
func (n *NumericRules[F]) bindTo(c *fieldCore, self F, add func(...string) F) { n.m.bind(c, self, add) }
func (d *DatabaseRules[F]) bindTo(c *fieldCore, self F, add func(...string) F) {
	d.m.bind(c, self, add)
}
func (d *Dependencies[F]) bindTo(c *fieldCore, self F, add func(...string) F) { d.m.bind(c, self, add) }
func (a *Affixes[F]) bindTo(c *fieldCore, self F, add func(...string) F)      { a.m.bind(c, self, add) }
func (mu *MultipleValues[F]) bindTo(c *fieldCore, self F, add func(...string) F) {
	mu.m.bind(c, self, add)
}
func (i *Keyboard[F]) bindTo(c *fieldCore, self F, add func(...string) F) { i.m.bind(c, self, add) }

// fluentField is a concrete field kind: it reaches its core and chains Rules.
type fluentField[F any] interface {
	core() *fieldCore
	Rules(rules ...string) F
}

// InitField initializes a field kind defined outside the package, so its own
// methods and the FieldBase ones (Label, Required…) all return it, in any order:
//
//	type Picker struct{ panel.FieldBase[*Picker] }
//
//	func NewPicker(name string) *Picker {
//		p := &Picker{}
//		return panel.InitField(p, &p.FieldBase, "picker", name)
//	}
//
//	func (p *Picker) Single() *Picker { return p.Set("single", true) }
//
// The kind needs its client half (defineFieldClient), as a CustomField does.
func InitField[F any](self F, base *FieldBase[F], kind, name string) F {
	if name == "" {
		panic("panel: a " + kind + " field needs a name")
	}
	base.init(self, kind, name)

	return self
}

// build initializes a field kind and binds its rule mixins.
func build[F fluentField[F]](self F, base *FieldBase[F], kind, name string, mixins ...binder[F]) F {
	if name == "" {
		panic("panel: a " + kind + " field needs a name")
	}
	base.init(self, kind, name)
	for _, m := range mixins {
		m.bindTo(self.core(), self, self.Rules)
	}

	return self
}

// TypedField adapter methods expose only the information forms needs to check
// a typed input contract; request-dependent field behavior stays in panel.
func (c *fieldCore) InputName() string            { return c.name }
func (c *fieldCore) InputKind() string            { return c.kind }
func (c *fieldCore) InputTranslatable() bool      { return c.IsTranslatable() }
func (c *fieldCore) InputValueType() reflect.Type { return c.valueType }
func (c *fieldCore) InputMultiple() bool          { return c.opts["multiple"] == true }
func (c *fieldCore) InputChildren() []formspkg.TypedField {
	out := []formspkg.TypedField{}
	for _, child := range c.childFields() {
		if field, ok := child.(Field); ok {
			out = append(out, field.core())
		}
	}
	return out
}
