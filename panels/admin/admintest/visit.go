package admintest

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
)

var endpointSegments = map[string]string{
	"form": "forms", "action": "actions", "table": "tables", "data": "data",
	"selectCreate": "select-create", "selectOptions": "select-options", "daterangeRanges": "daterange-ranges",
	"liveRegion": "live-region", "relationSearch": "relation-search", "relationCreate": "relation-create",
	"upload": "uploads", "cell": "cells",
}

// visit is one page visit and what every tester on it shares.
type visit struct {
	t        testing.TB
	http     *client
	path     string
	url      string
	response *Response
}

func (v *visit) rendered() bool { return v.response.Status == 200 }

func (v *visit) endpoint(endpoint, name string) string {
	v.t.Helper()
	segment, ok := endpointSegments[endpoint]
	if !ok {
		v.t.Fatalf("admintest: unknown endpoint [%s]", endpoint)
	}
	base := strings.TrimRight(v.url, "/") + "/" + segment
	if name == "" {
		return base
	}

	return base + "/" + url.PathEscape(name)
}

func (v *visit) props() Bag {
	v.t.Helper()
	if !v.rendered() {
		v.t.Fatalf("admintest: page [%s] responded %d, so it has no structure to check", v.path, v.response.Status)
	}

	return bag(v.response.bag()["props"])
}

func (v *visit) trees() any {
	v.t.Helper()
	props := v.props()

	return []any{props["structure"], props["headerActions"]}
}

func (v *visit) record(form string) Bag {
	v.t.Helper()
	if form == "" || !v.rendered() {
		return Bag{}
	}

	return clone(bag(bag(v.props()["data"])[form]))
}

func (v *visit) labels(form string) map[string]string {
	out := map[string]string{}
	if form == "" || !v.rendered() {
		return out
	}
	for _, e := range fields(v.trees(), "") {
		if label, ok := e.options()["label"].(string); ok && e.form == form {
			out[e.name()] = label
		}
	}

	return out
}

func (v *visit) fieldNames(form string) map[string]bool {
	out := map[string]bool{}
	for _, e := range fields(v.trees(), "") {
		if e.form == form {
			out[e.name()] = true
		}
	}

	return out
}

// action finds an action under tree (the page when nil); a page that did not
// render sends calls blind.
func (v *visit) action(name string, tree any) entry {
	v.t.Helper()
	if !v.rendered() {
		return blind("action", name)
	}
	if tree == nil {
		tree = v.trees()
	}
	if found := named(tree, "action", name); len(found) > 0 {
		return found[0]
	}
	v.t.Fatalf("admintest: %s", v.missing("Action", name, ofKind(tree, "action")))

	return entry{}
}

// field prefers a page form's field over a modal form's field of the same name.
func (v *visit) field(name string) entry {
	v.t.Helper()
	all := fields(v.trees(), name)
	for _, e := range all {
		if e.modal == "" {
			return e
		}
	}
	if len(all) > 0 {
		return all[0]
	}
	v.t.Fatalf("admintest: %s", v.missing("Field", name, fields(v.trees(), "")))

	return entry{}
}

func (v *visit) missing(what, name string, present []entry) string {
	return fmt.Sprintf("%s [%s] is not on page [%s]: hidden, excluded or unknown. On the page: %ss %s.",
		what, name, v.path, strings.ToLower(what), nameList(present))
}

// blind stands in for a node of a page that did not render.
func blind(kind, name string) entry {
	options := Bag{}
	if kind == "action" {
		options["spec"] = Bag{"type": "server", "needs": []any{"form", "row", "selection"}}
	}

	return entry{node: Bag{"kind": kind, "name": name, "options": options, "meta": Bag{}}}
}
