package admintest

import (
	"html"
	"regexp"
	"strings"

	"go.feluqa.numerimondes.com/panels/admin"
)

// Call is what an action call sends: form values, the clicked row (a row, a
// record or its key) and the selection.
type Call struct {
	Form      Bag
	Row       any
	Selection []any
}

// Page is a visited page: assertions on the wire it shipped, and the forms,
// tables and actions it offers.
type Page struct{ visit *visit }

// Response is the page visit's raw response.
func (p *Page) Response() *Response { return p.visit.response }

// URL is the page's URL, or one of its endpoints: URL("action", "publish").
func (p *Page) URL(endpoint ...string) string {
	p.visit.t.Helper()
	switch len(endpoint) {
	case 0:
		return p.visit.url
	case 1:
		return p.visit.endpoint(endpoint[0], "")
	}

	return p.visit.endpoint(endpoint[0], endpoint[1])
}

// AssertOK checks the page rendered: 200.
func (p *Page) AssertOK() *Page { p.visit.t.Helper(); return p.AssertStatus(200) }

// AssertForbidden checks the page gate refused: 403.
func (p *Page) AssertForbidden() *Page { p.visit.t.Helper(); return p.AssertStatus(403) }

// AssertStatus checks the page visit's status.
func (p *Page) AssertStatus(status int) *Page {
	p.visit.t.Helper()
	if got := p.visit.response.Status; got != status {
		p.visit.t.Fatalf("admintest: page [%s] responded %d, expected %d%s", p.visit.path, got, status, failure(p.visit.response))
	}

	return p
}

// AssertTitle checks the page title the header shows.
func (p *Page) AssertTitle(title string) *Page {
	p.visit.t.Helper()
	if got := p.visit.props()["title"]; got != title {
		p.visit.t.Fatalf("admintest: the page title is %s, expected %s", show(got), show(title))
	}

	return p
}

// AssertFieldVisible checks the field is on the wire and not hidden.
func (p *Page) AssertFieldVisible(name string) *Page {
	p.visit.t.Helper()
	if p.visit.field(name).meta()["hidden"] == true {
		p.visit.t.Fatalf("admintest: field [%s] is hidden", name)
	}

	return p
}

// AssertFieldHidden checks the field is off the wire or hidden.
func (p *Page) AssertFieldHidden(name string) *Page {
	p.visit.t.Helper()
	for _, e := range fields(p.visit.trees(), name) {
		if e.meta()["hidden"] != true {
			p.visit.t.Fatalf("admintest: field [%s] is visible", name)
		}
	}

	return p
}

// AssertFieldDisabled checks the field is on the wire and disabled.
func (p *Page) AssertFieldDisabled(name string) *Page {
	p.visit.t.Helper()
	if p.visit.field(name).meta()["disabled"] != true {
		p.visit.t.Fatalf("admintest: field [%s] is not disabled", name)
	}

	return p
}

// AssertFieldEnabled checks the field is on the wire and not disabled.
func (p *Page) AssertFieldEnabled(name string) *Page {
	p.visit.t.Helper()
	if p.visit.field(name).meta()["disabled"] == true {
		p.visit.t.Fatalf("admintest: field [%s] is disabled", name)
	}

	return p
}

// AssertFieldValue checks the form's record holds value; dotted names reach nested fields.
func (p *Page) AssertFieldValue(name string, value any) *Page {
	p.visit.t.Helper()
	root, _, _ := strings.Cut(name, ".")
	e := p.visit.field(root)
	if e.modal != "" {
		p.visit.t.Fatalf("admintest: field [%s] sits in modal [%s]: open it with OpenAction and use AssertFormData", name, e.modal)
	}
	if got := admin.DataGet(p.visit.record(e.form), name); !looseEqual(got, value) {
		p.visit.t.Fatalf("admintest: field [%s] holds %s, expected %s", name, show(got), show(value))
	}

	return p
}

// AssertActionVisible checks the action is on the wire and not hidden.
func (p *Page) AssertActionVisible(name string) *Page {
	p.visit.t.Helper()
	p.visit.props()
	if p.visit.action(name, nil).meta()["hidden"] == true {
		p.visit.t.Fatalf("admintest: action [%s] is hidden", name)
	}

	return p
}

// AssertActionHidden checks the action is off the wire or hidden.
func (p *Page) AssertActionHidden(name string) *Page {
	p.visit.t.Helper()
	for _, e := range named(p.visit.trees(), "action", name) {
		if e.meta()["hidden"] != true {
			p.visit.t.Fatalf("admintest: action [%s] is visible", name)
		}
	}

	return p
}

// Form is a form on the page; the name may be left out when one form sits outside modals.
func (p *Page) Form(name ...string) *Form {
	v := p.visit
	v.t.Helper()
	if len(name) > 0 && !v.rendered() {
		return &Form{visit: v, name: name[0], data: Bag{}}
	}
	outside := []entry{}
	for _, e := range ofKind(v.trees(), "form") {
		if e.modal == "" {
			outside = append(outside, e)
		}
	}
	picked := ""
	switch {
	case len(name) > 0:
		picked = name[0]
	case len(outside) == 1:
		picked = outside[0].name()
	default:
		v.t.Fatalf("admintest: the page has %d forms; name one: %s", len(outside), nameList(outside))
	}
	found := named(v.trees(), "form", picked)
	if len(found) == 0 {
		v.t.Fatalf("admintest: %s", v.missing("Form", picked, outside))
	}
	for _, e := range found {
		if e.modal == "" {
			return &Form{visit: v, name: picked, data: v.record(picked)}
		}
	}
	v.t.Fatalf("admintest: form [%s] sits in modal [%s]: open it with OpenAction", picked, found[0].modal)

	return nil
}

// Table is a table on the page; the name may be left out with one table.
func (p *Page) Table(name ...string) *Table {
	v := p.visit
	v.t.Helper()
	if len(name) > 0 && !v.rendered() {
		return newTable(v, name[0], blind("table", name[0]))
	}
	tables := ofKind(v.trees(), "table")
	picked := ""
	switch {
	case len(name) > 0:
		picked = name[0]
	case len(tables) == 1:
		picked = tables[0].name()
	default:
		v.t.Fatalf("admintest: the page has %d tables; name one: %s", len(tables), nameList(tables))
	}
	found := named(v.trees(), "table", picked)
	if len(found) == 0 {
		v.t.Fatalf("admintest: %s", v.missing("Table", picked, tables))
	}

	return newTable(v, picked, found[0])
}

// Fill fills the page's only form.
func (p *Page) Fill(data Bag) *Form { p.visit.t.Helper(); return p.Form().Fill(data) }

// CallAction runs a page action the way its spec says: a server call, a modal
// opened, filled and submitted, or a form submit.
func (p *Page) CallAction(name string, call ...Call) *Result {
	p.visit.t.Helper()
	c := firstCall(call)

	return runAction(p.visit, p.visit.action(name, nil), c.Form, rowOf(p.visit.t, c.Row), keysOf(p.visit.t, c.Selection))
}

// OpenAction opens a modal action: its query runs, nothing is submitted.
func (p *Page) OpenAction(name string, call ...Call) *Modal {
	p.visit.t.Helper()
	c := firstCall(call)

	return openModal(p.visit, p.visit.action(name, nil), rowOf(p.visit.t, c.Row), keysOf(p.visit.t, c.Selection))
}

func firstCall(calls []Call) Call {
	if len(calls) == 0 {
		return Call{}
	}

	return calls[0]
}

var errorTitle = regexp.MustCompile(`<title>([^<]*)</title>`)

// failure is a server error's message (a page edit naming a missing key), as
// the debug error page or the JSON error carries it.
func failure(res *Response) string {
	if res.Status < 500 {
		return ""
	}
	if message, ok := res.bag()["message"].(string); ok && message != "" {
		return ": " + message
	}
	if m := errorTitle.FindStringSubmatch(res.Body); m != nil {
		return ": " + html.UnescapeString(m[1])
	}

	return ""
}
