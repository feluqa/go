package tables

import (
	"fmt"
	actionspkg "go.feluqa.numerimondes.com/actions"
	actionview "go.feluqa.numerimondes.com/panel/dsl/actions"
	formsview "go.feluqa.numerimondes.com/panel/dsl/forms"
	"go.feluqa.numerimondes.com/panel/dsl/node"
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/panel/request"
	"go.feluqa.numerimondes.com/schemas"
	tablepkg "go.feluqa.numerimondes.com/tables"
	"reflect"
	"slices"
)

var filtersInModes = []string{"modal", "inline", "aside"}

// TableQuery builds the table's base query; the panel's driver runs it.
type TableQuery func(ctx *request.Ctx) (any, error)

// ReorderUsing replaces the default reorder write: the ids in their new order, the scoped query.
type ReorderUsing func(ctx *actionview.ActionCtx, ids []any, query any) (*actionspkg.Effects, error)

// TableBuilder is a table. Its query, tab and filter closures pass the driver's
// query through; they never reach the wire. Its pure definition (name, columns,
// options, pagination, search) lives in tables.TableBase; the request-aware
// wiring stays here.
type TableBuilder struct {
	node.Gate[*request.Ctx, *TableBuilder]
	tablepkg.TableBase[*TableBuilder, *Column]
	FilterItems   []formsview.Field
	TabItems      []*tablepkg.Tab[*request.Ctx]
	filtersIn     string
	recordURL     func(row tablepkg.Row) string
	QueryFn       TableQuery
	reorderFn     ReorderUsing
	source        *TableSource
	driver        any
	Model         *modelSource
	recordURLType reflect.Type
}

// Columns appends columns. On a TableFor table every column must be the
// model's (own, a JSON path into one, or relation.column) or Computed.
func (t *TableBuilder) Columns(columns ...*Column) *TableBuilder {
	t.bindModelColumns(columns)
	for _, col := range columns {
		if col.IsEditable() && col.onSave == nil {
			panic(fmt.Sprintf("panel: editable column %q requires OnSave", col.Name()))
		}
	}
	t.AddColumns(columns...)
	assertUniqueColumns(t.AllColumns())
	assertStickyColumnsLead(t.AllColumns())

	return t
}

// TextColumns appends text columns from name → label pairs, in the given order.
func (t *TableBuilder) TextColumns(pairs ...string) *TableBuilder {
	if len(pairs)%2 != 0 {
		panic("panel: TextColumns takes name, label pairs")
	}
	cols := []*Column{}
	for i := 0; i < len(pairs); i += 2 {
		cols = append(cols, Col(pairs[i]).Label(pairs[i+1]).Kind("text"))
	}

	return t.Columns(cols...)
}

// Filters are filter fields; a modal unless FiltersIn says otherwise.
func (t *TableBuilder) Filters(fields ...formsview.Field) *TableBuilder {
	for _, field := range fields {
		if sel, ok := field.(*formsview.SelectField); ok && sel.CreateFn != nil {
			panic(fmt.Sprintf("panel: table filter %q on table %q cannot use Creatable", field.FieldName(), t.Name()))
		}
	}
	t.FilterItems = fields
	if t.filtersIn == "" {
		t.filtersIn = "modal"
	}

	return t
}

// Tabs are the predefined tabs; the first is the default.
func (t *TableBuilder) Tabs(tabs ...*tablepkg.Tab[*request.Ctx]) *TableBuilder {
	seen := map[string]bool{}
	for _, tab := range tabs {
		if seen[tab.Name()] {
			panic(fmt.Sprintf("panel: duplicate tab name %q on table %q", tab.Name(), t.Name()))
		}
		seen[tab.Name()] = true
	}
	t.TabItems = tabs

	return t
}

// FiltersIn is where filters render: modal, inline, or an aside panel.
func (t *TableBuilder) FiltersIn(mode string) *TableBuilder {
	t.filtersIn = schemas.OneOf(mode, filtersInModes, "filters mode")

	return t
}

// RowActions are per-row actions; wrap them in PageBuilder.Dropdown to collapse into a menu.
func (t *TableBuilder) RowActions(actions ...wire.Node) *TableBuilder {
	return t.Set("rowActions", wire.ToAnyList(actions))
}

// RowClick triggers the named row action on a row click.
func (t *TableBuilder) RowClick(action string) *TableBuilder { return t.Set("rowClick", action) }

// HeaderActions are actions above the table, e.g. Create.
func (t *TableBuilder) HeaderActions(actions ...wire.Node) *TableBuilder {
	return t.Set("headerActions", wire.ToAnyList(actions))
}

// BulkActions are actions for checked rows.
func (t *TableBuilder) BulkActions(actions ...wire.Node) *TableBuilder {
	return t.Set("bulkActions", wire.ToAnyList(actions))
}

// RecordURL links each row to a URL: resolver takes the Row, or the model
// record on a TableFor table.
func (t *TableBuilder) RecordURL[T any](resolver func(row T) string) *TableBuilder {
	if typ := typedOn[T](); typ != nil {
		t.assertModel(typ, "RecordURL")
		t.recordURLType = typ
	}
	t.recordURL = func(row tablepkg.Row) string { return resolver(tablepkg.RecordAs[T](row)) }

	return t.Set("recordUrl", true)
}

// Reorderable is drag-and-drop reordering persisted to a column, which becomes the default sort.
// Without using the driver writes each id's index to the column.
func (t *TableBuilder) Reorderable(column string, using ...ReorderUsing) *TableBuilder {
	if column == "" {
		column = "sort_order"
	}
	t.Set("reorder", map[string]any{"column": column})
	if t.Option("defaultSort") == nil {
		t.DefaultSort(column, "asc")
	}
	if len(using) > 0 {
		t.reorderFn = using[0]
	}

	return t
}

// Query is the base query, a fresh one per call.
func (t *TableBuilder) Query(fn TableQuery) *TableBuilder {
	t.assertUntyped("Query", "Scope")
	t.QueryFn = fn

	return t
}

// Driver overrides the panel's query driver for this table.
func (t *TableBuilder) Driver(driver any) *TableBuilder {
	t.assertUntyped("Driver", "Scope")
	t.driver = driver

	return t
}

// DriverOverride is the per-table driver, nil for the panel's.
func (t *TableBuilder) DriverOverride() any { return t.driver }

// Wire implements Node.
func (t *TableBuilder) Wire(ctx *request.Ctx) (any, error) {
	t.assertModelNames()
	options := wire.CopyMap(t.Options())
	for _, key := range []string{"rowActions", "headerActions", "bulkActions"} {
		if list, ok := options[key]; ok {
			options[key] = wire.IncludedList(ctx, list)
		}
	}
	if len(t.FilterItems) > 0 {
		options["filters"] = wire.IncludedList(ctx, t.FilterItems)
		options["filtersIn"] = t.filtersIn
	}
	if len(t.TabItems) > 0 {
		options["tabs"] = t.TabItems
	}
	columns := []any{}
	for _, col := range t.VisibleColumns(ctx) {
		columns = append(columns, col)
	}
	perPage, perPageOptions := t.PerPage()
	pagination := map[string]any{"perPage": perPage, "options": perPageOptions}
	if t.IsSimplePagination() {
		pagination["simple"] = true
	}
	options["pagination"] = pagination
	// The client shows the search input only for the table-level list, so a
	// column's Searchable joins it here: the input appears for what the server searches.
	if fields := t.SearchableFields(ctx); len(fields) > 0 {
		options["searchable"] = fields
	}
	options["name"] = t.Name()
	options["columns"] = columns

	return wire.NewNamedNode("table", options, t.Name(), nil).Wire(ctx)
}

// ActionChildren returns nested action nodes for traversal and editing.
func (t *TableBuilder) ActionChildren() []any {
	out := []any{}
	for _, key := range []string{"headerActions", "rowActions", "bulkActions"} {
		out = append(out, wire.AsList(t.Option(key))...)
	}

	return out
}

// QueryClosure is the base query, nil when unset.
func (t *TableBuilder) QueryClosure() TableQuery { return t.QueryFn }

// ReorderClosure is the custom reorder write, nil for the default.
func (t *TableBuilder) ReorderClosure() ReorderUsing { return t.reorderFn }

// RecordURLResolver is RecordURL, nil when unset.
func (t *TableBuilder) RecordURLResolver() func(tablepkg.Row) string { return t.recordURL }

// TabList is the tabs.
func (t *TableBuilder) TabList() []*tablepkg.Tab[*request.Ctx] { return t.TabItems }

// FindTab is the tab named name.
func (t *TableBuilder) FindTab(name string) *tablepkg.Tab[*request.Ctx] {
	for _, tab := range t.TabItems {
		if tab.Name() == name {
			return tab
		}
	}

	return nil
}

// DefaultTab is the first tab, nil without tabs.
func (t *TableBuilder) DefaultTab() *tablepkg.Tab[*request.Ctx] {
	if len(t.TabItems) == 0 {
		return nil
	}

	return t.TabItems[0]
}

// FilterFields are the filter fields.
func (t *TableBuilder) FilterFields() []formsview.Field { return t.FilterItems }

// FindQueryableSelectFilter is an included filter select named name with a Query.
func (t *TableBuilder) FindQueryableSelectFilter(name string) *formsview.SelectField {
	for _, field := range t.FilterItems {
		if sel, ok := field.(*formsview.SelectField); ok && sel.Included(nil) && sel.FieldName() == name && sel.SearchFn != nil {
			return sel
		}
	}

	return nil
}

// VisibleColumns are the columns that reach the wire and the projection.
func (t *TableBuilder) VisibleColumns(ctx *request.Ctx) []*Column {
	out := []*Column{}
	for _, col := range t.AllColumns() {
		if col.IsVisible(ctx) {
			out = append(out, col)
		}
	}

	return out
}

// VisibleLeafColumns are the visible columns with each group replaced by its children.
func (t *TableBuilder) VisibleLeafColumns(ctx *request.Ctx) []*Column {
	out := []*Column{}
	for _, col := range t.VisibleColumns(ctx) {
		if len(col.GroupColumns()) > 0 {
			out = append(out, col.GroupColumns()...)
		} else {
			out = append(out, col)
		}
	}

	return out
}

// SummarizedColumns are the visible leaf columns that declare Summarize.
func (t *TableBuilder) SummarizedColumns(ctx *request.Ctx) []*Column {
	out := []*Column{}
	for _, col := range t.VisibleLeafColumns(ctx) {
		if len(col.Summaries()) > 0 {
			out = append(out, col)
		}
	}

	return out
}

// SearchableFields are the table-level fields plus every visible searchable column.
func (t *TableBuilder) SearchableFields(ctx *request.Ctx) []string {
	out := append([]string{}, t.SearchFields()...)
	add := func(name string) {
		if !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	for _, col := range t.VisibleColumns(ctx) {
		if len(col.GroupColumns()) == 0 {
			if col.IsSearchable() {
				add(col.Name())
			}
			continue
		}
		for _, child := range col.GroupColumns() {
			if col.IsSearchable() || child.IsSearchable() {
				add(child.Name())
			}
		}
	}

	return out
}

// IndividuallySearchableColumns are the visible columns with their own search input.
func (t *TableBuilder) IndividuallySearchableColumns(ctx *request.Ctx) []string {
	out := []string{}
	for _, col := range t.VisibleColumns(ctx) {
		if col.IsIndividuallySearchable() {
			out = append(out, col.Name())
		}
	}

	return out
}

// SortableColumns are the visible leaf columns that allow sorting.
func (t *TableBuilder) SortableColumns(ctx *request.Ctx) []*Column {
	out := []*Column{}
	for _, col := range t.VisibleLeafColumns(ctx) {
		if col.IsSortable() {
			out = append(out, col)
		}
	}

	return out
}

// HasBulkAction reports an action named name reachable from the bulk actions,
// a group, dropdown or bulk modal included: only those may act on all matching rows.
func (t *TableBuilder) HasBulkAction(ctx *request.Ctx, name string) bool {
	return hasAction(ctx, wire.AsList(t.Option("bulkActions")), name)
}

// HasHeaderOrBulkAction reports an action named name in the header or bulk actions.
func (t *TableBuilder) HasHeaderOrBulkAction(ctx *request.Ctx, name string) bool {
	return hasAction(ctx, append(wire.AsList(t.Option("headerActions")), wire.AsList(t.Option("bulkActions"))...), name)
}

func hasAction(ctx *request.Ctx, roots []any, name string) bool {
	pending := wire.IncludedList(ctx, roots)
	for len(pending) > 0 {
		node := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if a, ok := node.(*actionview.ActionBuilder); ok && a.Name() == name {
			return true
		}
		pending = append(pending, wire.IncludedList(ctx, formsview.ActionSearchChildren(node))...)
	}

	return false
}

func assertUniqueColumns(columns []*Column) {
	seen := map[string]bool{}
	for _, col := range columns {
		names := []string{col.Name()}
		for _, child := range col.GroupColumns() {
			names = append(names, child.Name())
		}
		for _, name := range names {
			if seen[name] {
				panic(fmt.Sprintf("panel: duplicate column name %q", name))
			}
			seen[name] = true
		}
	}
}

func assertStickyColumnsLead(columns []*Column) {
	leading := true
	for _, col := range columns {
		for _, child := range col.GroupColumns() {
			if child.IsSticky() {
				panic(fmt.Sprintf("panel: column %q: Sticky goes on the group %q, not on its children", child.Name(), col.Name()))
			}
		}
		if col.IsSticky() && !leading {
			panic(fmt.Sprintf("panel: column %q: sticky columns must come first", col.Name()))
		}
		leading = leading && col.IsSticky()
	}
}

// TableSource is the model a table reads: its table, key column and the columns it
// may select (a projection never reaches past them).
type TableSource struct {
	Table   string
	Key     string
	Columns []string
}

// Source binds the table to a model's table; PageBuilder.TableFor fills it from a struct.
func (t *TableBuilder) Source(src TableSource) *TableBuilder {
	t.assertUntyped("Source", "the model")
	if src.Key == "" {
		src.Key = "id"
	}
	t.source = &src

	return t
}

// SourceSpec is the bound model source, nil when the query closure decides alone.
func (t *TableBuilder) SourceSpec() *TableSource { return t.source }

// assertUntyped panics when a TableFor table is given what its model decides.
func (t *TableBuilder) assertUntyped(method, instead string) {
	if t.Model != nil {
		panic(fmt.Sprintf("panel: table %q is PageBuilder.TableFor[%s]: %s comes from %s", t.Name(), t.Model.Meta.Type, method, instead))
	}
}

// NewTable creates a table with no query or registered page endpoint.
func NewTable(name string) *TableBuilder {
	t := &TableBuilder{}
	t.TableBase = *tablepkg.NewTableBase[*TableBuilder, *Column](name, t)
	t.Gate.Bind(t)

	return t
}
