package admintest

import (
	"sort"
	"strings"

	"go.feluqa.numerimondes.com/panels/admin"
)

// Form is one form on the page: fill over its record, then submit or call one of its actions.
type Form struct {
	visit *visit
	name  string
	data  Bag
}

// Fill sets values over the prefilled record; dotted keys reach nested fields.
func (f *Form) Fill(data Bag) *Form {
	f.visit.t.Helper()
	var known map[string]bool
	if f.visit.rendered() {
		known = f.visit.fieldNames(f.name)
	}
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		root, _, _ := strings.Cut(k, ".")
		_, inRecord := f.data[root]
		if known != nil && !known[root] && !inRecord {
			f.visit.t.Fatalf("admintest: form [%s] has no field [%s]", f.name, root)
		}
		admin.DataSet(f.data, k, data[k])
	}

	return f
}

// Submit posts the form to its submit handler.
func (f *Form) Submit() *Result { f.visit.t.Helper(); return submitForm(f.visit, f.name, f.data) }

// CallAction runs an action inside the form with the filled values.
func (f *Form) CallAction(name string) *Result {
	f.visit.t.Helper()
	var scope any
	if f.visit.rendered() {
		found := named(f.visit.trees(), "form", f.name)
		if len(found) == 0 {
			f.visit.t.Fatalf("admintest: form [%s] is not on the page", f.name)
		}
		scope = found[0].node
	}

	return runAction(f.visit, f.visit.action(name, scope), f.data, Bag{}, nil)
}
