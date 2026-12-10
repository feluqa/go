package panel

import (
	"fmt"
	actionspkg "go.feluqa.numerimondes.com/actions"
	"go.feluqa.numerimondes.com/schemas"
	"go.feluqa.numerimondes.com/support"
	tablepkg "go.feluqa.numerimondes.com/tables"
	"reflect"
	"slices"
)

var filtersInModes = []string{"modal", "inline", "aside"}

// TableQuery builds the table's base query; the panel's driver runs it.
type TableQuery func(ctx *Ctx) (any, error)

// TabQuery scopes a table query to a tab.
type TabQuery func(ctx *Ctx, query any) (any, error)

// ReorderUsing replaces the default reorder write: the ids in their new order, the scoped query.
type ReorderUsing func(ctx *ActionCtx, ids []any, query any) (*actionspkg.Effects, error)

// Tab is a predefined table tab: a named server-side query scope.
type Tab struct {
	name, label, description string
	count                    bool
	tail                     map[string]any
	queryFn                  TabQuery
}

// NewTab starts a table tab.
func NewTab(name string) *Tab { return &Tab{name: name, tail: map[string]any{}} }

// Name is the tab's name.
func (t *Tab) Name() string { return t.name }

// Label is the display text; the name when unset.
func (t *Tab) Label(label string) *Tab {
	t.label = label

	return t
}

// Description is the subtitle under the page title while the tab is active.
func (t *Tab) Description(text string) *Tab {
	t.description = text

	return t
}

// Count shows a count badge.
func (t *Tab) Count(state ...bool) *Tab {
	t.count = flag(state)

	return t
}

// Query narrows the table query.
func (t *Tab) Query(fn TabQuery) *Tab {
	t.queryFn = fn

	return t
}

// Icon is a Lucide icon, left (default) or right.
func (t *Tab) Icon(name string, position ...string) *Tab {
	t.tail["icon"] = schemas.IconValue(name, position)

	return t
}

// Tooltip is shown on hover.
func (t *Tab) Tooltip(text string) *Tab {
	t.tail["tooltip"] = text

	return t
}

// HasCount reports Count.
func (t *Tab) HasCount() bool { return t.count }

// QueryClosure is the scope, nil for none.
func (t *Tab) QueryClosure() TabQuery { return t.queryFn }

// Wire implements Node.
func (t *Tab) Wire(ctx *Ctx) (any, error) {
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
	setIf(out, "description", ctx.Text(t.description))

	return out, nil
}

// TableBuilder is a table. Its query, tab and filter closures pass the driver's
// query through; they never reach the wire. Its pure definition (name, columns,
// options, pagination, search) lives in tables.TableBase; the request-aware
// wiring stays here.
type TableBuilder struct {
	Gate[*TableBuilder]
	tablepkg.TableBase[*TableBuilder, *Column]
	filters        []Field
	tabs           []*Tab
	filtersIn      string
	recordURL      func(row tablepkg.Row) string
	queryFn        TableQuery
	reorderFn      ReorderUsing
	source         *TableSource
	driver         any
	model          *modelSource
	recordURLType  reflect.Type
}

// Table is a table, registered by name.
func (s *S) Table(name string) *TableBuilder {
	t := &TableBuilder{}
	t.TableBase = *tablepkg.NewTableBase[*TableBuilder, *Column](name, t)
	t.Gate.bind(t)

	return register(s, kindTable, s.tables, name, t)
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
func (t *TableBuilder) Filters(fields ...Field) *TableBuilder {
	for _, field := range fields {
		if sel, ok := field.(*SelectField); ok && sel.createFn != nil {
			panic(fmt.Sprintf("panel: table filter %q on table %q cannot use Creatable", field.FieldName(), t.Name()))
		}
	}
	t.filters = fields
	if t.filtersIn == "" {
		t.filtersIn = "modal"
	}

	return t
}

// Tabs are the predefined tabs; the first is the default.
func (t *TableBuilder) Tabs(tabs ...*Tab) *TableBuilder {
	seen := map[string]bool{}
	for _, tab := range tabs {
		if seen[tab.name] {
			panic(fmt.Sprintf("panel: duplicate tab name %q on table %q", tab.name, t.Name()))
		}
		seen[tab.name] = true
	}
	t.tabs = tabs

	return t
}

// FiltersIn is where filters render: modal, inline, or an aside panel.
func (t *TableBuilder) FiltersIn(mode string) *TableBuilder {
	t.filtersIn = schemas.OneOf(mode, filtersInModes, "filters mode")

	return t
}

// RowActions are per-row actions; wrap them in S.Dropdown to collapse into a menu.
func (t *TableBuilder) RowActions(actions ...Node) *TableBuilder {
	return t.Set("rowActions", toAnyList(actions))
}

// RowClick triggers the named row action on a row click.
func (t *TableBuilder) RowClick(action string) *TableBuilder { return t.Set("rowClick", action) }

// HeaderActions are actions above the table, e.g. Create.
func (t *TableBuilder) HeaderActions(actions ...Node) *TableBuilder {
	return t.Set("headerActions", toAnyList(actions))
}

// BulkActions are actions for checked rows.
func (t *TableBuilder) BulkActions(actions ...Node) *TableBuilder {
	return t.Set("bulkActions", toAnyList(actions))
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
	t.queryFn = fn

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
func (t *TableBuilder) Wire(ctx *Ctx) (any, error) {
	t.assertModelNames()
	options := copyMap(t.Options())
	for _, key := range []string{"rowActions", "headerActions", "bulkActions"} {
		if list, ok := options[key]; ok {
			options[key] = includedList(ctx, list)
		}
	}
	if len(t.filters) > 0 {
		options["filters"] = includedList(ctx, t.filters)
		options["filtersIn"] = t.filtersIn
	}
	if len(t.tabs) > 0 {
		options["tabs"] = t.tabs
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

	return newNode("table", options, t.Name(), nil).Wire(ctx)
}

func (t *TableBuilder) actionChildren() []any {
	out := []any{}
	for _, key := range []string{"headerActions", "rowActions", "bulkActions"} {
		out = append(out, asList(t.Option(key))...)
	}

	return out
}

// QueryClosure is the base query, nil when unset.
func (t *TableBuilder) QueryClosure() TableQuery { return t.queryFn }

// ReorderClosure is the custom reorder write, nil for the default.
func (t *TableBuilder) ReorderClosure() ReorderUsing { return t.reorderFn }

// RecordURLResolver is RecordURL, nil when unset.
func (t *TableBuilder) RecordURLResolver() func(tablepkg.Row) string { return t.recordURL }

// TabList is the tabs.
func (t *TableBuilder) TabList() []*Tab { return t.tabs }

// FindTab is the tab named name.
func (t *TableBuilder) FindTab(name string) *Tab {
	for _, tab := range t.tabs {
		if tab.name == name {
			return tab
		}
	}

	return nil
}

// DefaultTab is the first tab, nil without tabs.
func (t *TableBuilder) DefaultTab() *Tab {
	if len(t.tabs) == 0 {
		return nil
	}

	return t.tabs[0]
}

// FilterFields are the filter fields.
func (t *TableBuilder) FilterFields() []Field { return t.filters }

// FindQueryableSelectFilter is an included filter select named name with a Query.
func (t *TableBuilder) FindQueryableSelectFilter(name string) *SelectField {
	for _, field := range t.filters {
		if sel, ok := field.(*SelectField); ok && sel.included(nil) && sel.name == name && sel.searchFn != nil {
			return sel
		}
	}

	return nil
}

// VisibleColumns are the columns that reach the wire and the projection.
func (t *TableBuilder) VisibleColumns(ctx *Ctx) []*Column {
	out := []*Column{}
	for _, col := range t.AllColumns() {
		if col.IsVisible(ctx) {
			out = append(out, col)
		}
	}

	return out
}

// VisibleLeafColumns are the visible columns with each group replaced by its children.
func (t *TableBuilder) VisibleLeafColumns(ctx *Ctx) []*Column {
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
func (t *TableBuilder) SummarizedColumns(ctx *Ctx) []*Column {
	out := []*Column{}
	for _, col := range t.VisibleLeafColumns(ctx) {
		if len(col.Summaries()) > 0 {
			out = append(out, col)
		}
	}

	return out
}

// SearchableFields are the table-level fields plus every visible searchable column.
func (t *TableBuilder) SearchableFields(ctx *Ctx) []string {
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
func (t *TableBuilder) IndividuallySearchableColumns(ctx *Ctx) []string {
	out := []string{}
	for _, col := range t.VisibleColumns(ctx) {
		if col.IsIndividuallySearchable() {
			out = append(out, col.Name())
		}
	}

	return out
}

// SortableColumns are the visible leaf columns that allow sorting.
func (t *TableBuilder) SortableColumns(ctx *Ctx) []*Column {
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
func (t *TableBuilder) HasBulkAction(ctx *Ctx, name string) bool {
	return hasAction(ctx, asList(t.Option("bulkActions")), name)
}

// HasHeaderOrBulkAction reports an action named name in the header or bulk actions.
func (t *TableBuilder) HasHeaderOrBulkAction(ctx *Ctx, name string) bool {
	return hasAction(ctx, append(asList(t.Option("headerActions")), asList(t.Option("bulkActions"))...), name)
}

func hasAction(ctx *Ctx, roots []any, name string) bool {
	pending := includedList(ctx, roots)
	for len(pending) > 0 {
		node := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if a, ok := node.(*ActionBuilder); ok && a.name == name {
			return true
		}
		pending = append(pending, includedList(ctx, actionSearchChildren(node))...)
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

// Source binds the table to a model's table; S.TableFor fills it from a struct.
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
	if t.model != nil {
		panic(fmt.Sprintf("panel: table %q is S.TableFor[%s]: %s comes from %s", t.Name(), t.model.meta.Type, method, instead))
	}
}
