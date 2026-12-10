package tables

import (
	querydata "go.feluqa.numerimondes.com/data"
	"go.feluqa.numerimondes.com/schemas"
	"go.laravel.com/model"
	"reflect"
)

// Context supplies display text for table tabs.
type Context interface{ Text(string) string }

// TabQuery scopes a table query in the caller context.
type TabQuery[C Context] func(ctx C, query any) (any, error)

// Tab is a predefined table tab: a named server-side query scope.
type Tab[C Context] struct {
	name, label, description string
	count                    bool
	tail                     map[string]any
	queryFn                  TabQuery[C]
}

// NewTab starts a table tab.
func NewTab[C Context](name string) *Tab[C] { return &Tab[C]{name: name, tail: map[string]any{}} }

// Name is the tab's name.
func (t *Tab[C]) Name() string { return t.name }

// Label is the display text; the name when unset.
func (t *Tab[C]) Label(label string) *Tab[C] {
	t.label = label

	return t
}

// Description is the subtitle under the page title while the tab is active.
func (t *Tab[C]) Description(text string) *Tab[C] {
	t.description = text

	return t
}

// Count shows a count badge.
func (t *Tab[C]) Count(state ...bool) *Tab[C] {
	t.count = len(state) == 0 || state[0]

	return t
}

// Query narrows the table query.
func (t *Tab[C]) Query(fn TabQuery[C]) *Tab[C] {
	t.queryFn = fn

	return t
}

// Icon is a Lucide icon, left (default) or right.
func (t *Tab[C]) Icon(name string, position ...string) *Tab[C] {
	t.tail["icon"] = schemas.IconValue(name, position)

	return t
}

// Tooltip is shown on hover.
func (t *Tab[C]) Tooltip(text string) *Tab[C] {
	t.tail["tooltip"] = text

	return t
}

// HasCount reports Count.
func (t *Tab[C]) HasCount() bool { return t.count }

// QueryClosure is the scope, nil for none.
func (t *Tab[C]) QueryClosure() TabQuery[C] { return t.queryFn }

// Wire implements Node.
func (t *Tab[C]) Wire(ctx C) (any, error) {
	label := t.label
	if label == "" {
		label = t.name
	}
	out := map[string]any{"name": t.name, "label": ctx.Text(label), "count": t.count}
	for k, v := range t.tail {
		out[k] = v
	}
	if tooltip, ok := out["tooltip"].(string); ok {
		out["tooltip"] = ctx.Text(tooltip)
	}
	if t.description != "" {
		out["description"] = ctx.Text(t.description)
	}

	return out, nil
}

// Scope narrows the tab with a typed model scope: rows whose key the scoped
// model query holds. Use it on TableFor[T] tables instead of Query.
func (t *Tab[C]) Scope[T any](scope func(q *model.Builder[T]) *model.Builder[T]) *Tab[C] {
	meta := ModelMetaOf(reflect.TypeFor[T]())

	return t.Query(func(_ C, query any) (any, error) {
		q, err := querydata.Query(query)
		if err != nil {
			return nil, err
		}

		return q.WhereIn(meta.Table+"."+meta.Key, model.Query[T]().Scope(scope).Select(meta.Key)), nil
	})
}
