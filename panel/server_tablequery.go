package panel

import (
	"encoding/json"
	"fmt"
	querydata "go.feluqa.numerimondes.com/data"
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
		return phpString(x)
	}

	return ""
}

// TablePage is one page of a table as the client reads it.
type TablePage struct {
	Data      []Row            `json:"data"`
	Total     *int             `json:"total,omitempty"`
	HasMore   *bool            `json:"hasMore,omitempty"`
	Page      int              `json:"page"`
	PerPage   int              `json:"perPage"`
	TabCounts map[string]int   `json:"tabCounts,omitempty"`
	Summaries map[string][]any `json:"summaries,omitempty"`
}

func (tp *TablePage) wire() map[string]any {
	out := map[string]any{"data": tp.Data, "page": tp.Page, "perPage": tp.PerPage}
	if tp.Total != nil {
		out["total"] = *tp.Total
	}
	if tp.HasMore != nil {
		out["hasMore"] = *tp.HasMore
	}
	if tp.TabCounts != nil {
		out["tabCounts"] = tp.TabCounts
	}
	if tp.Summaries != nil {
		out["summaries"] = tp.Summaries
	}

	return out
}

func (st tableStep) base() (any, error) {
	query := st.table.QueryClosure()
	if query == nil {
		return nil, notFound(fmt.Sprintf("Table %q has no query on this page.", st.table.Name()))
	}

	return query(st.ctx)
}

// runTable is one table page: tab → search → column search → filters → sort → window.
func runTable(st tableStep) (*TablePage, error) {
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
	window := pageWindow(page, perPage)
	window.Select = st.projectionTargets()
	window.Records = st.table.typedRows()
	rows, err := st.driver.Rows(st.ctx, query, window)
	if err != nil {
		return nil, err
	}
	data := projectRows(st.ctx, st.table, rows, st.driver.KeyName())
	result := &TablePage{Data: data, Page: page, PerPage: perPage}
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
	perPage := fallback
	if requested, err := strconv.Atoi(textParam(st.params["perPage"])); err == nil && slices.Contains(options, requested) {
		perPage = requested
	}
	page, err := strconv.Atoi(textParam(st.params["page"]))
	if err != nil || page < 1 {
		page = 1
	}

	return page, perPage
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
	field := textParam(st.params["sort"])
	if field == "" {
		return "", ""
	}
	defaultField, _ := st.table.DefaultSortSpec()
	allowed := field == defaultField
	for _, col := range st.table.SortableColumns(st.ctx) {
		allowed = allowed || col.Name() == field
	}
	if !allowed {
		return "", ""
	}
	dir := "asc"
	if st.params["dir"] == "desc" {
		dir = "desc"
	}

	return field, dir
}

var (
	equalityKinds = []string{"select", "radio", "number", "date", "datetime", "time"}
	likeKinds     = []string{"text", "textarea", "slug", "password"}
)

// applyFilters: declared filter fields only, so a table without filters ignores the param.
func (st tableStep) applyFilters(query any, values map[string]any) (any, error) {
	q := query
	for _, field := range st.table.FilterFields() {
		if !field.core().included(st.ctx) {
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
		clauses, err := filterClauses(field, value)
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

func isScalar(v any) bool {
	switch v.(type) {
	case string, float64, int, bool:
		return true
	}

	return false
}

func filterClauses(field Field, value any) ([]querydata.Clause, error) {
	name := field.FieldName()
	kind := field.FieldKind()
	inClause := func(values []any) []querydata.Clause {
		scalars := []any{}
		for _, v := range values {
			if isScalar(v) {
				scalars = append(scalars, v)
			}
		}
		if len(scalars) == 0 {
			return nil
		}

		return []querydata.Clause{{Target: querydata.Target{Field: name}, Op: "in", Value: scalars}}
	}
	switch {
	case slices.Contains(likeKinds, kind):
		if !isScalar(value) {
			return nil, nil
		}

		return []querydata.Clause{{Target: querydata.Target{Field: name}, Op: "contains", Value: phpString(value)}}, nil
	case slices.Contains(equalityKinds, kind):
		if list, ok := value.([]any); ok {
			return inClause(list), nil
		}

		return []querydata.Clause{{Target: querydata.Target{Field: name}, Op: "=", Value: value}}, nil
	case kind == "boolean":
		if !isScalar(value) {
			return nil, nil
		}

		return []querydata.Clause{{Target: querydata.Target{Field: name}, Op: "=", Value: toBoolean(value)}}, nil
	case kind == "tags" || kind == "in":
		if list, ok := value.([]any); ok {
			return inClause(list), nil
		}

		return inClause([]any{value}), nil
	case kind == "daterange":
		r := bag(value)
		out := []querydata.Clause{}
		if from, ok := r["from"].(string); ok && from != "" {
			out = append(out, querydata.Clause{Target: querydata.Target{Field: name}, Op: ">=", Value: from})
		}
		if to, ok := r["to"].(string); ok && to != "" {
			out = append(out, querydata.Clause{Target: querydata.Target{Field: name}, Op: "dateLte", Value: to})
		}

		return out, nil
	}

	return nil, fmt.Errorf("panel: no default filter mapping for field kind %q (field %q); add FilterUsing", kind, name)
}

func toBoolean(v any) bool {
	if b, ok := v.(bool); ok {
		return b
	}

	return slices.Contains([]string{"1", "true", "yes"}, strings.ToLower(phpString(v)))
}

// projectRows is the rows as the client receives them: an allowlist of the key and
// the visible columns, formatted server-side; editable cells stay raw.
func projectRows(ctx *Ctx, table *TableBuilder, rows []Row, keyName string) []Row {
	columns := table.VisibleColumns(ctx)
	values := table.VisibleLeafColumns(ctx)
	meta := []*Column{}
	for _, c := range columns {
		meta = append(meta, c)
		meta = append(meta, c.GroupColumns()...)
	}
	groups := table.GroupsColumn()
	out := make([]Row, len(rows))
	for i, row := range rows {
		projected := Row{}
		if key := row[keyName]; key != nil {
			projected[keyName] = key
			projected["_key"] = key
		}
		for _, col := range values {
			var value any
			if link := col.LinkClosure(); link != nil {
				value = link(row)
			} else {
				value = cellValue(ctx, col, querydata.Get(row, col.Name()), row)
			}
			projected[col.Name()] = value
		}
		if groups != "" && projected[groups] == nil {
			projected[groups] = querydata.Get(row, groups)
		}
		if url := table.RecordURLResolver(); url != nil {
			projected["_recordUrl"] = url(row)
		}
		attachResolved(projected, "_tooltips", meta, row, (*Column).TooltipClosure)
		attachResolved(projected, "_descriptions", meta, row, (*Column).DescriptionClosure)
		out[i] = projected
	}

	return out
}

func cellValue(ctx *Ctx, col *Column, raw any, row Row) any {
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

	return applyKindFormat(ctx, col.KindName(), col.KindMeta(), value)
}

func attachResolved(target Row, key string, columns []*Column, row Row, pick func(*Column) RowFunc) {
	values := map[string]any{}
	for _, col := range columns {
		fn := pick(col)
		if fn == nil {
			continue
		}
		switch v := fn(row).(type) {
		case string:
			if v != "" {
				values[col.Name()] = v
			}
		case float64, int, int64, bool:
			values[col.Name()] = phpString(v)
		}
	}
	if len(values) > 0 {
		target[key] = values
	}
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
func (st tableStep) attachGroupSummaries(filtered any, rows []Row, projected []Row) error {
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

func (st tableStep) summaryValue(col *Column, summary *Summary, query any) (any, error) {
	if summary.using != nil {
		return summary.using(st.ctx, query)
	}
	if summary.kind == "count" {
		return st.driver.Count(st.ctx, query)
	}
	raw, err := st.driver.Aggregate(st.ctx, query, summary.kind, st.target(col.Name()))
	if err != nil {
		return nil, err
	}

	return formatSummary(st.ctx, col, summary.kind, raw), nil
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

	return applyKindFormat(ctx, kind, col.KindMeta(), value)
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
