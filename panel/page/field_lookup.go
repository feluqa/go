package page

import (
	"fmt"
	actionview "go.feluqa.numerimondes.com/panel/dsl/actions"
	formsview "go.feluqa.numerimondes.com/panel/dsl/forms"
	tableview "go.feluqa.numerimondes.com/panel/dsl/tables"
	widgetview "go.feluqa.numerimondes.com/panel/dsl/widgets"
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/panel/request"

	"strings"
)

// Field instantiates a custom kind from Panel.Fields, e.g. s.Field("rating", "score").
func (s *PageBuilder) Field(kind, name string) formsview.Field {
	if s.ctx != nil && s.ctx.LookupField != nil {
		if field, ok := s.ctx.LookupField(kind, name).(formsview.Field); ok && field != nil {
			return field
		}
	}
	panic(fmt.Sprintf("panel: unknown field kind %q: declare it in Panel.Fields", kind))
}

// reachable is an entity that exists for this request: registered and not when(false).
// Of same-named registrations the included one wins, whatever the registration
// order; checkNames keeps two included ones off a page.
func reachable[T wire.Includer](s *PageBuilder, ctx *request.Ctx, kind, name string) (T, bool) {
	var zero T
	for _, entity := range s.named[kind+":"+name] {
		if typed, ok := entity.(T); ok && entity.Included(ctx) {
			return typed, true
		}
	}

	return zero, false
}

// ReachableForm is a registered, included form.
func (s *PageBuilder) ReachableForm(ctx *request.Ctx, name string) (*formsview.FormBuilder, bool) {
	return reachable[*formsview.FormBuilder](s, ctx, kindForm, name)
}

// ReachableTable is a registered, included table.
func (s *PageBuilder) ReachableTable(ctx *request.Ctx, name string) (*tableview.TableBuilder, bool) {
	return reachable[*tableview.TableBuilder](s, ctx, kindTable, name)
}

// ReachableChart is a registered, included chart.
func (s *PageBuilder) ReachableChart(ctx *request.Ctx, name string) (*widgetview.ChartBuilder[formsview.Field], bool) {
	return reachable[*widgetview.ChartBuilder[formsview.Field]](s, ctx, kindChart, name)
}

// ReachableStat is a registered, included stat.
func (s *PageBuilder) ReachableStat(ctx *request.Ctx, name string) (*widgetview.StatBuilder[formsview.Field], bool) {
	return reachable[*widgetview.StatBuilder[formsview.Field]](s, ctx, kindStat, name)
}

// ReachableAction is a registered, included action that passes its Authorize check.
func (s *PageBuilder) ReachableAction(ctx *request.Ctx, name string) (*actionview.ActionBuilder, bool) {
	action, ok := reachable[*actionview.ActionBuilder](s, ctx, kindAction, name)
	if !ok || !action.IsAuthorized(ctx) {
		return nil, false
	}

	return action, true
}

// Forms are the registered forms, in registration order.
func (s *PageBuilder) Forms() []*formsview.FormBuilder { return s.order }

// Tables are the registered tables.
func (s *PageBuilder) Tables() map[string]*tableview.TableBuilder { return s.tables }

// Actions are the registered actions.
func (s *PageBuilder) Actions() map[string]*actionview.ActionBuilder { return s.actions }

// findField is the first field across the included forms the predicate accepts.
func findField[T formsview.Field](s *PageBuilder, matches func(T) bool) (T, bool) {
	for _, form := range s.order {
		if !form.Included(nil) {
			continue
		}
		found := formsview.FindIn(form.Children, func(v any) bool {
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
func findNamed[T formsview.Field](s *PageBuilder, name string, matches func(T) bool) (T, bool) {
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
			for _, root := range form.Children {
				if found := formsview.FindPath(root, path, match); found != nil {
					return found.(T), true
				}
			}
		}
	}

	return findField(s, func(f T) bool { return f.FieldName() == name && matches(f) })
}

// findQueryableSelect is a select named name with a Query closure.
func (s *PageBuilder) FindQueryableSelect(name string) (*formsview.SelectField, bool) {
	return findNamed(s, name, func(f *formsview.SelectField) bool { return f.SearchFn != nil })
}

// findCreatableSelect is a select named name with a Creatable closure.
func (s *PageBuilder) FindCreatableSelect(name string) (*formsview.SelectField, bool) {
	return findNamed(s, name, func(f *formsview.SelectField) bool { return f.CreateFn != nil })
}

// findDaterange is a daterange named name with a DisabledRanges closure.
func (s *PageBuilder) FindDaterange(name string) (*formsview.DaterangeField, bool) {
	return findNamed(s, name, func(f *formsview.DaterangeField) bool { return f.RangesFn != nil })
}

// findRelation is a relation named name with a Query closure.
func (s *PageBuilder) FindRelation(name string) (*formsview.RelationField, bool) {
	return findNamed(s, name, func(f *formsview.RelationField) bool { return f.QueryFn != nil })
}

// findUpload is an upload field named name.
func (s *PageBuilder) FindUpload(name string) (*formsview.UploadField, bool) {
	return findNamed(s, name, func(*formsview.UploadField) bool { return true })
}

// FindEmbed is the embed of a kind on a richtext named field.
func (s *PageBuilder) FindEmbed(field, kind string) (*formsview.Embed, bool) {
	rt, ok := findField(s, func(f *formsview.RichtextField) bool { return f.FieldName() == field && f.FindEmbed(kind) != nil })
	if !ok {
		return nil, false
	}

	return rt.FindEmbed(kind), true
}

// findLiveRegion is a live region named name inside an included form.
func (s *PageBuilder) FindLiveRegion(name string) (*LiveRegion, bool) {
	for _, form := range s.order {
		if !form.Included(nil) {
			continue
		}
		found := formsview.FindIn(form.Children, func(v any) bool {
			r, ok := v.(*LiveRegion)

			return ok && r.name == name
		})
		if found != nil {
			return found.(*LiveRegion), true
		}
	}

	return nil, false
}
