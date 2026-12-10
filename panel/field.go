package panel

import (
	"fmt"
	"slices"

	formspkg "go.feluqa.numerimondes.com/forms"
	"go.feluqa.numerimondes.com/schemas"
)

// Field is any form field builder.
type Field interface {
	Node
	FieldName() string
	FieldKind() string
	core() *fieldCore
}

// fieldCore is the request-aware state of a field kind; its pure state and
// accessors live in forms.Core, its pure fluent surface in forms.Base.
type fieldCore struct {
	formspkg.Core
	disabledFn func(*Ctx) bool
	gate       gate
	filter     FilterFunc
	// beforeWire lets a kind refresh its options from server state (a secret's
	// stored value, a daterange's closure) right before it serializes.
	beforeWire func(ctx *Ctx) error
	// source holds a submitted key to a From query; nil when none.
	source OptionsSearch
}

// FilterFunc narrows a table query by a filter field's value.
// The query is whatever the table's driver works with.
type FilterFunc func(ctx *Ctx, query any, value any) (any, error)

func (c *fieldCore) core() *fieldCore { return c }

func (c *fieldCore) included(*Ctx) bool { return c.gate.open() }

// Filter is the server-side table filter, nil when none.
func (c *fieldCore) Filter() FilterFunc { return c.filter }

// Rename gives f a new name and returns it: a package that places another
// package's fields in its own form under prefixed keys (a page editor that
// shows each block's fields as block_{id}_{field}) renames them. It changes f
// in place, so rename a field built for that form only.
func Rename(f Field, name string) Field {
	if name == "" {
		panic("panel: Rename needs a non-empty name")
	}
	f.core().Name = name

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
	c.Rules = fn(slices.Clone(c.Rules))
	for locale, rules := range c.LocaleRules {
		c.LocaleRules[locale] = fn(slices.Clone(rules))
	}

	return f
}

func (c *fieldCore) childList() []any {
	out := []any{}
	for _, child := range c.childFields() {
		if c.Translatable != nil && *c.Translatable {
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
			return nil, fmt.Errorf("%s %q: %w", c.Kind, c.Name, err)
		}
	}
	options := copyMap(c.Opts)
	if c.Copyable != nil {
		options["copyable"] = c.Copyable
	}
	if constraints := schemas.ToConstraints(c.RuleList()); len(constraints) > 0 {
		options["constraints"] = constraints
	}
	for _, key := range childListKeys {
		list := includedList(ctx, c.Opts[key])
		if len(list) == 0 {
			delete(options, key)
			continue
		}
		if c.Translatable != nil && *c.Translatable {
			for _, child := range list {
				cascadeTranslatable(child)
			}
		}
		options[key] = list
	}
	if c.IsTranslatable() {
		options["translatable"] = true
	}
	meta := c.MetaSnapshot()
	if c.disabledFn != nil {
		meta["disabled"] = c.disabledFn(ctx)
	}

	return newNode(c.Kind, options, c.Name, meta).Wire(ctx)
}

// cascadeTranslatable marks every field below as translatable, skipping explicit opt-outs.
func cascadeTranslatable(child any) {
	if f, ok := child.(Field); ok {
		core := f.core()
		if !core.optedOutOfTranslatable() && !core.IsTranslatable() {
			on := true
			core.Translatable = &on
		}

		return
	}
	for _, grandchild := range children(child) {
		cascadeTranslatable(grandchild)
	}
}

// FieldBase holds the methods every field kind has; F is the concrete kind for fluent returns.
// Its pure fluent surface comes from forms.Base, bound to the embedded Core;
// only the Ctx-bound methods stay here.
type FieldBase[F any] struct {
	fieldCore
	formspkg.Base[F]
}

// FilterUsing is the server-side table filter: (query, value) → query. Never serialized.
func (f *FieldBase[F]) FilterUsing(fn FilterFunc) F {
	f.filter = fn

	return f.Self()
}

// DisabledUsing decides the initial disabled state per request.
func (f *FieldBase[F]) DisabledUsing(fn func(ctx *Ctx) bool) F {
	f.disabledFn = fn

	return f.Self()
}

// When is the server-side existence gate: false drops the field and 404s its endpoints.
func (f *FieldBase[F]) When(condition bool) F {
	f.gate.set(condition)

	return f.Self()
}

// Affixes is content inside the control before/after the input. It stays in
// panel because affixNode builds a panel display node (newText) and checks
// the panel Field interface.
type Affixes[F any] struct{ m affixMixin[F] }

// BindTo binds the mixin to the field it lands on.
func (a *Affixes[F]) BindTo(c *formspkg.Core, self F, add func(...string) F) {
	a.m.c, a.m.self = c, self
}

// Prefix is content before the input: a string or a display node.
func (a *Affixes[F]) Prefix(content any) F { return a.affix("prefix", content) }

// Suffix is content after the input: a string or a display node.
func (a *Affixes[F]) Suffix(content any) F { return a.affix("suffix", content) }

func (a *Affixes[F]) affix(key string, content any) F {
	a.m.c.Opts[key] = affixNode(fmt.Sprintf("field %q", a.m.c.Name), key, content)

	return a.m.self
}

// affixMixin is the field state Affixes reaches.
type affixMixin[F any] struct {
	c    *formspkg.Core
	self F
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

func dependsOnFields(c *fieldCore) []string {
	fields, _ := c.Opts["dependsOn"].([]string)

	return fields
}

// binder is a rule mixin that needs the field it lands on.
type binder[F any] interface {
	BindTo(c *formspkg.Core, self F, add func(rules ...string) F)
}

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
	base.Base.init(self, &base.fieldCore.Core, kind, name)

	return self
}

// build initializes a field kind and binds its rule mixins.
func build[F fluentField[F]](self F, base *FieldBase[F], kind, name string, mixins ...binder[F]) F {
	if name == "" {
		panic("panel: a " + kind + " field needs a name")
	}
	base.Base.init(self, &base.fieldCore.Core, kind, name)
	for _, m := range mixins {
		m.BindTo(&base.fieldCore.Core, self, self.Rules)
	}

	return self
}
