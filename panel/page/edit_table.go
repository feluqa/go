package page

import (
	formsview "go.feluqa.numerimondes.com/panel/dsl/forms"
	tableview "go.feluqa.numerimondes.com/panel/dsl/tables"
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/panel/request"
)

// TableEdit is a table a page edit found by name.
type TableEdit struct{ *Spot }

// Table is the table named name.
func (v *View) Table(name string) *TableEdit { return &TableEdit{v.spot(kindTable, name)} }

func (t *TableEdit) table() (*tableview.TableBuilder, bool) {
	m, ok := t.find()
	if !ok {
		return nil, false
	}
	table, _ := m.Node.(*tableview.TableBuilder)

	return table, true
}

// Columns are the table's columns, by name.
func (t *TableEdit) Columns() *List[*tableview.Column] {
	return &List[*tableview.Column]{v: t.v, what: "column", name: (*tableview.Column).Name, access: func() ([]*tableview.Column, func([]*tableview.Column), bool) {
		table, ok := t.table()
		if !ok {
			return nil, nil, false
		}

		return table.AllColumns(), func(columns []*tableview.Column) { table.SetColumns(columns) }, true
	}}
}

// Filters are the table's filter fields, by name.
func (t *TableEdit) Filters() *List[formsview.Field] {
	return &List[formsview.Field]{v: t.v, what: "filter", name: formsview.Field.FieldName, access: func() ([]formsview.Field, func([]formsview.Field), bool) {
		table, ok := t.table()
		if !ok {
			return nil, nil, false
		}

		return table.FilterItems, func(fields []formsview.Field) { table.FilterItems = fields }, true
	}}
}

// HeaderActions are the actions above the table.
func (t *TableEdit) HeaderActions() *List[wire.Node] {
	return t.actions("headerActions", "header action")
}

// RowActions are the actions on each row.
func (t *TableEdit) RowActions() *List[wire.Node] { return t.actions("rowActions", "row action") }

// BulkActions are the actions on the selected rows.
func (t *TableEdit) BulkActions() *List[wire.Node] { return t.actions("bulkActions", "bulk action") }

func (t *TableEdit) actions(key, what string) *List[wire.Node] {
	return nodeEntries(t.v, what, func() ([]any, func([]any), bool) {
		table, ok := t.table()
		if !ok {
			return nil, nil, false
		}

		return wire.AsList(table.Option(key)), func(items []any) { table.Set(key, items) }, true
	})
}

// ModifyQuery changes the table's base query (its Query): fn gets the query
// the package built, such as a *db.Query, and returns the one the table runs,
// e.g. with a join to the host's own table for a column it adds. A table with
// no Query (TableFor, a source) fails the request.
func (t *TableEdit) ModifyQuery(fn func(ctx *request.Ctx, query any) (any, error)) {
	table, ok := t.table()
	if !ok {
		return
	}
	base := table.QueryFn
	if base == nil {
		t.v.fail("table %q has no Query to modify", table.Name())

		return
	}
	table.QueryFn = func(ctx *request.Ctx) (any, error) {
		query, err := base(ctx)
		if err != nil {
			return nil, err
		}

		return fn(ctx, query)
	}
}
