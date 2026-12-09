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

var (
	filtersInModes = []string{"modal", "inline", "aside"}
	filterWidths   = []string{"sm", "md", "lg", "full"}
)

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
// query through; they never reach the wire.
type TableBuilder struct {
	Gate[*TableBuilder]
	name           string
	columns        []*Column
	opts           map[string]any
	search         []string
	filters        []Field
	tabs           []*Tab
	filtersIn      string
	recordURL      func(row tablepkg.Row) string
	queryFn        TableQuery
	reorderFn      ReorderUsing
	perPage        int
	perPageOptions []int
	simple         bool
	source         *TableSource
	driver         any
	selects        []string
	model          *modelSource
	recordURLType  reflect.Type
}

// Table is a table, registered by name.
func (s *S) Table(name string) *TableBuilder {
	t := &TableBuilder{name: name, opts: map[string]any{}, perPage: 25, perPageOptions: []int{10, 25, 50, 100}}
	t.Gate.bind(t)

	return register(s, kindTable, s.tables, name, t)
}

// Name is the table's name.
func (t *TableBuilder) Name() string { return t.name }

// Set writes a key straight into the table options.
func (t *TableBuilder) Set(key string, value any) *TableBuilder {
	t.opts[key] = value

	return t
}

// Columns appends columns. On a TableFor table every column must be the
// model's (own, a JSON path into one, or relation.column) or Computed.
func (t *TableBuilder) Columns(columns ...*Column) *TableBuilder {
	t.bindModelColumns(columns)
	t.columns = append(t.columns, columns...)
	for _, col := range t.columns {
		if col.IsEditable() && col.onSave == nil {
			panic(fmt.Sprintf("panel: editable column %q requires OnSave", col.name))
		}
	}
	assertUniqueColumns(t.columns)
	assertStickyColumnsLead(t.columns)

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

// Searchable is the table-level search fields; unions with Column.Searchable.
func (t *TableBuilder) Searchable(fields ...string) *TableBuilder {
	t.search = fields

	return t.Set("searchable", fields)
}

// Filters are filter fields; a modal unless FiltersIn says otherwise.
func (t *TableBuilder) Filters(fields ...Field) *TableBuilder {
	for _, field := range fields {
		if sel, ok := field.(*SelectField); ok && sel.createFn != nil {
			panic(fmt.Sprintf("panel: table filter %q on table %q cannot use Creatable", field.FieldName(), t.name))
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
			panic(fmt.Sprintf("panel: duplicate tab name %q on table %q", tab.name, t.name))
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

// FiltersCollapsed starts the aside filters panel hidden.
func (t *TableBuilder) FiltersCollapsed(state ...bool) *TableBuilder {
	return t.Set("filtersCollapsed", flag(state))
}

// DeferFilters applies filters only on an explicit Apply.
func (t *TableBuilder) DeferFilters(state ...bool) *TableBuilder {
	return t.Set("deferFilters", flag(state))
}

// FiltersFormColumns is the filters form's grid columns (1-12).
func (t *TableBuilder) FiltersFormColumns(columns int) *TableBuilder {
	if columns < 1 || columns > 12 {
		panic(fmt.Sprintf("panel: invalid filters form columns %d; must be between 1 and 12", columns))
	}

	return t.Set("filtersFormColumns", columns)
}

// FiltersFormWidth is the filters modal width: SizeSm, SizeMd, SizeLg, SizeFull.
func (t *TableBuilder) FiltersFormWidth(width support.Size) *TableBuilder {
	return t.Set("filtersFormWidth", schemas.OneOf(string(width), filterWidths, "filters form width"))
}

// DefaultSort is the sort when the request has none (and the fallback for an unknown sort).
func (t *TableBuilder) DefaultSort(field string, dir ...support.SortDirection) *TableBuilder {
	return t.Set("defaultSort", map[string]any{"field": field, "dir": schemas.OneOf(orDefault(support.Strings(dir), "asc"), []string{"asc", "desc"}, "sort direction")})
}

// Poll refetches the rows every N seconds (at least 5).
func (t *TableBuilder) Poll(seconds int) *TableBuilder {
	if seconds < minPollSeconds {
		panic(fmt.Sprintf("panel: table poll interval must be at least %d seconds", minPollSeconds))
	}

	return t.Set("poll", seconds)
}

// GroupOpts tunes Groups.
type GroupOpts struct {
	Collapsible, Collapsed bool
}

// Groups groups contiguous rows by a column; needs DefaultSort(column) first.
func (t *TableBuilder) Groups(column string, opts ...GroupOpts) *TableBuilder {
	field, _ := t.DefaultSortSpec()
	if field != column {
		panic(fmt.Sprintf("panel: Groups(%q) requires DefaultSort(%q) first", column, column))
	}
	groups := map[string]any{"column": column}
	if len(opts) > 0 && (opts[0].Collapsible || opts[0].Collapsed) {
		groups["collapsible"] = true
	}
	if len(opts) > 0 && opts[0].Collapsed {
		groups["collapsed"] = true
	}

	return t.Set("groups", groups)
}

// Paginate is the default page size and the sizes offered.
func (t *TableBuilder) Paginate(perPage int, options ...int) *TableBuilder {
	t.perPage = perPage
	if len(options) > 0 {
		t.perPageOptions = options
	}

	return t
}

// SimplePagination pages without a total (no count query).
func (t *TableBuilder) SimplePagination(state ...bool) *TableBuilder {
	t.simple = flag(state)

	return t
}

// Embedded drops the toolbar and pagination footer, for a card.
func (t *TableBuilder) Embedded(state ...bool) *TableBuilder { return t.Set("embedded", flag(state)) }

// Toolbar shows or hides the search input and column toggle together.
func (t *TableBuilder) Toolbar(state ...bool) *TableBuilder {
	t.opts["searchInput"] = flag(state)

	return t.Set("columnToggle", flag(state))
}

// SearchInput shows or hides the search input.
func (t *TableBuilder) SearchInput(state ...bool) *TableBuilder {
	return t.Set("searchInput", flag(state))
}

// ColumnToggle shows or hides the column-visibility dropdown.
func (t *TableBuilder) ColumnToggle(state ...bool) *TableBuilder {
	return t.Set("columnToggle", flag(state))
}

// RowActions are per-row actions; wrap them in S.Dropdown to collapse into a menu.
func (t *TableBuilder) RowActions(actions ...Node) *TableBuilder {
	return t.Set("rowActions", toAnyList(actions))
}

// RowClick triggers the named row action on a row click.
func (t *TableBuilder) RowClick(action string) *TableBuilder { return t.Set("rowClick", action) }

// SearchPlaceholder is the search input placeholder.
func (t *TableBuilder) SearchPlaceholder(text string) *TableBuilder {
	return t.Set("searchPlaceholder", text)
}

// EmptyState is the empty-table message.
func (t *TableBuilder) EmptyState(heading string, rest ...string) *TableBuilder {
	state := map[string]any{"heading": heading}
	if len(rest) > 0 && rest[0] != "" {
		state["description"] = rest[0]
	}
	if len(rest) > 1 && rest[1] != "" {
		state["icon"] = rest[1]
	}

	return t.Set("emptyState", state)
}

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
	t.recordURL = func(row tablepkg.Row) string { return resolver(rowAs[T](row)) }

	return t.Set("recordUrl", true)
}

// OpenRecordURLInNewTab opens record URLs in a new tab.
func (t *TableBuilder) OpenRecordURLInNewTab(state ...bool) *TableBuilder {
	return t.Set("recordUrlNewTab", flag(state))
}

// Reorderable is drag-and-drop reordering persisted to a column, which becomes the default sort.
// Without using the driver writes each id's index to the column.
func (t *TableBuilder) Reorderable(column string, using ...ReorderUsing) *TableBuilder {
	if column == "" {
		column = "sort_order"
	}
	t.opts["reorder"] = map[string]any{"column": column}
	if _, ok := t.opts["defaultSort"]; !ok {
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
	options := copyMap(t.opts)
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
	pagination := map[string]any{"perPage": t.perPage, "options": t.perPageOptions}
	if t.simple {
		pagination["simple"] = true
	}
	options["pagination"] = pagination
	// The client shows the search input only for the table-level list, so a
	// column's Searchable joins it here: the input appears for what the server searches.
	if fields := t.SearchableFields(ctx); len(fields) > 0 {
		options["searchable"] = fields
	}
	options["name"] = t.name
	options["columns"] = columns

	return newNode("table", options, t.name, nil).Wire(ctx)
}

func (t *TableBuilder) actionChildren() []any {
	out := []any{}
	for _, key := range []string{"headerActions", "rowActions", "bulkActions"} {
		out = append(out, asList(t.opts[key])...)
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

// AllColumns are the declared columns.
func (t *TableBuilder) AllColumns() []*Column { return t.columns }

// VisibleColumns are the columns that reach the wire and the projection.
func (t *TableBuilder) VisibleColumns(ctx *Ctx) []*Column {
	out := []*Column{}
	for _, col := range t.columns {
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
		if len(col.group) > 0 {
			out = append(out, col.group...)
		} else {
			out = append(out, col)
		}
	}

	return out
}

// FindColumn is the declared column named name, a group child included.
func (t *TableBuilder) FindColumn(name string) *Column {
	for _, col := range t.columns {
		if col.name == name {
			return col
		}
		for _, child := range col.group {
			if child.name == name {
				return child
			}
		}
	}

	return nil
}

// SummarizedColumns are the visible leaf columns that declare Summarize.
func (t *TableBuilder) SummarizedColumns(ctx *Ctx) []*Column {
	out := []*Column{}
	for _, col := range t.VisibleLeafColumns(ctx) {
		if len(col.summaries) > 0 {
			out = append(out, col)
		}
	}

	return out
}

// SearchableFields are the table-level fields plus every visible searchable column.
func (t *TableBuilder) SearchableFields(ctx *Ctx) []string {
	out := append([]string{}, t.search...)
	add := func(name string) {
		if !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	for _, col := range t.VisibleColumns(ctx) {
		if len(col.group) == 0 {
			if col.IsSearchable() {
				add(col.name)
			}
			continue
		}
		for _, child := range col.group {
			if col.IsSearchable() || child.IsSearchable() {
				add(child.name)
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
			out = append(out, col.name)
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

// DefaultSortSpec is the default sort field and direction, "" when unset.
func (t *TableBuilder) DefaultSortSpec() (field, dir string) {
	spec, _ := t.opts["defaultSort"].(map[string]any)
	field, _ = spec["field"].(string)
	dir, _ = spec["dir"].(string)

	return field, dir
}

// ReorderColumn is the Reorderable column, "" when not reorderable.
func (t *TableBuilder) ReorderColumn() string {
	spec, _ := t.opts["reorder"].(map[string]any)
	column, _ := spec["column"].(string)

	return column
}

// GroupsColumn is the Groups column, "" when ungrouped.
func (t *TableBuilder) GroupsColumn() string {
	spec, _ := t.opts["groups"].(map[string]any)
	column, _ := spec["column"].(string)

	return column
}

// PerPage is the default page size and the allowed sizes.
func (t *TableBuilder) PerPage() (int, []int) { return t.perPage, t.perPageOptions }

// IsSimplePagination reports SimplePagination.
func (t *TableBuilder) IsSimplePagination() bool { return t.simple }

// Option reads one table option.
func (t *TableBuilder) Option(key string) any { return t.opts[key] }

// HasBulkAction reports an action named name reachable from the bulk actions,
// a group, dropdown or bulk modal included: only those may act on all matching rows.
func (t *TableBuilder) HasBulkAction(ctx *Ctx, name string) bool {
	return hasAction(ctx, asList(t.opts["bulkActions"]), name)
}

// HasHeaderOrBulkAction reports an action named name in the header or bulk actions.
func (t *TableBuilder) HasHeaderOrBulkAction(ctx *Ctx, name string) bool {
	return hasAction(ctx, append(asList(t.opts["headerActions"]), asList(t.opts["bulkActions"])...), name)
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
		names := []string{col.name}
		for _, child := range col.group {
			names = append(names, child.name)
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
		for _, child := range col.group {
			if child.sticky {
				panic(fmt.Sprintf("panel: column %q: Sticky goes on the group %q, not on its children", child.name, col.name))
			}
		}
		if col.sticky && !leading {
			panic(fmt.Sprintf("panel: column %q: sticky columns must come first", col.name))
		}
		leading = leading && col.sticky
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

// Selects adds columns the projection reads for closures (RecordURL, FormatUsing,
// TooltipUsing) without showing them; they never reach the browser.
func (t *TableBuilder) Selects(columns ...string) *TableBuilder {
	t.selects = append(t.selects, columns...)

	return t
}

// ExtraSelects are the Selects columns.
func (t *TableBuilder) ExtraSelects() []string { return t.selects }

// assertUntyped panics when a TableFor table is given what its model decides.
func (t *TableBuilder) assertUntyped(method, instead string) {
	if t.model != nil {
		panic(fmt.Sprintf("panel: table %q is S.TableFor[%s]: %s comes from %s", t.name, t.model.meta.Type, method, instead))
	}
}
