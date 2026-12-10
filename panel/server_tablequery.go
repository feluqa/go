package panel

import (
	"encoding/json"
	"fmt"
	querydata "go.feluqa.numerimondes.com/data"
	supportformat "go.feluqa.numerimondes.com/support/format"
	"go.feluqa.numerimondes.com/tables"
	"math"
	"slices"
	"strconv"
	"strings"
)

// tableStep is one table's request state against its driver.
type tableStep struct {
	ctx    *Ctx
	table  *TableBuilder
	params map[string]any
	driver querydata.QueryDriver
}

func (st tableStep) table_() string {
	if src := st.table.SourceSpec(); src != nil {
		return src.Table
	}

	return ""
}

// target is a column as the driver reads it: own, or related.
func (st tableStep) target(name string) querydata.Target {
	t := querydata.Target{Field: name, Table: st.table_()}
	if col := st.table.FindColumn(name); col != nil {
		t.Related = col.RelatedSpec()
	}

	return t
}

func textParam(v any) string {
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x)
	case float64, int:
		return supportformat.ToString(x)
	}

	return ""
}

func (st tableStep) base() (any, error) {
	query := st.table.QueryClosure()
	if query == nil {
		return nil, notFound(fmt.Sprintf("Table %q has no query on this page.", st.table.Name()))
	}

	return query(st.ctx)
}

// runTable is one table page: tab → search → column search → filters → sort → window.
func runTable(st tableStep) (*tables.Page, error) {
	base, err := st.base()
	if err != nil {
		return nil, err
	}
	filtered, err := st.applyFilterState(base)
	if err != nil {
		return nil, err
	}
	query, err := st.applySort(filtered)
	if err != nil {
		return nil, err
	}
	page, perPage := st.pageWindow()
	window := tables.PageWindow(page, perPage)
	window.Select = st.projectionTargets()
	window.Records = st.table.typedRows()
	rows, err := st.driver.Rows(st.ctx, query, window)
	if err != nil {
		return nil, err
	}
	data := projectTableRows(st.ctx, st.table, rows, st.driver.KeyName())
	result := &tables.Page{Data: data, Page: page, PerPage: perPage}
	if result.Summaries, err = st.footerSummaries(filtered); err != nil {
		return nil, err
	}
	if result.Summaries != nil {
		if err := st.attachGroupSummaries(filtered, rows, data); err != nil {
			return nil, err
		}
	}
	if st.table.IsSimplePagination() {
		more := len(rows) >= perPage
		if more {
			probe := querydata.Window{Offset: page * perPage, Limit: 1, Select: []querydata.Target{{Field: st.driver.KeyName()}}}
			next, err := st.driver.Rows(st.ctx, query, probe)
			if err != nil {
				return nil, err
			}
			more = len(next) > 0
		}
		result.HasMore = &more
	} else {
		total, err := st.driver.Count(st.ctx, query)
		if err != nil {
			return nil, err
		}
		result.Total = &total
	}
	result.TabCounts, err = st.countTabs()

	return result, err
}

// projectionTargets: the visible leaf columns, the group column and Selects; the
// driver adds the key and related foreign keys. Never every column.
func (st tableStep) projectionTargets() []querydata.Target {
	src := st.table.SourceSpec()
	allowed := func(name string) bool {
		if src == nil || len(src.Columns) == 0 {
			return true
		}

		return slices.Contains(src.Columns, strings.SplitN(name, ".", 2)[0])
	}
	out := []querydata.Target{}
	seen := map[string]bool{}
	add := func(t querydata.Target) {
		if !seen[t.Field] && (t.Related != nil || allowed(t.Field)) {
			seen[t.Field] = true
			out = append(out, t)
		}
	}
	for _, col := range st.table.VisibleLeafColumns(st.ctx) {
		if !col.IsComputed() {
			add(st.target(col.Name()))
		}
	}
	if group := st.table.GroupsColumn(); group != "" {
		add(st.target(group))
	}
	for _, extra := range st.table.ExtraSelects() {
		add(querydata.Target{Field: extra, Table: st.table_()})
	}
	if column := st.table.ReorderColumn(); column != "" {
		add(querydata.Target{Field: column, Table: st.table_()})
	}

	return out
}

// applyTableState is tab, search, filters and sort without the window: the export
// and an all-matching bulk selection read exactly the rows the table shows.
func (st tableStep) applyTableState(query any) (any, error) {
	filtered, err := st.applyFilterState(query)
	if err != nil {
		return nil, err
	}

	return st.applySort(filtered)
}

func (st tableStep) applyFilterState(query any) (any, error) {
	q, err := st.applyTab(query)
	if err != nil {
		return nil, err
	}
	if q, err = st.applySearch(q); err != nil {
		return nil, err
	}

	return st.applyFilters(q, bag(st.params["filters"]))
}

func (st tableStep) pageWindow() (int, int) {
	fallback, options := st.table.PerPage()
	return tables.RequestWindow(st.params, fallback, options)
}

func (st tableStep) countTabs() (map[string]int, error) {
	var counts map[string]int
	for _, tab := range st.table.TabList() {
		if !tab.HasCount() {
			continue
		}
		base, err := st.base()
		if err != nil {
			return nil, err
		}
		if scope := tab.QueryClosure(); scope != nil {
			if base, err = scope(st.ctx, base); err != nil {
				return nil, err
			}
		}
		n, err := st.driver.Count(st.ctx, base)
		if err != nil {
			return nil, err
		}
		if counts == nil {
			counts = map[string]int{}
		}
		counts[tab.Name()] = n
	}

	return counts, nil
}

func (st tableStep) applyTab(query any) (any, error) {
	name := textParam(st.params["tab"])
	tab := st.table.DefaultTab()
	if name != "" {
		tab = st.table.FindTab(name)
		if tab == nil {
			return nil, unprocessable(fmt.Sprintf("Unknown tab %q for table %q.", name, st.table.Name()))
		}
	}
	if tab != nil && tab.QueryClosure() != nil {
		return tab.QueryClosure()(st.ctx, query)
	}

	return query, nil
}

func (st tableStep) applySearch(query any) (any, error) {
	q := query
	if search := textParam(st.params["search"]); search != "" {
		fields := st.table.SearchableFields(st.ctx)
		if len(fields) > 0 {
			targets := make([]querydata.Target, len(fields))
			for i, f := range fields {
				targets[i] = st.target(f)
			}
			var err error
			if q, err = st.driver.SearchAny(q, targets, search); err != nil {
				return nil, err
			}
		}
	}
	terms := bag(st.params["colSearch"])
	for _, field := range st.table.IndividuallySearchableColumns(st.ctx) {
		value := textParam(terms[field])
		if value == "" {
			continue
		}
		var err error
		if q, err = st.driver.Where(q, querydata.Clause{Target: st.target(field), Op: "contains", Value: value}); err != nil {
			return nil, err
		}
	}

	return q, nil
}

// applySort: only declared sortable columns plus the default sort field; an unknown
// sort falls back to the default sort.
func (st tableStep) applySort(query any) (any, error) {
	field, dir := st.requestedSort()
	if field == "" {
		field, dir = st.table.DefaultSortSpec()
	}
	if field == "" {
		return query, nil
	}
	if dir != "desc" {
		dir = "asc"
	}
	col := st.table.FindColumn(field)
	if col != nil && col.SortClosure() != nil {
		return col.SortClosure()(st.ctx, query, dir)
	}
	target := st.target(field)
	if col != nil {
		target.Field = col.SortField()
	}

	return st.driver.OrderBy(query, target, dir)
}

func (st tableStep) requestedSort() (string, string) {
	defaultField, _ := st.table.DefaultSortSpec()
	allowed := []string{}
	for _, col := range st.table.SortableColumns(st.ctx) {
		allowed = append(allowed, col.Name())
	}
	return tables.RequestedSort(st.params, defaultField, allowed)
}

// applyFilters: declared filter fields only, so a table without filters ignores the param.
func (st tableStep) applyFilters(query any, values map[string]any) (any, error) {
	q := query
	for _, field := range st.table.FilterFields() {
		if !field.core().Included(st.ctx) {
			continue
		}
		name := field.FieldName()
		value := values[name]
		if emptyValue(value) {
			continue
		}
		if custom := field.core().Filter(); custom != nil {
			var err error
			if q, err = custom(st.ctx, q, value); err != nil {
				return nil, err
			}

			continue
		}
		clauses, err := tables.FilterClauses(field.FieldName(), field.FieldKind(), value)
		if err != nil {
			return nil, err
		}
		for _, clause := range clauses {
			clause.Table = st.table_()
			if q, err = st.driver.Where(q, clause); err != nil {
				return nil, err
			}
		}
	}

	return q, nil
}

func emptyValue(v any) bool {
	if v == nil || v == "" {
		return true
	}
	list, ok := v.([]any)
	return ok && len(list) == 0
}

// projectTableRows adapts panel columns to the table package's wire projection.
func projectTableRows(ctx *Ctx, table *TableBuilder, rows []tables.Row, keyName string) []tables.Row {
	columns := table.VisibleColumns(ctx)
	values := table.VisibleLeafColumns(ctx)
	metadata := make([]tables.ProjectionColumn, 0, len(columns))
	for _, c := range columns {
		metadata = append(metadata, projectionColumn(c))
		for _, child := range c.GroupColumns() {
			metadata = append(metadata, projectionColumn(child))
		}
	}
	projectedColumns := make([]tables.ProjectionColumn, 0, len(values))
	for _, col := range values {
		column := projectionColumn(col)
		if link := col.LinkClosure(); link != nil {
			column.Link = func(row tables.Row) any { return link(row) }
		} else {
			column.Resolve = func(row tables.Row) any {
				return cellValue(ctx, col, querydata.Get(row, col.Name()), row)
			}
		}
		projectedColumns = append(projectedColumns, column)
	}
	return tables.ProjectRows(rows, tables.RowProjection{
		Key: keyName, Group: table.GroupsColumn(), Columns: projectedColumns,
		Metadata: metadata, RecordURL: table.RecordURLResolver(),
	})
}

func projectionColumn(col *Column) tables.ProjectionColumn {
	return tables.ProjectionColumn{
		Name: col.Name(), Tooltip: col.TooltipClosure(), Description: col.DescriptionClosure(),
	}
}

func cellValue(ctx *Ctx, col *Column, raw any, row tables.Row) any {
	value := raw
	if col.IsTranslatable() {
		value = pickTranslation(ctx, raw)
	}
	if col.IsEditable() {
		return value
	}
	if format := col.FormatClosure(); format != nil {
		return format(value, row)
	}

	return ctx.applyKindFormat(col.KindName(), col.KindMeta(), value)
}

// pickTranslation is the default content locale's value, else the first non-empty one.
func pickTranslation(ctx *Ctx, raw any) any {
	value := raw
	if s, ok := raw.(string); ok && strings.HasPrefix(s, "{") {
		var decoded map[string]any
		if json.Unmarshal([]byte(s), &decoded) == nil {
			value = decoded
		}
	}
	m, ok := value.(map[string]any)
	if !ok {
		if s, isString := raw.(string); isString && strings.HasPrefix(s, `"`) {
			var decoded string
			if json.Unmarshal([]byte(s), &decoded) == nil {
				return decoded
			}
		}

		return raw
	}
	filled := func(v any) bool { return v != nil && v != "" }
	if preferred := m[ctx.DefaultLocale()]; filled(preferred) {
		return preferred
	}
	for _, locale := range ctx.ContentLocales {
		if filled(m[locale]) {
			return m[locale]
		}
	}
	for _, v := range m {
		if filled(v) {
			return v
		}
	}

	return nil
}

// footerSummaries: every summary over the filtered, unsorted query, nil without one.
func (st tableStep) footerSummaries(filtered any) (map[string][]any, error) {
	columns := st.table.SummarizedColumns(st.ctx)
	if len(columns) == 0 {
		return nil, nil
	}

	return st.summarize(columns, filtered)
}

// attachGroupSummaries puts each row group's summaries on the first row of its run.
func (st tableStep) attachGroupSummaries(filtered any, rows []tables.Row, projected []tables.Row) error {
	group := st.table.GroupsColumn()
	if group == "" {
		return nil
	}
	columns := st.table.SummarizedColumns(st.ctx)
	start := 0
	runs := map[int][]any{}
	order := []int{}
	for i, row := range rows {
		shown := projected[i][group]
		if i == 0 || !sameJSON(shown, projected[i-1][group]) {
			start = i
			order = append(order, start)
		}
		raw := querydata.Get(row, group)
		if !slices.ContainsFunc(runs[start], func(v any) bool { return sameJSON(v, raw) }) {
			runs[start] = append(runs[start], raw)
		}
	}
	for _, at := range order {
		clause := querydata.Clause{Target: st.target(group), Op: "in", Value: runs[at]}
		if len(runs[at]) == 1 {
			clause = querydata.Clause{Target: st.target(group), Op: "=", Value: runs[at][0]}
		}
		narrowed, err := st.driver.Where(filtered, clause)
		if err != nil {
			return err
		}
		summary, err := st.summarize(columns, narrowed)
		if err != nil {
			return err
		}
		projected[at]["_groupSummary"] = summary
	}

	return nil
}

func sameJSON(a, b any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)

	return string(x) == string(y)
}

func (st tableStep) summarize(columns []*Column, query any) (map[string][]any, error) {
	out := map[string][]any{}
	for _, col := range columns {
		values := []any{}
		for _, summary := range col.Summaries() {
			value, err := st.summaryValue(col, summary, query)
			if err != nil {
				return nil, err
			}
			values = append(values, value)
		}
		out[col.Name()] = values
	}

	return out, nil
}

func (st tableStep) summaryValue(col *Column, summary *tables.Summary[*Ctx], query any) (any, error) {
	if summary.Closure() != nil {
		return summary.Closure()(st.ctx, query)
	}
	if summary.Type() == "count" {
		return st.driver.Count(st.ctx, query)
	}
	raw, err := st.driver.Aggregate(st.ctx, query, summary.Type(), st.target(col.Name()))
	if err != nil {
		return nil, err
	}

	return formatSummary(st.ctx, col, summary.Type(), raw), nil
}

// formatSummary: sum of nothing is 0; an average rounds to two decimals unless
// money or Number(decimals) formats it.
func formatSummary(ctx *Ctx, col *Column, fn string, raw any) any {
	kind := col.KindName()
	value := raw
	if fn == "sum" && value == nil {
		value = 0.0
	}
	if fn == "sum" || fn == "avg" || kind == "number" || kind == "money" {
		value = numeric(value)
	}
	_, hasDecimals := col.KindMeta()["decimals"]
	if f, ok := value.(float64); ok && fn == "avg" && kind != "money" && !hasDecimals {
		value = math.Round(f*100) / 100
	}

	return ctx.applyKindFormat(kind, col.KindMeta(), value)
}

func numeric(value any) any {
	switch v := value.(type) {
	case int64:
		return float64(v)
	case int:
		return float64(v)
	case string:
		if f, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil {
			return f
		}
	}

	return value
}
