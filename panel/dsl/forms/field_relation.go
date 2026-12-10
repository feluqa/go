package forms

import (
	"fmt"
	formspkg "go.feluqa.numerimondes.com/forms"

	"go.feluqa.numerimondes.com/panel/dsl/node"
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/panel/request"
)

// RelationQuery is the records a relation picks from: (deps) → a query the panel's driver runs.
type RelationQuery func(ctx *request.Ctx, deps map[string]string) (any, error)

// RelationCreate saves a creatable relation's mini-form and returns the new row
// (with its key and label column). deps are the declared parents as the browser sent them.
type RelationCreate func(ctx *request.Ctx, validated map[string]any, deps map[string]string) (map[string]any, error)

// RelationField picks a related record by key, searching its label column.
type RelationField struct {
	FieldBase[*RelationField]
	Affixes[*RelationField]
	formspkg.DatabaseRules[*RelationField]
	formspkg.Dependencies[*RelationField]
	QueryFn      RelationQuery
	limit        int
	createFn     RelationCreate
	createFields []Field
}

// Searchable is type-ahead over the relation-search endpoint.
func (f *RelationField) Searchable(state ...bool) *RelationField {
	return f.Set("searchable", node.Enabled(state))
}

// LabelKey is the column used as the display label (default "name").
func (f *RelationField) LabelKey(column string) *RelationField { return f.Set("labelKey", column) }

// Query is the records to pick from, searched and capped by the endpoint.
func (f *RelationField) Query(fn RelationQuery) *RelationField {
	f.QueryFn = fn

	return f
}

// SearchLimit caps how many rows the search endpoint returns (default 50).
func (f *RelationField) SearchLimit(max int) *RelationField {
	f.limit = max

	return f
}

// Creatable adds a "+ Create" mini-form; using saves the record, which becomes the value.
func (f *RelationField) Creatable(fields []Field, using RelationCreate) *RelationField {
	for _, field := range fields {
		if field.FieldName() == "deps" {
			panic(fmt.Sprintf("panel: relation %q: a Creatable field cannot be named \"deps\"", f.FieldName()))
		}
	}
	f.createFn = using
	f.createFields = fields

	return f
}

// QueryClosure is the relation query, nil when unset.
func (f *RelationField) QueryClosure() RelationQuery { return f.QueryFn }

// CreateClosure is the creatable save closure, nil when not creatable.
func (f *RelationField) CreateClosure() RelationCreate { return f.createFn }

// CreateFields are the creatable mini-form's fields.
func (f *RelationField) CreateFields() []Field { return f.createFields }

// LabelColumn is LabelKey, "name" when unset.
func (f *RelationField) LabelColumn() string {
	if key, ok := f.Opts["labelKey"].(string); ok && key != "" {
		return key
	}

	return "name"
}

// SearchLimitValue is SearchLimit, 50 when unset.
func (f *RelationField) SearchLimitValue() int {
	if f.limit > 0 {
		return f.limit
	}

	return defaultSearchLimit
}

// NewRelation creates a relation picker.
func NewRelation(name string) *RelationField {
	f := &RelationField{}
	build(f, &f.FieldBase, "relation", name, &f.Affixes, &f.DatabaseRules, &f.Dependencies)
	f.beforeWire = func(ctx *request.Ctx) error {
		if f.createFn != nil {
			f.Opts["create"] = map[string]any{"fields": wire.IncludedList(ctx, f.createFields)}
		}

		return nil
	}

	return f
}
