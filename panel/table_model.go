package panel

import (
	"context"
	"errors"
	"fmt"
	querydata "go.feluqa.numerimondes.com/data"
	supportformat "go.feluqa.numerimondes.com/support/format"
	"reflect"
	"slices"
	"strings"

	"go.feluqa.numerimondes.com/tables"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

/* A table bound to a go.laravel.com/model struct: S.TableFor[T]. The model
names the table, the key, the columns a projection may read and the relations
a dotted column reaches; Scope narrows every query the table runs. Callbacks
typed on T (FormatUsing, TooltipUsing, DescriptionUsing, RecordURL, OnSave,
RowAction, BulkAction) receive the record itself. */

// recordKey holds a row's typed record server-side; row projection never ships it.
const recordKey = "\x00record"

// modelSource is what TableFor binds: the model, its scope, and how to load
// typed records by key.
type modelSource struct {
	meta *tables.ModelMeta
	// scope is a func(*model.Builder[T]) *model.Builder[T], nil for none.
	scope any
	// query is the scoped base query as the driver reads it.
	query func() *db.Query
	// load reads the typed records with these keys (relations of related
	// columns eager-loaded), by supportformat.ToString(key).
	load func(ctx context.Context, keys []any) (map[string]any, error)
	// relations are the relations related columns read.
	relations []string
}

// TableFor is a table over model T, registered under name (default: T's table).
// Its source, key and driver come from the model; Scope narrows it.
func (s *S) TableFor[T any](name ...string) *TableBuilder {
	meta := tables.ModelMetaOf(reflect.TypeFor[T]())
	t := s.Table(orDefault(name, meta.Table))
	src := &modelSource{meta: meta}
	src.query = func() *db.Query { return builderFor[T](t).Select() }
	src.load = func(ctx context.Context, keys []any) (map[string]any, error) {
		return loadRecords[T](ctx, src, keys)
	}
	t.source = &TableSource{Table: meta.Table, Key: meta.Key, Columns: meta.Columns}
	t.queryFn = func(*Ctx) (any, error) { return src.query(), nil }
	t.driver = modelDriver{SQLDriver: querydata.SQLDriver{Key: meta.Key}, table: t}
	t.model = src

	return t
}

// Scope narrows every query of a TableFor[T] table: rows, counts, tabs,
// summaries, export, actions and inline edits. A second call replaces the first.
func (t *TableBuilder) Scope[T any](scope func(q *model.Builder[T]) *model.Builder[T]) *TableBuilder {
	t.assertModel(reflect.TypeFor[T](), "Scope")
	t.model.scope = scope

	return t
}

// builderFor is the table's model query with its scope applied.
func builderFor[T any](t *TableBuilder) *model.Builder[T] {
	b := model.Query[T]()
	if scope, ok := t.model.scope.(func(*model.Builder[T]) *model.Builder[T]); ok {
		b = b.Scope(scope)
	}

	return b
}

// TableModelQuery is the scoped model query of a TableFor[T] table, for hosts
// that need it outside a callback; it panics on any other table.
func TableModelQuery[T any](t *TableBuilder) *model.Builder[T] {
	t.assertModel(reflect.TypeFor[T](), "TableModelQuery")

	return builderFor[T](t)
}

func loadRecords[T any](ctx context.Context, src *modelSource, keys []any) (map[string]any, error) {
	out := map[string]any{}
	if len(keys) == 0 {
		return out, nil
	}
	q := model.Query[T]().WhereIn(src.meta.Key, keys)
	if len(src.relations) > 0 {
		q = q.With(src.relations...)
	}
	records, err := q.Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		key := reflect.ValueOf(record).FieldByIndex(src.meta.KeyIndex).Interface()
		out[supportformat.ToString(key)] = record
	}

	return out, nil
}

// assertModel panics unless the table is a TableFor over typ.
func (t *TableBuilder) assertModel(typ reflect.Type, method string) {
	if t.model == nil {
		panic(fmt.Sprintf("panel: table %q: %s takes %s, but the table is not S.TableFor[%[3]s]", t.name, method, typ))
	}
	if t.model.meta.Type != typ {
		panic(fmt.Sprintf("panel: table %q reads %s, but %s takes %s", t.name, t.model.meta.Type, method, typ))
	}
}

// bindModelColumns resolves each dotted column through the model's relations
// and checks every column exists; it panics on an unknown one.
func (t *TableBuilder) bindModelColumns(columns []*Column) {
	for _, col := range columns {
		t.bindModelColumns(col.group)
		if col.kind == "group" {
			continue
		}
		t.checkRowType(col)
		if t.model == nil || col.computed || col.related != nil {
			continue
		}
		if err := t.model.meta.Knows(col.name); err != nil {
			panic(fmt.Sprintf("panel: table %q column %q: %v", t.name, col.name, err))
		}
		head, _, _ := strings.Cut(col.name, ".")
		if t.model.meta.HasColumn(head) {
			continue
		}
		rel, _ := t.model.meta.RelatedColumn(col.name)
		col.related = rel
		if !slices.Contains(t.model.relations, rel.Relation) {
			t.model.relations = append(t.model.relations, rel.Relation)
		}
	}
}

// checkRowType: a callback typed on a record needs a TableFor of that record.
func (t *TableBuilder) checkRowType(col *Column) {
	if col.rowType == nil {
		return
	}
	if t.model == nil || t.model.meta.Type != col.rowType {
		panic(fmt.Sprintf("panel: table %q column %q: a callback takes %s, so the table must be S.TableFor[%[3]s]", t.name, col.name, col.rowType))
	}
}

// assertModelNames checks the names a TableFor table queries by: search,
// sort, group, selects and filters without FilterUsing.
func (t *TableBuilder) assertModelNames() {
	if t.model == nil {
		return
	}
	check := func(what, name string) {
		if name == "" || t.FindColumn(name) != nil {
			return
		}
		if err := t.model.meta.Knows(name); err != nil {
			panic(fmt.Sprintf("panel: table %q %s %q: %v", t.name, what, name, err))
		}
	}
	for _, name := range t.search {
		check("Searchable", name)
	}
	field, _ := t.DefaultSortSpec()
	check("DefaultSort", field)
	check("Groups", t.GroupsColumn())
	check("Reorderable", t.ReorderColumn())
	for _, name := range t.selects {
		check("Selects", name)
	}
	for _, filter := range t.filters {
		if filter.core().Filter() == nil {
			check("filter", filter.FieldName())
		}
	}
	for _, col := range t.columns {
		assertComputed(t.name, col)
	}
}

func assertComputed(table string, col *Column) {
	if !col.computed {
		return
	}
	fail := func(what string) {
		panic(fmt.Sprintf("panel: table %q column %q: a computed column is not in the query, so it can't be %s", table, col.name, what))
	}
	switch {
	case col.IsSortable() && col.sortUsing == nil && col.sortBy == "":
		fail("sortable without SortUsing or SortBy")
	case col.IsSearchable(), col.IsIndividuallySearchable():
		fail("searchable")
	case col.IsEditable():
		fail("edited inline")
	}
}

// typedRows reports a table whose shown rows need their typed record.
func (t *TableBuilder) typedRows() bool {
	if t.model == nil {
		return false
	}
	if t.recordURLType != nil {
		return true
	}
	var walk func([]*Column) bool
	walk = func(columns []*Column) bool {
		for _, col := range columns {
			if col.displayTyped || walk(col.group) {
				return true
			}
		}

		return false
	}

	return walk(t.columns)
}

// modelDriver is SQLDriver plus the typed records of the rows it reads, when
// the window asks for them: one keyed query per page, never one per row.
type modelDriver struct {
	querydata.SQLDriver
	table *TableBuilder
}

// Rows implements querydata.QueryDriver.
func (d modelDriver) Rows(ctx context.Context, query any, window querydata.Window) ([]tables.Row, error) {
	rows, err := d.SQLDriver.Rows(ctx, query, window)
	if err != nil || !window.Records {
		return rows, err
	}
	keys := []any{}
	for _, row := range rows {
		if key := row[d.KeyName()]; key != nil {
			keys = append(keys, key)
		}
	}
	records, err := d.table.model.load(ctx, keys)
	if err != nil {
		return nil, err
	}
	kept := rows[:0]
	for _, row := range rows {
		// A row deleted between the two reads is dropped, never zero-filled.
		if record, ok := records[supportformat.ToString(row[d.KeyName()])]; ok {
			row[recordKey] = record
			kept = append(kept, row)
		}
	}

	return kept, nil
}

// rowAs is the row as a callback typed on T takes it: the map itself for Row,
// else the typed record the driver attached.
func rowAs[T any](row tables.Row) T {
	if same, ok := any(row).(T); ok {
		return same
	}
	record, ok := row[recordKey].(T)
	if !ok {
		panic(fmt.Sprintf("panel: no %s record on this row; typed callbacks need S.TableFor[%[1]s]", reflect.TypeFor[T]()))
	}

	return record
}

// typedOn is T's type when a callback is typed on a record, nil for Row.
func typedOn[T any]() reflect.Type {
	if reflect.TypeFor[T]() == reflect.TypeFor[tables.Row]() {
		return nil
	}

	return reflect.TypeFor[T]()
}

// notFoundRecord maps a missing record to the 404 a stale or foreign key gets.
func notFoundRecord(err error) error {
	var missing *db.NotFoundError
	if errors.As(err, &missing) {
		return notFound("Record not found.")
	}

	return err
}

// Scope narrows the tab with a typed model scope: rows whose key the scoped
// model query holds. Use it on TableFor[T] tables instead of Query.
func (t *Tab) Scope[T any](scope func(q *model.Builder[T]) *model.Builder[T]) *Tab {
	meta := tables.ModelMetaOf(reflect.TypeFor[T]())

	return t.Query(func(_ *Ctx, query any) (any, error) {
		q, err := querydata.Query(query)
		if err != nil {
			return nil, err
		}

		return q.WhereIn(meta.Table+"."+meta.Key, model.Query[T]().Scope(scope).Select(meta.Key)), nil
	})
}
