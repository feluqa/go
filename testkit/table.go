package admintest

import (
	"slices"
	"strings"

	"go.feluqa.numerimondes.com/panels/admin"
)

// Table is one table on the page. Search, Filter, Sort, Tab, Page and PerPage
// collect the query; Fetch loads the rows the assertions read. Changing the
// query after a fetch needs a new Fetch.
type Table struct {
	visit   *visit
	name    string
	node    entry
	query   Bag
	fetched *Response
}

func newTable(v *visit, name string, node entry) *Table {
	return &Table{visit: v, name: name, node: node, query: Bag{}}
}

// Fetch loads the rows for the current query.
func (t *Table) Fetch() *Table {
	t.visit.t.Helper()
	t.fetched = t.visit.http.fetch(t.visit.endpoint("table", t.name), t.query)

	return t
}

// Response is the last fetch's raw response.
func (t *Table) Response() *Response { t.visit.t.Helper(); return t.loaded() }

// AssertForbidden checks the table endpoint refused the fetch: 403.
func (t *Table) AssertForbidden() *Table {
	t.visit.t.Helper()
	if s := t.loaded().Status; s != 403 {
		t.visit.t.Fatalf("admintest: table [%s] responded %d, expected 403", t.name, s)
	}

	return t
}

// Search is the table-wide search over the searchable columns.
func (t *Table) Search(text string) *Table {
	t.visit.t.Helper()
	if t.checked() && t.node.options()["searchable"] == nil && !t.anyColumn("searchable") {
		t.visit.t.Fatalf("admintest: table [%s] is not searchable", t.name)
	}

	return t.with("search", text)
}

// SearchColumn types into one column's own search box.
func (t *Table) SearchColumn(column, text string) *Table {
	t.visit.t.Helper()
	t.column(column)

	return t.with("colSearch."+column, text)
}

// Filter sets a declared filter's value.
func (t *Table) Filter(name string, value any) *Table {
	t.visit.t.Helper()
	if t.checked() {
		filters := nodes(t.node.options()["filters"], "", "")
		if !slices.ContainsFunc(filters, func(e entry) bool { return e.name() == name }) {
			t.visit.t.Fatalf("admintest: table [%s] has no filter [%s]. Filters: %s", t.name, name, nameList(filters))
		}
	}

	return t.with("filters."+name, value)
}

// Sort sorts by a sortable column (or the default sort's field), "asc" by default.
func (t *Table) Sort(column string, direction ...string) *Table {
	t.visit.t.Helper()
	if t.checked() {
		t.column(column)
		def, _ := bag(t.node.options()["defaultSort"])["field"].(string)
		if !t.columnHas(column, "sortable") && def != column {
			t.visit.t.Fatalf("admintest: column [%s] of table [%s] is not sortable: the server would ignore the sort", column, t.name)
		}
	}
	dir := "asc"
	if len(direction) > 0 {
		dir = direction[0]
	}

	return t.with("sort", column).with("dir", dir)
}

// Tab switches to a declared filter tab.
func (t *Table) Tab(name string) *Table {
	t.visit.t.Helper()
	if t.checked() {
		tabs := []string{}
		list, _ := t.node.options()["tabs"].([]any)
		for _, tab := range list {
			if n, ok := bag(tab)["name"].(string); ok {
				tabs = append(tabs, n)
			}
		}
		if !slices.Contains(tabs, name) {
			t.visit.t.Fatalf("admintest: table [%s] has no tab [%s]. Tabs: %s", t.name, name, strings.Join(tabs, ", "))
		}
	}

	return t.with("tab", name)
}

// Page goes to a page of rows.
func (t *Table) Page(page int) *Table { return t.with("page", page) }

// PerPage picks a page size; the server clamps it to the declared options.
func (t *Table) PerPage(perPage int) *Table { return t.with("perPage", perPage) }

// AssertColumnVisible checks the column ships to the client.
func (t *Table) AssertColumnVisible(name string) *Table {
	t.visit.t.Helper()
	t.visit.props()
	t.column(name)

	return t
}

// AssertColumnHidden checks the column is off the wire.
func (t *Table) AssertColumnHidden(name string) *Table {
	t.visit.t.Helper()
	t.visit.props()
	if slices.Contains(t.columnNames(), name) {
		t.visit.t.Fatalf("admintest: column [%s] is visible", name)
	}

	return t
}

// AssertCanSeeRecords checks these records (rows, records or keys) are on the current page.
func (t *Table) AssertCanSeeRecords(records ...any) *Table {
	t.visit.t.Helper()
	seen := t.shownKeys()
	for _, r := range records {
		if k := keyText(t.visit.t, r); !slices.Contains(seen, k) {
			t.visit.t.Fatalf("admintest: table [%s] does not show record [%s]. Shown keys: %v", t.name, k, seen)
		}
	}

	return t
}

// AssertCanSeeRecordsInOrder checks the records are shown, in this order.
func (t *Table) AssertCanSeeRecordsInOrder(records ...any) *Table {
	t.visit.t.Helper()
	t.AssertCanSeeRecords(records...)
	want := make([]string, len(records))
	for i, r := range records {
		want[i] = keyText(t.visit.t, r)
	}
	order := []string{}
	for _, k := range t.shownKeys() {
		if slices.Contains(want, k) {
			order = append(order, k)
		}
	}
	if !slices.Equal(order, want) {
		t.visit.t.Fatalf("admintest: table [%s] shows the records in another order: %v", t.name, t.shownKeys())
	}

	return t
}

// AssertCanNotSeeRecords checks none of these records is on the current page.
func (t *Table) AssertCanNotSeeRecords(records ...any) *Table {
	t.visit.t.Helper()
	seen := t.shownKeys()
	for _, r := range records {
		if k := keyText(t.visit.t, r); slices.Contains(seen, k) {
			t.visit.t.Fatalf("admintest: table [%s] shows record [%s] it should not", t.name, k)
		}
	}

	return t
}

// AssertCountRecords checks the rows on the current page.
func (t *Table) AssertCountRecords(count int) *Table {
	t.visit.t.Helper()
	if got := len(t.Rows()); got != count {
		t.visit.t.Fatalf("admintest: table [%s] shows %d rows, expected %d", t.name, got, count)
	}

	return t
}

// AssertTotal checks the total across all pages; needs a length-aware table.
func (t *Table) AssertTotal(total int) *Table {
	t.visit.t.Helper()
	data := t.data()
	got, ok := data["total"]
	if !ok {
		t.visit.t.Fatalf("admintest: table [%s] uses SimplePagination and reports no total", t.name)
	}
	if !looseEqual(got, total) {
		t.visit.t.Fatalf("admintest: table [%s] has a total of %s, expected %d", t.name, show(got), total)
	}

	return t
}

// AssertTabCount checks a count-bearing tab's count.
func (t *Table) AssertTabCount(tab string, count int) *Table {
	t.visit.t.Helper()
	if got := bag(t.data()["tabCounts"])[tab]; !looseEqual(got, count) {
		t.visit.t.Fatalf("admintest: tab [%s] has a count of %s, expected %d", tab, show(got), count)
	}

	return t
}

// AssertCell checks one cell, as the server formatted it.
func (t *Table) AssertCell(record any, column string, value any) *Table {
	t.visit.t.Helper()
	row := t.row(record)
	got, flat := row[column]
	if flat {
		t.column(column)
	} else {
		root, _, _ := strings.Cut(column, ".")
		t.column(root)
		got = admin.DataGet(row, column)
	}
	if !looseEqual(got, value) {
		t.visit.t.Fatalf("admintest: cell [%s] of record [%s] is %s, expected %s", column, keyText(t.visit.t, record), show(got), show(value))
	}

	return t
}

// CallRowAction runs a row action on a record of the current page.
func (t *Table) CallRowAction(name string, record any, form ...Bag) *Result {
	t.visit.t.Helper()

	return t.call(name, firstBag(form), t.rowToSend(record), nil)
}

// OpenRowAction opens a row action's modal for a record of the current page.
func (t *Table) OpenRowAction(name string, record any) *Modal {
	t.visit.t.Helper()

	return openModal(t.visit, t.visit.action(name, t.node.node), t.rowToSend(record), nil)
}

// CallBulkAction runs a bulk action on these records.
func (t *Table) CallBulkAction(name string, records []any, form ...Bag) *Result {
	t.visit.t.Helper()

	return t.call(name, firstBag(form), Bag{}, keysOf(t.visit.t, records))
}

// CallAction runs a table header action.
func (t *Table) CallAction(name string, form ...Bag) *Result {
	t.visit.t.Helper()

	return t.call(name, firstBag(form), Bag{}, nil)
}

// Rows is the current page of rows, as the client receives them.
func (t *Table) Rows() []Bag {
	t.visit.t.Helper()

	return effectList(t.data()["data"])
}

// SetCell posts an inline-editable cell: the column's rules and OnSave run.
func (t *Table) SetCell(record any, column string, value any) *Result {
	t.visit.t.Helper()
	row := t.rowToSend(record)
	res := t.visit.http.action(t.visit.endpoint("cell", t.name)+"/"+column, Bag{"id": row["_key"], "value": value})
	t.fetched = nil
	r := &Result{t: t.visit.t, response: res, subject: "Cell [" + column + "]", errors: map[string][]string{}}
	if res.Status == 200 {
		r.effects = effectList(res.bag()["effects"])
	}
	if res.Status == 422 {
		r.errors = messages(bag(res.bag()["errors"]))
	}

	return r
}

func (t *Table) call(name string, form, row Bag, selection []any) *Result {
	t.visit.t.Helper()
	res := runAction(t.visit, t.visit.action(name, t.node.node), form, row, selection)
	t.fetched = nil

	return res
}

func (t *Table) with(k string, value any) *Table {
	admin.DataSet(t.query, k, value)
	t.fetched = nil

	return t
}

func (t *Table) loaded() *Response {
	t.visit.t.Helper()
	if t.fetched == nil {
		t.visit.t.Fatalf("admintest: table [%s] has no rows for its current query: call Fetch first", t.name)
	}

	return t.fetched
}

func (t *Table) data() Bag {
	t.visit.t.Helper()
	res := t.loaded()
	if res.Status != 200 {
		t.visit.t.Fatalf("admintest: table [%s] responded %d: %.500s", t.name, res.Status, res.Body)
	}

	return bag(res.bag()["data"])
}

func (t *Table) shownKeys() []string {
	t.visit.t.Helper()
	out := []string{}
	for _, row := range t.Rows() {
		out = append(out, keyText(t.visit.t, row))
	}

	return out
}

func (t *Table) rowToSend(record any) Bag {
	t.visit.t.Helper()
	if t.fetched == nil {
		t.Fetch()
	}
	if t.fetched.Status != 200 {
		return Bag{"_key": key(t.visit.t, record)}
	}

	return t.row(record)
}

func (t *Table) row(record any) Bag {
	t.visit.t.Helper()
	want := keyText(t.visit.t, record)
	for _, row := range t.Rows() {
		if keyText(t.visit.t, row) == want {
			return row
		}
	}
	t.visit.t.Fatalf("admintest: record [%s] is not on the current page of table [%s]. Shown keys: %v", want, t.name, t.shownKeys())

	return nil
}

// checked is false on a page that did not render: queries go out unchecked.
func (t *Table) checked() bool { return t.visit.rendered() }

func (t *Table) column(name string) {
	t.visit.t.Helper()
	if t.checked() && !slices.Contains(t.columnNames(), name) {
		t.visit.t.Fatalf("admintest: table [%s] has no visible column [%s]. Columns: %v", t.name, name, t.columnNames())
	}
}

func (t *Table) columns() []Bag { return effectList(t.node.options()["columns"]) }

func (t *Table) columnNames() []string {
	out := []string{}
	for _, c := range t.columns() {
		if n, ok := c["name"].(string); ok {
			out = append(out, n)
		}
	}

	return out
}

func (t *Table) columnHas(name, flag string) bool {
	return slices.ContainsFunc(t.columns(), func(c Bag) bool { return c["name"] == name && c[flag] == true })
}

func (t *Table) anyColumn(flag string) bool {
	return slices.ContainsFunc(t.columns(), func(c Bag) bool { return c[flag] == true })
}

func firstBag(list []Bag) Bag {
	if len(list) == 0 || list[0] == nil {
		return Bag{}
	}

	return list[0]
}
