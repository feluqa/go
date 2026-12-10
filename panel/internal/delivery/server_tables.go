package delivery

import tableview "go.feluqa.numerimondes.com/panel/dsl/tables"
import formsview "go.feluqa.numerimondes.com/panel/dsl/forms"
import actionview "go.feluqa.numerimondes.com/panel/dsl/actions"
import (
	"fmt"
	actionspkg "go.feluqa.numerimondes.com/actions"
	querydata "go.feluqa.numerimondes.com/data"
	formspkg "go.feluqa.numerimondes.com/forms"
	"go.feluqa.numerimondes.com/panel/internal/httpkit"

	"go.feluqa.numerimondes.com/panel/request"
	supportformat "go.feluqa.numerimondes.com/support/format"
	tablepkg "go.feluqa.numerimondes.com/tables"
	"net/http"
	"net/url"
)

func tableEndpoints() []httpkit.Endpoint[*endpointCtx] {
	return []httpkit.Endpoint[*endpointCtx]{
		{Method: http.MethodGet, Pattern: []string{"tables", ":name"}, Run: tableData},
		{Method: http.MethodPost, Pattern: []string{"cells", ":table", ":column"}, Run: saveCell},
		{Method: http.MethodPost, Pattern: []string{"tables", ":name", "reorder"}, Run: reorder},
		{Method: http.MethodPost, Pattern: []string{"tables", ":table", "filters", ":field", "options"}, Run: filterOptions},
	}
}

func (c *endpointCtx) table(name string) (*tableview.TableBuilder, error) {
	table, ok := c.res.s.ReachableTable(c.ctx(), name)
	if !ok {
		return nil, request.NotFound(fmt.Sprintf("Table %q not found on this page.", name))
	}

	return table, nil
}

func (c *endpointCtx) step(table *tableview.TableBuilder, params map[string]any) tableStep {
	return tableStep{ctx: c.ctx(), table: table, params: params, driver: c.panel.driver(table)}
}

// queryParams is the query string parsed PHP-style and trimmed.
func (c *endpointCtx) queryParams(values url.Values) map[string]any {
	return c.panel.trim(formspkg.ParseQuery(values))
}

// tableData is GET tables/{name}: one page of projected rows, plus tab counts.
func tableData(c *endpointCtx) (any, error) {
	table, err := c.table(c.arg(0))
	if err != nil {
		return nil, err
	}
	page, err := runTable(c.step(table, c.queryParams(c.r.URL.Query())))
	if err != nil {
		return nil, err
	}

	return map[string]any{"data": page.Wire()}, nil
}

// saveCell is POST cells/{table}/{column}: validate one cell, find its row in the
// table's scope, run OnSave. Nil effects refresh the table.
func saveCell(c *endpointCtx) (any, error) {
	table, err := c.table(c.arg(0))
	if err != nil {
		return nil, err
	}
	name := c.arg(1)
	var column *tableview.Column
	for _, col := range table.VisibleLeafColumns(c.ctx()) {
		if col.Name() == name && col.IsEditable() {
			column = col
		}
	}
	if column == nil || column.SaveClosure() == nil {
		return nil, request.NotFound(fmt.Sprintf("Column %q is not editable on table %q.", name, table.Name()))
	}
	payload := bag(c.body()["payload"])
	value := payload["value"]
	rules := map[string][]string{}
	if editRules := column.CellRules(); len(editRules) > 0 {
		rules[name] = editRules
	}
	attributes := map[string]string{}
	if label := column.LabelText(); label != "" {
		attributes[name] = label
	}
	fr := formRules{rules: rules, attributes: attributes, hostRules: c.panel.Services.HostRules()}
	data, err := c.validated(bag(formspkg.EmptyToNull(map[string]any{name: value})), fr)
	if err != nil {
		return nil, err
	}
	if len(rules) > 0 {
		value = data[name]
	}
	st := c.step(table, nil)
	row, err := c.findRow(st, payload["id"])
	if err != nil {
		return nil, err
	}
	actx := c.baseActionCtx(map[string]any{"row": row})
	effects, err := column.SaveClosure()(actx, row, value)
	if err != nil {
		return nil, err
	}

	return effectsBody(actionspkg.EffectsOrNil(effects), actionspkg.NewEffects().RefreshTable(table.Name())), nil
}

// findRow is the row with this key inside the table's scope.
func (c *endpointCtx) findRow(st tableStep, id any) (tablepkg.Row, error) {
	if !querydata.IsKeyValue(id) {
		return nil, request.Unprocessable("Missing record id.")
	}
	base, err := st.base()
	if err != nil {
		return nil, err
	}
	scoped, err := st.driver.Where(base, querydata.Clause{Target: querydata.Target{Field: st.driver.KeyName()}, Op: "=", Value: id})
	if err != nil {
		return nil, err
	}
	rows, err := st.driver.Rows(st.ctx, scoped, querydata.Window{Limit: 1, Records: true})
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, request.NotFound("Record not found.")
	}

	return rows[0], nil
}

// reorder is POST tables/{name}/reorder: ids checked against the scope, then the
// table's ReorderUsing or each id's index written to the column.
func reorder(c *endpointCtx) (any, error) {
	table, err := c.table(c.arg(0))
	if err != nil {
		return nil, err
	}
	column := table.ReorderColumn()
	if column == "" {
		return nil, request.Unprocessable(fmt.Sprintf("Table %q is not reorderable.", table.Name()))
	}
	fr := formRules{rules: map[string][]string{"ids": {"required", "array", "min:1"}, "ids.*": {"required", "distinct"}}}
	body, err := c.validated(c.body(), fr)
	if err != nil {
		return nil, err
	}
	ids := []any{}
	seen := map[string]bool{}
	list, _ := body["ids"].([]any)
	for _, id := range list {
		if querydata.IsKeyValue(id) {
			ids = append(ids, id)
			seen[supportformat.ToString(id)] = true
		}
	}
	st := c.step(table, nil)
	query, err := st.base()
	if err != nil {
		return nil, err
	}
	scoped, err := st.driver.Where(query, querydata.Clause{Target: querydata.Target{Field: st.driver.KeyName()}, Op: "in", Value: ids})
	if err != nil {
		return nil, err
	}
	inScope, err := st.driver.Count(st.ctx, scoped)
	if err != nil {
		return nil, err
	}
	if inScope != len(ids) || len(seen) != len(ids) || len(ids) != len(list) {
		return nil, request.Unprocessable("One or more ids are outside the table scope.")
	}
	fallback := actionspkg.NewEffects().RefreshTable(table.Name())
	if using := table.ReorderClosure(); using != nil {
		effects, err := using(c.baseActionCtx(map[string]any{}), ids, query)
		if err != nil {
			return nil, err
		}

		return effectsBody(actionspkg.EffectsOrNil(effects), fallback), nil
	}
	for index, id := range ids {
		if err := st.driver.Update(st.ctx, query, id, tablepkg.Row{column: index}); err != nil {
			return nil, err
		}
	}

	return effectsBody(nil, fallback), nil
}

// filterOptions is POST tables/{table}/filters/{field}/options: a Query-backed select filter.
func filterOptions(c *endpointCtx) (any, error) {
	table, ok := c.res.s.ReachableTable(c.ctx(), c.arg(0))
	var field *formsview.SelectField
	if ok {
		field = table.FindQueryableSelectFilter(c.arg(1))
	}
	if field == nil {
		return nil, request.NotFound(fmt.Sprintf("Query-backed Select filter %q is not defined on table %q.", c.arg(1), c.arg(0)))
	}

	return respondOptions(c.ctx(), field, c.body())
}

// withBulkSelection resolves a bulk action's selection against its table: the checked
// keys, or with all every key matching the table's state (its query string replayed).
// Only a table whose bulk actions include the action may scope it.
func (c *endpointCtx) withBulkSelection(name string, payload map[string]any, base *actionview.ActionCtx) (*actionview.ActionCtx, error) {
	bulk, ok := payload["bulk"].(map[string]any)
	tableName, _ := bulk["table"].(string)
	if !ok || tableName == "" {
		return base, nil
	}
	table, found := c.res.s.ReachableTable(c.ctx(), tableName)
	if !found || table.QueryClosure() == nil || !table.HasBulkAction(c.ctx(), name) {
		return base, nil
	}
	driver := c.panel.driver(table)
	keyName := driver.KeyName()
	if bulk["all"] != true {
		keys := base.Selection
		base.LoadRecords = func() (any, error) {
			query, err := table.QueryClosure()(base.Ctx)
			if err != nil {
				return nil, err
			}

			return driver.Where(query, querydata.Clause{Target: querydata.Target{Field: keyName}, Op: "in", Value: keys})
		}

		return base, nil
	}
	params := map[string]any{}
	if raw, ok := bulk["query"].(string); ok && raw != "" {
		if values, err := url.ParseQuery(raw); err == nil {
			params = c.queryParams(values)
		}
	}
	delete(params, "page")
	delete(params, "perPage")
	st := c.step(table, params)
	records := func() (any, error) {
		query, err := st.base()
		if err != nil {
			return nil, err
		}

		return st.applyTableState(query)
	}
	query, err := records()
	if err != nil {
		return nil, err
	}
	rows, err := driver.Rows(c.ctx(), query, querydata.Window{Select: []querydata.Target{{Field: keyName}}})
	if err != nil {
		return nil, err
	}
	keys := []any{}
	for _, row := range rows {
		if querydata.IsKeyValue(row[keyName]) {
			keys = append(keys, row[keyName])
		}
	}
	base.Selection = keys
	base.AllMatching = true
	base.LoadRecords = records

	return base, nil
}
