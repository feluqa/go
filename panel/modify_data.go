package panel

import (
	"context"
	"fmt"
	actionspkg "go.feluqa.numerimondes.com/actions"
	formspkg "go.feluqa.numerimondes.com/forms"
	"maps"
	"reflect"
	"slices"

	"go.laravel.com/config"
	"go.laravel.com/db"
)

/* Page edits on a form or a table: beyond moving nodes, a host fills and saves
its own fields, adds columns and filters, and narrows or widens the query. */

// TableEdit is a table a page edit found by name.
type TableEdit struct{ *Spot }

// Table is the table named name.
func (v *View) Table(name string) *TableEdit { return &TableEdit{v.spot(kindTable, name)} }

func (t *TableEdit) table() (*TableBuilder, bool) {
	m, ok := t.find()
	if !ok {
		return nil, false
	}
	table, _ := m.Node.(*TableBuilder)

	return table, true
}

// Columns are the table's columns, by name.
func (t *TableEdit) Columns() *List[*Column] {
	return &List[*Column]{v: t.v, what: "column", name: (*Column).Name, access: func() ([]*Column, func([]*Column), bool) {
		table, ok := t.table()
		if !ok {
			return nil, nil, false
		}

		return table.AllColumns(), func(columns []*Column) { table.SetColumns(columns) }, true
	}}
}

// Filters are the table's filter fields, by name.
func (t *TableEdit) Filters() *List[Field] {
	return &List[Field]{v: t.v, what: "filter", name: Field.FieldName, access: func() ([]Field, func([]Field), bool) {
		table, ok := t.table()
		if !ok {
			return nil, nil, false
		}

		return table.filters, func(fields []Field) { table.filters = fields }, true
	}}
}

// HeaderActions are the actions above the table.
func (t *TableEdit) HeaderActions() *List[Node] { return t.actions("headerActions", "header action") }

// RowActions are the actions on each row.
func (t *TableEdit) RowActions() *List[Node] { return t.actions("rowActions", "row action") }

// BulkActions are the actions on the selected rows.
func (t *TableEdit) BulkActions() *List[Node] { return t.actions("bulkActions", "bulk action") }

func (t *TableEdit) actions(key, what string) *List[Node] {
	return nodeEntries(t.v, what, func() ([]any, func([]any), bool) {
		table, ok := t.table()
		if !ok {
			return nil, nil, false
		}

		return asList(table.Option(key)), func(items []any) { table.Set(key, items) }, true
	})
}

// ModifyQuery changes the table's base query (its Query): fn gets the query
// the package built, such as a *db.Query, and returns the one the table runs,
// e.g. with a join to the host's own table for a column it adds. A table with
// no Query (TableFor, a source) fails the request.
func (t *TableEdit) ModifyQuery(fn func(ctx *Ctx, query any) (any, error)) {
	table, ok := t.table()
	if !ok {
		return
	}
	base := table.queryFn
	if base == nil {
		t.v.fail("table %q has no Query to modify", table.Name())

		return
	}
	table.queryFn = func(ctx *Ctx) (any, error) {
		query, err := base(ctx)
		if err != nil {
			return nil, err
		}

		return fn(ctx, query)
	}
}

// FormEdit is a form a page edit found by name.
type FormEdit struct{ *Spot }

// Form is the form named name.
func (v *View) Form(name string) *FormEdit { return &FormEdit{v.spot(kindForm, name)} }

func (f *FormEdit) form() (*FormBuilder, bool) {
	m, ok := f.find()
	if !ok {
		return nil, false
	}
	form, _ := m.Node.(*FormBuilder)

	return form, true
}

// Fill adds values to the form's record: the values of the fields a host
// added, read from its own tables. The package's own values win.
func (f *FormEdit) Fill(values map[string]any) {
	if form, ok := f.form(); ok {
		// A copy: the record may be a map the package keeps beyond the request.
		form.record = maps.Clone(form.record)
		if form.record == nil {
			form.record = map[string]any{}
		}
		for key, value := range values {
			if _, taken := form.record[key]; !taken {
				form.record[key] = value
			}
		}
	}
}

// SubmitHook runs beside a form's own submit with the validated input, the
// host's fields included. An error stops the submit: Invalid(errs) answers 422.
type SubmitHook func(ctx *ActionCtx, in map[string]any) error

// BeforeSubmit runs hook before the form's own submit handler.
func (f *FormEdit) BeforeSubmit(hook SubmitHook) { f.wrapSubmit(hook, nil) }

// AfterSubmit runs hook after the form's own submit handler succeeded, e.g. to
// save the host's fields in its own table. With a database, the handler and
// the hooks share one transaction: a failing hook rolls the form's save back.
func (f *FormEdit) AfterSubmit(hook SubmitHook) { f.wrapSubmit(nil, hook) }

func (f *FormEdit) wrapSubmit(before, after SubmitHook) {
	form, ok := f.form()
	if !ok {
		return
	}
	if form.submit == nil {
		f.v.fail("form %q has no OnSubmit to hook into", form.name)

		return
	}
	submit := form.submit
	form.submit = func(actx *ActionCtx) (actionspkg.Outcome, error) {
		return inTransaction(actx, func(actx *ActionCtx) (actionspkg.Outcome, error) {
			if before != nil {
				if err := before(actx, maps.Clone(actx.Form)); err != nil {
					return nil, err
				}
			}
			out, err := submit(actx)
			if err != nil || after == nil {
				return out, err
			}

			return out, after(actx, maps.Clone(actx.Form))
		})
	}
}

// inTransaction runs fn in a database transaction with actx bound to it. An
// application with no database URL runs fn without one; with a database, a
// transaction that cannot begin fails the submit, so fn never runs outside the
// transaction it was promised.
func inTransaction(actx *ActionCtx, fn func(*ActionCtx) (actionspkg.Outcome, error)) (actionspkg.Outcome, error) {
	if !hasApplication(actx) {
		return fn(actx)
	}
	var out actionspkg.Outcome
	ran := false
	err := db.Transaction(actx, func(tx context.Context) error {
		ran = true
		ctx := *actx.Ctx
		ctx.Context = tx
		bound := *actx
		bound.Ctx = &ctx
		var err error
		out, err = fn(&bound)

		return err
	})
	if !ran && config.From(actx).Database.URL == "" {
		return fn(actx)
	}

	return out, err
}

// hasApplication reports a database handle on ctx: db.From panics without an
// application (a bare context in a unit test).
func hasApplication(ctx context.Context) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()

	return db.From(ctx) != nil
}

// formFieldNames are each form's top-level field names, to tell after the
// edits which fields a host added to a typed form.
func formFieldNames(ctx *Ctx, root any) map[*FormBuilder][]string {
	out := map[*FormBuilder][]string{}
	for _, m := range editTree(ctx).FindAll(&rootList{v: &View{root: root}}, func(n any) bool { _, ok := n.(*FormBuilder); return ok }) {
		form := m.Node.(*FormBuilder)
		for _, field := range topLevelFields(form.children) {
			out[form] = append(out[form], field.FieldName())
		}
	}

	return out
}

// markAddedFields records the fields the edits added to each form: a typed
// form's input type does not contain them, so validation and decoding omit them.
// A field the edits took out of a typed form fails: the package's handler
// would get its zero value and save it over the record's.
func markAddedFields(ctx *Ctx, before map[*FormBuilder][]string, root any) error {
	after := formFieldNames(ctx, root)
	for form, names := range before {
		for _, name := range names {
			if !slices.Contains(after[form], name) && form.inputHolds(name) {
				return fmt.Errorf("field %q is part of form %q's input (%s): an edit cannot take it out, or the form saves its zero value; move or wrap it instead", name, form.name, form.inputType)
			}
		}
	}
	for form, names := range after {
		if _, existed := before[form]; !existed {
			continue
		}
		for _, name := range names {
			if !slices.Contains(before[form], name) && !slices.Contains(form.added, name) {
				form.added = append(form.added, name)
			}
		}
	}

	return nil
}

// inputHolds reports a typed form whose input struct has a field named name.
func (f *FormBuilder) inputHolds(name string) bool {
	if f.inputType == nil || formspkg.Dereference(f.inputType).Kind() != reflect.Struct {
		return false
	}

	return slices.ContainsFunc(formspkg.StructFields(formspkg.Dereference(f.inputType)), func(sf formspkg.InputField) bool { return sf.Name == name })
}
