package forms

import (
	"feluqa.com/schemas"
	"reflect"
	"slices"

	"feluqa.com/support"
)

// metaBag is the pure meta storage of a field: its entries go on the node's
// meta as they are; a host resolves request-dependent entries (a deferred
// disabled()) on top of a snapshot.
type metaBag struct {
	entries map[string]any
}

func (m *metaBag) Put(key string, value any) {
	if m.entries == nil {
		m.entries = map[string]any{}
	}
	m.entries[key] = value
}

// Snapshot copies the meta entries.
func (m *metaBag) Snapshot() map[string]any {
	out := map[string]any{}
	for key, value := range m.entries {
		out[key] = value
	}

	return out
}

// Field is the field surface forms needs to check a typed input contract.
// Field builders of higher-level packages (panel's) satisfy it through their
// embedded Core.
type Field interface {
	FieldName() string
	FieldKind() string
	InputName() string
	InputKind() string
	InputTranslatable() bool
	InputValueType() reflect.Type
	InputMultiple() bool
	InputChildren() []TypedField
}

// Core is the pure, request-independent state every field kind shares. A
// field builder embeds it; its package adds the request-aware behavior (a
// gate, a filter, before-wire hooks) on top.
type Core struct {
	Kind string
	Name string
	Opts map[string]any
	// Rules are the field's own Laravel rules, before a kind's adjustment.
	Rules []string
	// LocaleRules are the per-locale rule overrides of a translatable field.
	LocaleRules  map[string][]string
	Translatable *bool
	Copyable     map[string]any
	// RuleHook lets a kind adjust its rule list (a secret password's nullable).
	RuleHook func(rules []string) []string
	// ValueType is what the kind's Accepts declared, nil when the kind decides.
	ValueType reflect.Type
	// anyValue opts out of the in rule fixed options add; read it with AnyValue.
	AnyValue bool
	// meta holds the pure meta entries; a host resolves per-request entries
	// (a deferred disabled()) on top of MetaSnapshot.
	meta metaBag
}

// InputConditions returns the conditional validation rules of this field.
func (c *Core) InputConditions() InputConditions {
	required, _ := c.meta.entries["requiredIf"].(schemas.Cond)
	omit, _ := c.meta.entries["omitIf"].(schemas.Cond)
	return InputConditions{Required: required, Omit: omit}
}

// FieldName is the field's name: its key in form data.
func (c *Core) FieldName() string { return c.Name }

// FieldKind is the field's wire kind.
func (c *Core) FieldKind() string { return c.Kind }

// RuleList is the field's Laravel rules, as the validator reads them.
func (c *Core) RuleList() []string {
	rules := slices.Clone(c.Rules)
	if c.RuleHook != nil {
		rules = c.RuleHook(rules)
	}

	return rules
}

// DefaultValue is the value seeded when the record has no key for the field.
func (c *Core) DefaultValue() any { return c.Opts["default"] }

// LabelText is the field's label, empty when unset.
func (c *Core) LabelText() string {
	label, _ := c.Opts["label"].(string)

	return label
}

// Option reads one wire option.
func (c *Core) Option(key string) any { return c.Opts[key] }

// TranslatableFlag is the field's own Translatable() setting, a container's
// included: a translatable repeater makes its row fields translatable.
func (c *Core) TranslatableFlag() bool {
	return c.Translatable != nil && *c.Translatable
}

// IsTranslatable reports a per-locale value: translatable and not a container field.
func (c *Core) IsTranslatable() bool {
	return c.Translatable != nil && *c.Translatable && len(c.ChildFields()) == 0
}

func (c *Core) OptedOutOfTranslatable() bool {
	return c.Translatable != nil && !*c.Translatable
}

// ChildFields are the sub-fields of a container field (a repeater's rows).
func (c *Core) ChildFields() []any {
	out := []any{}
	for _, key := range schemas.ChildListKeys() {
		out = append(out, support.AsList(c.Opts[key])...)
	}

	return out
}

// MetaSnapshot copies the pure meta entries; a host adds the entries it
// resolves per request on top.
func (c *Core) MetaSnapshot() map[string]any { return c.meta.Snapshot() }

// TypedField adapter methods expose only the information forms needs to check
// a typed input contract; request-dependent field behavior stays in the
// field's own package.
func (c *Core) InputName() string            { return c.Name }
func (c *Core) InputKind() string            { return c.Kind }
func (c *Core) InputTranslatable() bool      { return c.IsTranslatable() }
func (c *Core) InputValueType() reflect.Type { return c.ValueType }
func (c *Core) InputMultiple() bool          { return c.Opts["multiple"] == true }
func (c *Core) InputChildren() []TypedField {
	out := []TypedField{}
	for _, child := range c.ChildFields() {
		if field, ok := child.(Field); ok {
			out = append(out, field)
		}
	}
	return out
}

// WireOptions builds field metadata before the caller filters and materializes
// child nodes for the request.
func (c *Core) WireOptions() map[string]any {
	options := make(map[string]any, len(c.Opts))
	for key, value := range c.Opts {
		options[key] = value
	}
	if c.Copyable != nil {
		options["copyable"] = c.Copyable
	}
	if constraints := schemas.ToConstraints(c.RuleList()); len(constraints) > 0 {
		options["constraints"] = constraints
	}
	if c.IsTranslatable() {
		options["translatable"] = true
	}
	return options
}

// AllowsAnyValue reports whether to omit fixed-choice allowlist validation.
func (c *Core) AllowsAnyValue() bool { return c.AnyValue }

// RulesByLocale returns the declared overrides for translatable fields.
func (c *Core) RulesByLocale() map[string][]string { return c.LocaleRules }
