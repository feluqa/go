package admintest

import (
	"sort"

	"go.feluqa.numerimondes.com/panels/admin"
)

// Modal is an opened modal action: the data its query loaded, then a submit
// through one of its actions.
type Modal struct {
	visit     *visit
	name      string
	body      any
	form      string
	data      Bag
	row       Bag
	selection []any
	response  *Response
}

// Response is the query response, nil when the modal has no query.
func (m *Modal) Response() *Response { return m.response }

// AssertForbidden checks the query was refused: 403.
func (m *Modal) AssertForbidden() *Modal {
	m.visit.t.Helper()
	if m.response == nil {
		m.visit.t.Fatalf("admintest: modal [%s] has no query to refuse", m.name)
	}
	if m.response.Status != 403 {
		m.visit.t.Fatalf("admintest: modal [%s] query responded %d, expected 403", m.name, m.response.Status)
	}

	return m
}

// AssertFormData checks the modal opens with these values; dotted keys reach nested ones.
func (m *Modal) AssertFormData(expected Bag) *Modal {
	m.visit.t.Helper()
	keys := make([]string, 0, len(expected))
	for k := range expected {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if got := admin.DataGet(m.data, k); !looseEqual(got, expected[k]) {
			m.visit.t.Fatalf("admintest: modal [%s] opens with a different [%s]: %s. Data: %s", m.name, k, show(got), show(m.data))
		}
	}

	return m
}

// Fill sets form values over what the modal opened with.
func (m *Modal) Fill(data Bag) *Modal {
	for k, v := range data {
		admin.DataSet(m.data, k, v)
	}

	return m
}

// Submit submits through the modal's one action that takes its form.
func (m *Modal) Submit() *Result {
	m.visit.t.Helper()
	submitting := []entry{}
	for _, e := range ofKind(m.body, "action") {
		if has(e.needs(), "form") || e.specType() == "submit" {
			submitting = append(submitting, e)
		}
	}
	if len(submitting) != 1 {
		m.visit.t.Fatalf("admintest: modal [%s] has %d actions that submit its form (%s); call one with CallAction",
			m.name, len(submitting), nameList(submitting))
	}

	return m.run(submitting[0])
}

// CallAction runs one of the modal's actions by name.
func (m *Modal) CallAction(name string) *Result {
	m.visit.t.Helper()

	return m.run(m.visit.action(name, m.body))
}

func (m *Modal) run(e entry) *Result {
	m.visit.t.Helper()
	switch e.specType() {
	case "submit":
		owner, _ := e.spec()["form"].(string)
		if owner == "" {
			owner = m.form
		}
		if owner == "" {
			m.visit.t.Fatalf("admintest: submit action [%s] sits in no form", e.name())
		}

		return submitForm(m.visit, owner, m.data)
	case "server":
		return postAction(m.visit, e.name(), e.needs(), m.form, m.data, m.row, m.selection)
	}

	return runAction(m.visit, e, m.data, m.row, m.selection)
}
