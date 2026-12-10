package panel

import (
	"fmt"
	"slices"
	"strings"

	supportnames "go.feluqa.numerimondes.com/support/names"
)

// Registry kinds: a name is unique per kind on one page.
const (
	kindForm   = "form"
	kindTable  = "table"
	kindChart  = "chart"
	kindStat   = "stat"
	kindAction = "action"
)

// PageBuilder is the authoring surface, one per request: data builders register by name so
// endpoints resolve their closures without serializing them.
type PageBuilder struct {
	ctx     *Ctx
	forms   map[string]*FormBuilder
	actions map[string]*ActionBuilder
	tables  map[string]*TableBuilder
	charts  map[string]*ChartBuilder
	stats   map[string]*StatBuilder
	order   []*FormBuilder
	// named is every registration under "kind:name", in order; duplicates are
	// checked once the page is built (checkNames).
	named map[string][]includer
}

// NewPageBuilder starts an empty authoring surface for one request; nil ctx means the defaults.
func NewPageBuilder(ctx *Ctx) *PageBuilder {
	if ctx == nil {
		ctx = NewCtx(nil)
	}

	return &PageBuilder{
		ctx:     ctx,
		forms:   map[string]*FormBuilder{},
		actions: map[string]*ActionBuilder{},
		tables:  map[string]*TableBuilder{},
		charts:  map[string]*ChartBuilder{},
		stats:   map[string]*StatBuilder{},
		named:   map[string][]includer{},
	}
}

// Ctx is the request context the surface was built for.
func (s *PageBuilder) Ctx() *Ctx { return s.ctx }

func (s *PageBuilder) trans(key string, replace ...string) string {
	return s.ctx.Trans(key, replace...)
}

func register[T includer](s *PageBuilder, kind string, registry map[string]T, name string, builder T) T {
	registry[name] = builder
	key := kind + ":" + name
	s.named[key] = append(s.named[key], builder)

	return builder
}

// checkNames rejects duplicate names among included server-side endpoints.
func (s *PageBuilder) checkNames(ctx *Ctx) {
	keys := make([]string, 0, len(s.named))
	for key, entities := range s.named {
		if clashing(ctx, entities) {
			keys = append(keys, key, key)
		}
	}
	key, ok := supportnames.Duplicate(keys)
	if !ok {
		return
	}
	kind, name, _ := strings.Cut(key, ":")
	panic(fmt.Sprintf("panel: duplicate %s name %q on one page: endpoints resolve a %s by name, so one would run the other's handler; give each a distinct name", kind, name, kind))
}

func clashing(ctx *Ctx, entities []includer) bool {
	if len(entities) < 2 {
		return false
	}
	count := 0
	for _, entity := range entities {
		if !entity.Included(ctx) {
			continue
		}
		if action, ok := entity.(*ActionBuilder); ok && action.clientOnly() {
			continue
		}
		count++
	}
	return count > 1
}

// Field instantiates a custom kind from Panel.Fields, e.g. s.Field("rating", "score").
func (s *PageBuilder) Field(kind, name string) Field {
	var factory func(string) Field
	if s.ctx != nil && s.ctx.lookupField != nil {
		factory = s.ctx.lookupField(kind)
	}
	if factory == nil {
		panic(fmt.Sprintf("panel: unknown field kind %q: declare it in Panel.Fields", kind))
	}

	return factory(name)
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

// reachable is an entity that exists for this request: registered and not when(false).
// Of same-named registrations the included one wins, whatever the registration
// order; checkNames keeps two included ones off a page.
func reachable[T includer](s *PageBuilder, ctx *Ctx, kind, name string) (T, bool) {
	var zero T
	for _, entity := range s.named[kind+":"+name] {
		if typed, ok := entity.(T); ok && entity.Included(ctx) {
			return typed, true
		}
	}

	return zero, false
}

// ReachableForm is a registered, included form.
func (s *PageBuilder) ReachableForm(ctx *Ctx, name string) (*FormBuilder, bool) {
	return reachable[*FormBuilder](s, ctx, kindForm, name)
}

// ReachableTable is a registered, included table.
func (s *PageBuilder) ReachableTable(ctx *Ctx, name string) (*TableBuilder, bool) {
	return reachable[*TableBuilder](s, ctx, kindTable, name)
}

// ReachableChart is a registered, included chart.
func (s *PageBuilder) ReachableChart(ctx *Ctx, name string) (*ChartBuilder, bool) {
	return reachable[*ChartBuilder](s, ctx, kindChart, name)
}

// ReachableStat is a registered, included stat.
func (s *PageBuilder) ReachableStat(ctx *Ctx, name string) (*StatBuilder, bool) {
	return reachable[*StatBuilder](s, ctx, kindStat, name)
}

// ReachableAction is a registered, included action that passes its Authorize check.
func (s *PageBuilder) ReachableAction(ctx *Ctx, name string) (*ActionBuilder, bool) {
	action, ok := reachable[*ActionBuilder](s, ctx, kindAction, name)
	if !ok || !action.IsAuthorized(ctx) {
		return nil, false
	}

	return action, true
}

// Forms are the registered forms, in registration order.
func (s *PageBuilder) Forms() []*FormBuilder { return s.order }

// Tables are the registered tables.
func (s *PageBuilder) Tables() map[string]*TableBuilder { return s.tables }

// Actions are the registered actions.
func (s *PageBuilder) Actions() map[string]*ActionBuilder { return s.actions }

// findField is the first field across the included forms the predicate accepts.
func findField[T Field](s *PageBuilder, matches func(T) bool) (T, bool) {
	for _, form := range s.order {
		if !form.Included(nil) {
			continue
		}
		found := findIn(form.children, func(v any) bool {
			f, ok := v.(T)

			return ok && matches(f)
		})
		if found != nil {
			return found.(T), true
		}
	}
	var zero T

	return zero, false
}

// findNamed is the field a field endpoint names: a dotted path from a
// top-level field (rows.product, a repeater row's field, row index left
// out), or a bare name, the first field so named. A name with a dot that is
// no path is looked up whole.
func findNamed[T Field](s *PageBuilder, name string, matches func(T) bool) (T, bool) {
	match := func(v any) bool {
		f, ok := v.(T)

		return ok && matches(f)
	}
	if strings.Contains(name, ".") {
		path := strings.Split(name, ".")
		for _, form := range s.order {
			if !form.Included(nil) {
				continue
			}
			for _, root := range form.children {
				if found := findPath(root, path, match); found != nil {
					return found.(T), true
				}
			}
		}
	}

	return findField(s, func(f T) bool { return f.FieldName() == name && matches(f) })
}

// findQueryableSelect is a select named name with a Query closure.
func (s *PageBuilder) findQueryableSelect(name string) (*SelectField, bool) {
	return findNamed(s, name, func(f *SelectField) bool { return f.searchFn != nil })
}

// findCreatableSelect is a select named name with a Creatable closure.
func (s *PageBuilder) findCreatableSelect(name string) (*SelectField, bool) {
	return findNamed(s, name, func(f *SelectField) bool { return f.createFn != nil })
}

// findDaterange is a daterange named name with a DisabledRanges closure.
func (s *PageBuilder) findDaterange(name string) (*DaterangeField, bool) {
	return findNamed(s, name, func(f *DaterangeField) bool { return f.rangesFn != nil })
}

// findRelation is a relation named name with a Query closure.
func (s *PageBuilder) findRelation(name string) (*RelationField, bool) {
	return findNamed(s, name, func(f *RelationField) bool { return f.queryFn != nil })
}

// findUpload is an upload field named name.
func (s *PageBuilder) findUpload(name string) (*UploadField, bool) {
	return findNamed(s, name, func(*UploadField) bool { return true })
}

// FindEmbed is the embed of a kind on a richtext named field.
func (s *PageBuilder) findEmbed(field, kind string) (*Embed, bool) {
	rt, ok := findField(s, func(f *RichtextField) bool { return f.FieldName() == field && f.FindEmbed(kind) != nil })
	if !ok {
		return nil, false
	}

	return rt.FindEmbed(kind), true
}

// findLiveRegion is a live region named name inside an included form.
func (s *PageBuilder) findLiveRegion(name string) (*LiveRegion, bool) {
	for _, form := range s.order {
		if !form.Included(nil) {
			continue
		}
		found := findIn(form.children, func(v any) bool {
			r, ok := v.(*LiveRegion)

			return ok && r.name == name
		})
		if found != nil {
			return found.(*LiveRegion), true
		}
	}

	return nil, false
}

var builtInKinds = []string{
	"boolean", "checkbox", "checkboxlist", "colorpicker", "date", "daterange", "datetime", "in", "keyvalue",
	"media", "number", "otp", "password", "radio", "relation", "repeater", "richtext", "select", "slider",
	"slug", "tags", "text", "textarea", "time", "togglebuttons", "upload",
}

// structuralKinds are the wire kinds that are not form fields.
var structuralKinds = []string{
	"action", "actionGroup", "aside", "badge", "chart", "collapsible", "displayAlert", "displayHtml",
	"displayImage", "displayKeyValue", "displayRichtext", "displayText", "displayValue", "divider",
	"dropdown", "flex", "form", "grid", "group", "icon", "list", "liveRegion", "localeSwitcher", "logo",
	"markdown", "mediaLibrary", "money", "navMenu", "notifications", "row", "section", "spacer", "stack",
	"stat", "table", "tabs", "unsavedIndicator", "userMenu",
}

// IsFieldKind is true for a wire kind that is a form field: built in, or any
// kind that is not a layout, display or widget kind (a Panel.Fields kind).
func IsFieldKind(kind string) bool {
	return slices.Contains(builtInKinds, kind) || !slices.Contains(structuralKinds, kind)
}
