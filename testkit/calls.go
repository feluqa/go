package admintest

import (
	"net/http"
	"net/url"
)

// runAction calls an action the way its spec says the client would.
func runAction(v *visit, e entry, form, row Bag, selection []any) *Result {
	v.t.Helper()
	switch e.specType() {
	case "server":
		merged := v.record(e.form)
		for k, val := range form {
			merged[k] = val
		}

		return postAction(v, e.name(), e.needs(), e.form, merged, row, selection)
	case "modal":
		return openModal(v, e, row, selection).Fill(form).Submit()
	case "submit":
		owner, _ := e.spec()["form"].(string)
		if owner == "" {
			owner = e.form
		}
		if owner == "" {
			v.t.Fatalf("admintest: submit action [%s] sits in no form", e.name())
		}

		return (&Form{visit: v, name: owner, data: v.record(owner)}).Fill(form).Submit()
	}
	v.t.Fatalf("admintest: action [%s] is a [%s] action and makes no server call", e.name(), e.specType())

	return nil
}

// postAction is POST actions/{name} with the payload its needs ask for.
func postAction(v *visit, name string, needs []string, form string, data, row Bag, selection []any) *Result {
	v.t.Helper()
	payload := Bag{}
	if has(needs, "form") {
		payload["form"] = data
	}
	if len(row) > 0 {
		payload["row"] = row
	}
	if len(selection) > 0 || has(needs, "selection") {
		if selection == nil {
			selection = []any{}
		}
		payload["selection"] = selection
	}
	if has(needs, "selection") {
		addBulk(v, name, payload)
	}
	res := v.http.action(v.endpoint("action", name), payload)
	body := res.bag()
	r := &Result{t: v.t, response: res, subject: "Action [" + name + "]", labels: v.labels(form), errors: map[string][]string{}}
	if res.Status == 200 {
		r.effects = effectList(body["effects"])
	}
	if res.Status == http.StatusUnprocessableEntity {
		r.errors = messages(bag(body["errors"]))
	}
	if res.Status >= 300 && res.Status < 400 {
		r.redirect = res.Header.Get("Location")
	}

	return r
}

// submitForm posts the form: back to the page with session errors or flashed
// effects, or a redirect.
func submitForm(v *visit, form string, data Bag) *Result {
	v.t.Helper()
	res := v.http.submit(v.endpoint("form", form), data, v.url)
	location := res.Header.Get("Location")
	back := location != "" && sameURL(location, v.url)
	r := &Result{t: v.t, response: res, subject: "Form [" + form + "]", labels: v.labels(form), errors: map[string][]string{}}
	if back {
		followed := v.http.visit(v.url).bag()
		r.errors = messages(bag(bag(followed["props"])["errors"]))
		if len(r.errors) == 0 {
			r.effects = effectList(bag(followed["flash"])["feluqa.effects"])
		}
	} else {
		r.redirect = location
		if r.redirect == "" {
			r.redirect = res.Header.Get("X-Inertia-Location")
		}
	}

	return r
}

// openModal opens a modal action: its query runs with the row and selection.
func openModal(v *visit, e entry, row Bag, selection []any) *Modal {
	v.t.Helper()
	if e.specType() != "modal" {
		v.t.Fatalf("admintest: action [%s] is not a modal", e.name())
	}
	body := e.spec()["body"]
	form := ""
	if forms := ofKind(body, "form"); len(forms) > 0 {
		form = forms[0].name()
	}
	m := &Modal{visit: v, name: e.name(), body: body, form: form, row: row, selection: selection}
	if e.spec()["query"] != true {
		m.data = v.record(form)

		return m
	}
	payload := Bag{}
	if len(row) > 0 {
		payload["row"] = row
	}
	if len(selection) > 0 {
		payload["selection"] = selection
	}
	addBulk(v, e.name(), payload)
	m.response = v.http.action(v.endpoint("action", e.name())+"/data", payload)
	m.data = Bag{}
	if m.response.Status == 200 {
		if data, ok := m.response.bag()["data"].(map[string]any); ok {
			m.data = data
		}
	}

	return m
}

func addBulk(v *visit, action string, payload Bag) {
	if !v.rendered() {
		return
	}
	if table := bulkTable(v.trees(), action); table != "" {
		payload["bulk"] = Bag{"table": table, "all": false}
	}
}

func has(list []string, item string) bool {
	for _, x := range list {
		if x == item {
			return true
		}
	}

	return false
}

func effectList(v any) []Bag {
	list, _ := v.([]any)
	out := []Bag{}
	for _, item := range list {
		if b, ok := item.(map[string]any); ok {
			out = append(out, b)
		}
	}

	return out
}

// messages are each field's messages as a list: the session holds one, a 422 a list.
func messages(errors Bag) map[string][]string {
	out := map[string][]string{}
	for k, v := range errors {
		switch m := v.(type) {
		case []any:
			for _, one := range m {
				out[k] = append(out[k], text(one))
			}
		default:
			out[k] = []string{text(m)}
		}
	}

	return out
}

func sameURL(a, b string) bool {
	base, _ := url.Parse("http://localhost/")
	ua, errA := base.Parse(a)
	ub, errB := base.Parse(b)

	return errA == nil && errB == nil && ua.String() == ub.String()
}
