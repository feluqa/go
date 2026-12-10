package tables

import (
	"fmt"

	"go.feluqa.numerimondes.com/schemas"
	"go.feluqa.numerimondes.com/support"
)

var tableFilterWidths = []string{"sm", "md", "lg", "full"}

const tableMinPollSeconds = 5

// GroupOpts tunes Groups.
type GroupOpts struct {
	Collapsible, Collapsed bool
}

// TableBase is the pure state of a table plus its fluent methods: name,
// columns, search, pagination and the option bag. The fluent methods return
// the owning builder F, so a host package embeds the core and keeps its
// request-aware parts (query, filters, tabs, wire) beside it. C is the host's
// column type; its core is ColumnCore.
type TableBase[F any, C any] struct {
	self           F
	name           string
	columns        []C
	opts           map[string]any
	search         []string
	perPage        int
	perPageOptions []int
	simple         bool
	selects        []string
}

// NewTableBase starts a pure table core for the builder self.
func NewTableBase[F any, C any](name string, self F) *TableBase[F, C] {
	return &TableBase[F, C]{
		self:           self,
		name:           name,
		opts:           map[string]any{},
		perPage:        25,
		perPageOptions: []int{10, 25, 50, 100},
	}
}

// Name is the table's name.
func (t *TableBase[F, C]) Name() string { return t.name }

// Set writes a key straight into the table options.
func (t *TableBase[F, C]) Set(key string, value any) F {
	t.opts[key] = value

	return t.self
}

// Options are the table options, live: hosts may read and edit them.
func (t *TableBase[F, C]) Options() map[string]any { return t.opts }

// Option reads one table option.
func (t *TableBase[F, C]) Option(key string) any { return t.opts[key] }

// AddColumns appends columns and checks the order invariants: unique names and
// sticky columns leading the list.
func (t *TableBase[F, C]) AddColumns(columns ...C) F {
	t.columns = append(t.columns, columns...)

	return t.self
}

// SetColumns replaces the column list.
func (t *TableBase[F, C]) SetColumns(columns []C) F {
	t.columns = columns

	return t.self
}

// AllColumns are the declared columns.
func (t *TableBase[F, C]) AllColumns() []C { return t.columns }

// Searchable is the table-level search fields; unions with the columns' Searchable.
func (t *TableBase[F, C]) Searchable(fields ...string) F {
	t.search = fields

	return t.Set("searchable", fields)
}

// SearchFields are the table-level search fields.
func (t *TableBase[F, C]) SearchFields() []string { return t.search }

// FiltersCollapsed starts the aside filters panel hidden.
func (t *TableBase[F, C]) FiltersCollapsed(state ...bool) F {
	return t.Set("filtersCollapsed", tableFlag(state))
}

// DeferFilters applies filters only on an explicit Apply.
func (t *TableBase[F, C]) DeferFilters(state ...bool) F {
	return t.Set("deferFilters", tableFlag(state))
}

// FiltersFormColumns is the filters form's grid columns (1-12).
func (t *TableBase[F, C]) FiltersFormColumns(columns int) F {
	if columns < 1 || columns > 12 {
		panic(fmt.Sprintf("panel: invalid filters form columns %d; must be between 1 and 12", columns))
	}

	return t.Set("filtersFormColumns", columns)
}

// FiltersFormWidth is the filters modal width: SizeSm, SizeMd, SizeLg, SizeFull.
func (t *TableBase[F, C]) FiltersFormWidth(width support.Size) F {
	return t.Set("filtersFormWidth", schemas.OneOf(string(width), tableFilterWidths, "filters form width"))
}

// DefaultSort is the sort when the request has none (and the fallback for an unknown sort).
func (t *TableBase[F, C]) DefaultSort(field string, dir ...support.SortDirection) F {
	return t.Set("defaultSort", map[string]any{"field": field, "dir": schemas.OneOf(tableStrOr(support.Strings(dir), "asc"), []string{"asc", "desc"}, "sort direction")})
}

// Poll refetches the rows every N seconds (at least 5).
func (t *TableBase[F, C]) Poll(seconds int) F {
	if seconds < tableMinPollSeconds {
		panic(fmt.Sprintf("panel: table poll interval must be at least %d seconds", tableMinPollSeconds))
	}

	return t.Set("poll", seconds)
}

// Groups groups contiguous rows by a column; needs DefaultSort(column) first.
func (t *TableBase[F, C]) Groups(column string, opts ...GroupOpts) F {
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
func (t *TableBase[F, C]) Paginate(perPage int, options ...int) F {
	t.perPage = perPage
	if len(options) > 0 {
		t.perPageOptions = options
	}

	return t.self
}

// SimplePagination pages without a total (no count query).
func (t *TableBase[F, C]) SimplePagination(state ...bool) F {
	t.simple = tableFlag(state)

	return t.self
}

// Embedded drops the toolbar and pagination footer, for a card.
func (t *TableBase[F, C]) Embedded(state ...bool) F { return t.Set("embedded", tableFlag(state)) }

// Toolbar shows or hides the search input and column toggle together.
func (t *TableBase[F, C]) Toolbar(state ...bool) F {
	t.opts["searchInput"] = tableFlag(state)

	return t.Set("columnToggle", tableFlag(state))
}

// SearchInput shows or hides the search input.
func (t *TableBase[F, C]) SearchInput(state ...bool) F {
	return t.Set("searchInput", tableFlag(state))
}

// ColumnToggle shows or hides the column-visibility dropdown.
func (t *TableBase[F, C]) ColumnToggle(state ...bool) F {
	return t.Set("columnToggle", tableFlag(state))
}

// SearchPlaceholder is the search input placeholder.
func (t *TableBase[F, C]) SearchPlaceholder(text string) F {
	return t.Set("searchPlaceholder", text)
}

// EmptyState is the empty-table message.
func (t *TableBase[F, C]) EmptyState(heading string, rest ...string) F {
	state := map[string]any{"heading": heading}
	if len(rest) > 0 && rest[0] != "" {
		state["description"] = rest[0]
	}
	if len(rest) > 1 && rest[1] != "" {
		state["icon"] = rest[1]
	}

	return t.Set("emptyState", state)
}

// OpenRecordURLInNewTab opens record URLs in a new tab.
func (t *TableBase[F, C]) OpenRecordURLInNewTab(state ...bool) F {
	return t.Set("recordUrlNewTab", tableFlag(state))
}

// Selects adds columns the projection reads for host closures without showing
// them; they never reach the browser.
func (t *TableBase[F, C]) Selects(columns ...string) F {
	t.selects = append(t.selects, columns...)

	return t.self
}

// ExtraSelects are the Selects columns.
func (t *TableBase[F, C]) ExtraSelects() []string { return t.selects }

// FindColumn is the declared column named name, a group child included.
func (t *TableBase[F, C]) FindColumn(name string) C {
	var zero C
	for _, col := range t.columns {
		if colName(col) == name {
			return col
		}
		for _, child := range colChildren(col) {
			if colName(child) == name {
				return child
			}
		}
	}

	return zero
}

// DefaultSortSpec is the default sort field and direction, "" when unset.
func (t *TableBase[F, C]) DefaultSortSpec() (field, dir string) {
	spec, _ := t.opts["defaultSort"].(map[string]any)
	field, _ = spec["field"].(string)
	dir, _ = spec["dir"].(string)

	return field, dir
}

// ReorderColumn is the Reorderable column, "" when not reorderable.
func (t *TableBase[F, C]) ReorderColumn() string {
	spec, _ := t.opts["reorder"].(map[string]any)
	column, _ := spec["column"].(string)

	return column
}

// GroupsColumn is the Groups column, "" when ungrouped.
func (t *TableBase[F, C]) GroupsColumn() string {
	spec, _ := t.opts["groups"].(map[string]any)
	column, _ := spec["column"].(string)

	return column
}

// PerPage is the default page size and the allowed sizes.
func (t *TableBase[F, C]) PerPage() (int, []int) { return t.perPage, t.perPageOptions }

// IsSimplePagination reports SimplePagination.
func (t *TableBase[F, C]) IsSimplePagination() bool { return t.simple }

func colName[C any](col C) string {
	switch c := any(col).(type) {
	case interface{ Name() string }:
		return c.Name()
	}
	return ""
}

func colChildren[C any](col C) []C {
	switch c := any(col).(type) {
	case interface{ GroupColumns() []C }:
		return c.GroupColumns()
	}
	return nil
}

func tableFlag(values []bool) bool {
	if len(values) > 0 {
		return values[0]
	}

	return true
}

func tableStrOr(values []string, fallback string) string {
	if len(values) > 0 && values[0] != "" {
		return values[0]
	}

	return fallback
}
