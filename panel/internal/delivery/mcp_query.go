package delivery

import support "go.feluqa.numerimondes.com/support"
import tableview "go.feluqa.numerimondes.com/panel/dsl/tables"
import formsview "go.feluqa.numerimondes.com/panel/dsl/forms"
import (
	"fmt"
	mcppkg "go.feluqa.numerimondes.com/mcp"
	"go.feluqa.numerimondes.com/panel/dsl/wire"

	supportformat "go.feluqa.numerimondes.com/support/format"
	"go.feluqa.numerimondes.com/tables"
	"slices"
	"strings"
)

// filterValueShape tells an agent what value a filter takes.
func filterValueShape(field formsview.Field) string {
	if field.CoreState().Filter() != nil {
		return "custom filter: value is passed as-is to the page's closure"
	}
	return tables.FilterValueShape(field.FieldKind())
}

// describeTable is search()'s description of a table; sortable includes the default-sort field.
func (c *endpointCtx) describeTable(table *tableview.TableBuilder) (map[string]any, error) {
	ctx := c.ctx()
	sortable := []string{}
	for _, col := range table.SortableColumns(ctx) {
		sortable = append(sortable, col.Name())
	}
	if field, _ := table.DefaultSortSpec(); field != "" && !slices.Contains(sortable, field) {
		sortable = append(sortable, field)
	}
	filters := []any{}
	for _, field := range table.FilterFields() {
		wired, err := wire.Materialize(ctx, field)
		if err != nil {
			return nil, err
		}
		options := bag(bag(mcppkg.JSONValue(wired))["options"])
		entry := map[string]any{"name": field.FieldName(), "kind": field.FieldKind(), "value": filterValueShape(field)}
		if label := field.CoreState().LabelText(); label != "" {
			entry["label"] = ctx.Text(label)
		}
		if choices := mcppkg.FieldChoices(options, isServed(field)); choices != nil {
			entry["options"] = choices
		}
		filters = append(filters, entry)
	}
	columns := []any{}
	for _, col := range table.VisibleColumns(ctx) {
		entry := map[string]any{"name": col.Name()}
		if col.LabelText() != "" {
			entry["label"] = ctx.Text(col.LabelText())
		}
		columns = append(columns, entry)
	}
	tabs := []string{}
	for _, tab := range table.TabList() {
		tabs = append(tabs, tab.Name())
	}
	perPage, options := table.PerPage()
	out := map[string]any{"table": table.Name(), "columns": columns, "pagination": map[string]any{"perPage": perPage, "options": options}}
	for key, list := range map[string][]string{
		"search": table.SearchableFields(ctx), "columnSearch": table.IndividuallySearchableColumns(ctx),
		"tabs": tabs, "sortable": sortable,
	} {
		if len(list) > 0 {
			out[key] = list
		}
	}
	if len(filters) > 0 {
		out["filters"] = filters
	}

	return out, nil
}

func isSent(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case string:
		return x != ""
	case map[string]any:
		return len(x) > 0
	}

	return true
}

func isText(v any) bool {
	switch v.(type) {
	case string, float64:
		return true
	}

	return false
}

// checkTableArgs refuses a sort, dir, perPage, filter, columnSearch or search the
// description does not list. A lone dir sorts by the default field.
func (c *endpointCtx) checkTableArgs(table *tableview.TableBuilder, args map[string]any) (map[string]any, error) {
	described, err := c.describeTable(table)
	if err != nil {
		return nil, err
	}
	out := map[string]any{}
	for k, v := range args {
		out[k] = v
	}
	sortable, _ := described["sortable"].([]string)
	if isSent(args["sort"]) && !slices.Contains(sortable, supportformat.ToString(args["sort"])) {
		return nil, mcppkg.AgentErrorf("Unknown sort %q for table %q.", supportformat.ToString(args["sort"]), table.Name())
	}
	if dir := args["dir"]; isSent(dir) && dir != "asc" && dir != "desc" {
		return nil, mcppkg.AgentErrorf(`dir must be "asc" or "desc".`)
	}
	if !isSent(args["sort"]) && isSent(args["dir"]) {
		field, _ := table.DefaultSortSpec()
		if field == "" {
			return nil, mcppkg.AgentErrorf("dir needs sort for table %q.", table.Name())
		}
		out["sort"] = field
	}
	size, options := table.PerPage()
	if err := mcppkg.CheckPerPage(args["perPage"], size, options); err != nil {
		return nil, err
	}
	filterNames := []string{}
	for _, f := range table.FilterFields() {
		filterNames = append(filterNames, f.FieldName())
	}
	for _, key := range support.SortedKeys(bag(args["filters"])) {
		if !slices.Contains(filterNames, key) {
			return nil, mcppkg.AgentErrorf("Unknown filter %q for table %q.", key, table.Name())
		}
	}
	columnSearch, _ := described["columnSearch"].([]string)
	for _, key := range support.SortedKeys(bag(args["columnSearch"])) {
		if !slices.Contains(columnSearch, key) {
			return nil, mcppkg.AgentErrorf("Column %q is not searchable in table %q.", key, table.Name())
		}
		if v := bag(args["columnSearch"])[key]; v != nil && !isText(v) {
			return nil, mcppkg.AgentErrorf("columnSearch %q must be text for table %q.", key, table.Name())
		}
	}
	if isSent(args["search"]) {
		if described["search"] == nil {
			return nil, mcppkg.AgentErrorf("Table %q has no search.", table.Name())
		}
		if !isText(args["search"]) {
			return nil, mcppkg.AgentErrorf("search must be text for table %q.", table.Name())
		}
	}

	return out, nil
}

var rowArgs = []string{"pageNumber", "perPage", "columnSearch", "filters", "tab", "sort", "dir"}

// optionsLookup is query()'s options lookup, or nil when the call reads rows.
func (c *endpointCtx) optionsLookup(args map[string]any) (any, error) {
	given := func(k string) bool { return args[k] != nil }
	switch {
	case given("table") && (given("executable") || given("field")):
		return nil, mcppkg.AgentErrorf("Pass either table (with filter for options) or executable with field, not both.")
	case given("executable") != given("field") || (given("filter") && !given("table")):
		return nil, mcppkg.AgentErrorf("field and executable go together; filter needs table.")
	case !given("table") && !given("executable"):
		return nil, mcppkg.AgentErrorf("Pass table, or executable with field.")
	}
	if !given("executable") && !given("filter") {
		if given("deps") {
			return nil, mcppkg.AgentErrorf("deps applies only to an options lookup (executable + field, or table + filter).")
		}

		return nil, nil
	}
	for _, arg := range rowArgs {
		if given(arg) {
			return nil, mcppkg.AgentErrorf("Row arguments do not apply to an options lookup.")
		}
	}
	search, _ := scalarString(args["search"])
	deps := bag(args["deps"])
	if given("executable") {
		field, what, err := c.lookupField(supportformat.ToString(args["executable"]), supportformat.ToString(args["field"]))
		if err != nil {
			return nil, err
		}

		return c.serveOptions(field, what, search, deps)
	}
	table, ok := c.res.s.ReachableTable(c.ctx(), supportformat.ToString(args["table"]))
	if !ok {
		return nil, mcppkg.AgentErrorf("Table %q is not on this page.", supportformat.ToString(args["table"]))
	}
	name := supportformat.ToString(args["filter"])
	for _, f := range table.FilterFields() {
		if f.FieldName() == name {
			return c.serveOptions(f, fmt.Sprintf("Filter %q", name), search, deps)
		}
	}

	return nil, mcppkg.AgentErrorf("Unknown filter %q for table %q.", name, table.Name())
}

// lookupField finds a field inside the named executable's form, so MCP(false) holds.
func (c *endpointCtx) lookupField(executable, name string) (formsview.Field, string, error) {
	page, action, _ := strings.Cut(executable, ":")
	if page != c.res.page.Path {
		return nil, "", mcppkg.AgentErrorf("Executable %q is not on page %q.", executable, c.res.page.Path)
	}
	_, form, err := c.executable(action)
	if err != nil {
		return nil, "", err
	}
	if form != nil {
		fields, _ := c.formShape(form)
		if field, ok := fields[name]; ok {
			return field, fmt.Sprintf("Field %q", name), nil
		}
	}

	return nil, "", mcppkg.AgentErrorf("Field %q is not in the form of %q.", name, executable)
}

func (c *endpointCtx) serveOptions(field formsview.Field, what, search string, deps map[string]any) (any, error) {
	if !isServed(field) {
		return nil, mcppkg.AgentErrorf("%s has no dynamic options; search() lists its options.", what)
	}
	for _, parent := range formsview.DependsOnFields(field.CoreState()) {
		value, ok := scalarString(deps[parent])
		if !ok || value == "" {
			return nil, mcppkg.AgentErrorf("%s needs deps.%s (dependsOn).", what, parent)
		}
	}
	body := map[string]any{"search": search, "deps": deps}
	var answer any
	var err error
	if sel, ok := field.(*formsview.SelectField); ok {
		answer, err = respondOptions(c.ctx(), sel, body)
	} else {
		answer, err = c.relationOptions(field.(*formsview.RelationField), body)
	}
	if err != nil {
		return nil, err
	}
	options := []any{}
	list, _ := bag(mcppkg.JSONValue(answer))["options"].([]any)
	for _, o := range list {
		option := bag(o)
		options = append(options, map[string]any{"value": option["value"], "label": option["label"]})
	}

	return map[string]any{"options": options}, nil
}
