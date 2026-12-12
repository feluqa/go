package forms

import (
	formspkg "feluqa.com/forms"
	"feluqa.com/panel/dsl/display"
	"feluqa.com/panel/dsl/node"
	"feluqa.com/panel/dsl/wire"
	"feluqa.com/panel/request"
	"feluqa.com/schemas"
	"fmt"
	"slices"
)

// Field is any form field builder.
type Field interface {
	wire.Node
	FieldName() string
	FieldKind() string
	DefaultValue() any
	CoreState() *FieldCore
}

// fieldCore is the request-aware state of a field kind; its pure state and
// accessors live in forms.Core, its pure fluent surface in forms.Base.
type FieldCore struct {
	formspkg.Core
	disabledFn func(*request.Ctx) bool
	lockedFn   func(*request.Ctx) (any, error)
	gate       node.Visibility
	filter     FilterFunc
	// beforeWire lets a kind refresh its options from server state (a secret's
	// stored value, a daterange's closure) right before it serializes.
	beforeWire func(ctx *request.Ctx) error
	// source holds a submitted key to a From query; nil when none.
	Source OptionsSearch
}

// FilterFunc narrows a table query by a filter field's value.
// The query is whatever the table's driver works with.
type FilterFunc func(ctx *request.Ctx, query any, value any) (any, error)

// CoreState returns the request-aware field state.
func (c *FieldCore) CoreState() *FieldCore { return c }

// Included reports whether the field passes its existence gate.
func (c *FieldCore) Included(*request.Ctx) bool { return c.gate.Open() }

// Filter is the server-side table filter, nil when none.
func (c *FieldCore) Filter() FilterFunc { return c.filter }

// Rename gives f a new name and returns it: a package that places another
// package's fields in its own form under prefixed keys (a page editor that
// shows each block's fields as block_{id}_{field}) renames them. It changes f
// in place, so rename a field built for that form only.
func Rename(f Field, name string) Field {
	if name == "" {
		panic("panel: Rename needs a non-empty name")
	}
	f.CoreState().Name = name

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
	c := f.CoreState()
	c.Rules = fn(slices.Clone(c.Rules))
	for locale, rules := range c.LocaleRules {
		c.LocaleRules[locale] = fn(slices.Clone(rules))
	}

	return f
}

// ChildList returns the nested field children for traversal.
func (c *FieldCore) ChildList() []any {
	out := []any{}
	for _, child := range c.ChildFields() {
		if c.Translatable != nil && *c.Translatable {
			cascadeTranslatable(child)
		}
		out = append(out, child)
	}

	return out
}

// Wire implements Node.
func (c *FieldCore) Wire(ctx *request.Ctx) (any, error) {
	if c.beforeWire != nil {
		if err := c.beforeWire(ctx); err != nil {
			return nil, fmt.Errorf("%s %q: %w", c.Kind, c.Name, err)
		}
	}
	options := c.Core.WireOptions()
	for _, key := range schemas.ChildListKeys() {
		list := wire.IncludedList(ctx, c.Opts[key])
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
	meta := c.MetaSnapshot()
	if c.disabledFn != nil {
		meta["disabled"] = c.disabledFn(ctx)
	}

	if c.lockedFn != nil {
		meta["disabled"] = true
	}
	return wire.NewNamedNode(c.Kind, options, c.Name, meta).Wire(ctx)
}

// cascadeTranslatable marks every field below as translatable, skipping explicit opt-outs.
func cascadeTranslatable(child any) {
	if f, ok := child.(Field); ok {
		core := f.CoreState()
		if !core.OptedOutOfTranslatable() && !core.IsTranslatable() {
			on := true
			core.Translatable = &on
		}

		return
	}
	for _, grandchild := range Children(child) {
		cascadeTranslatable(grandchild)
	}
}

// FieldBase holds the methods every field kind has; F is the concrete kind for fluent returns.
// Its pure fluent surface comes from forms.Base, bound to the embedded Core;
// only the Ctx-bound methods stay here.
type FieldBase[F any] struct {
	FieldCore
	formspkg.Base[F]
}

// FilterUsing is the server-side table filter: (query, value) → query. Never serialized.
func (f *FieldBase[F]) FilterUsing(fn FilterFunc) F {
	f.filter = fn

	return f.Self()
}

// DisabledUsing decides the initial disabled state per request.
func (f *FieldBase[F]) DisabledUsing(fn func(ctx *request.Ctx) bool) F {
	f.disabledFn = fn

	return f.Self()
}

// LockedUsing resolves a protected value from trusted request context. The
// callback never receives client input. It is evaluated for every submission.
func (f *FieldBase[F]) LockedUsing(fn func(*request.Ctx) (any, error)) F {
	if fn == nil {
		panic("panel: LockedUsing requires a value callback")
	}
	f.lockedFn = fn
	return f.Self()
}

// When is the server-side existence gate: false drops the field and 404s its endpoints.
func (f *FieldBase[F]) When(condition bool) F {
	f.gate.Set(condition)

	return f.Self()
}

// Affixes is content inside the control before/after the input. It stays in
// panel because affixNode builds a display.Text node and checks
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
	a.m.c.Opts[key] = AffixNode(fmt.Sprintf("field %q", a.m.c.Name), key, content)

	return a.m.self
}

// affixMixin is the field state Affixes reaches.
type affixMixin[F any] struct {
	c    *formspkg.Core
	self F
}

// affixNode turns a prefix/suffix argument into a display node; a field there panics.
func AffixNode(owner, key string, content any) any {
	if text, ok := content.(string); ok {
		return display.NewText(wire.RenderNode, text)
	}
	assertDisplayOnly(owner+" "+key+"()", content)

	return content
}

func assertDisplayOnly(owner string, node any) {
	if f, ok := node.(Field); ok {
		panic(fmt.Sprintf("panel: %s received field %q; only display nodes are allowed", owner, f.FieldName()))
	}
	for _, child := range Children(node) {
		assertDisplayOnly(owner, child)
	}
}

// DependsOnFields returns the field names declared by DependsOn.
func DependsOnFields(c *FieldCore) []string {
	fields, _ := c.Opts["dependsOn"].([]string)

	return fields
}

// binder is a rule mixin that needs the field it lands on.
type binder[F any] interface {
	BindTo(c *formspkg.Core, self F, add func(rules ...string) F)
}

// fluentField is a concrete field kind: it reaches its core and chains Rules.
type fluentField[F any] interface {
	CoreState() *FieldCore
	Rules(rules ...string) F
}

// InitField initializes a field kind defined outside the package, so its own
// methods and the FieldBase ones (Label, Required…) all return it, in any order:
//
//	type Picker struct{ formsview.FieldBase[*Picker] }
//
//	func NewPicker(name string) *Picker {
//		p := &Picker{}
//		return formsview.InitField(p, &p.FieldBase, "picker", name)
//	}
//
//	func (p *Picker) Single() *Picker { return p.Set("single", true) }
//
// The kind needs its client half (defineFieldClient), as a CustomField does.
func InitField[F any](self F, base *FieldBase[F], kind, name string) F {
	if name == "" {
		panic("panel: a " + kind + " field needs a name")
	}
	base.Base.Init(self, &base.FieldCore.Core, kind, name)

	return self
}

// build initializes a field kind and binds its rule mixins.
func build[F fluentField[F]](self F, base *FieldBase[F], kind, name string, mixins ...binder[F]) F {
	if name == "" {
		panic("panel: a " + kind + " field needs a name")
	}
	base.Base.Init(self, &base.FieldCore.Core, kind, name)
	for _, m := range mixins {
		m.BindTo(&base.FieldCore.Core, self, self.Rules)
	}

	return self
}

// CustomField is a field of a host-registered kind with no methods of its own.
type CustomField struct {
	FieldBase[*CustomField]
}

// NewCustomField builds a field of a custom kind, for Panel.Fields or a constructor of the host's own.
func NewCustomField(kind, name string) *CustomField {
	f := &CustomField{}

	return build(f, &f.FieldBase, kind, name)
}
