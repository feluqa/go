package admintest

import (
	"net/url"
	"strings"
	"testing"

	"go.feluqa.numerimondes.com/panels/admin"
)

// Result is the outcome of a form submit or an action call. A form's Inertia
// redirect with flashed effects and session errors, and an action's JSON
// {effects} and 422, land in the same assertions.
type Result struct {
	t        testing.TB
	response *Response
	effects  []Bag
	errors   map[string][]string
	subject  string
	labels   map[string]string
	redirect string
}

// Response is the raw response, for a check the tester does not cover.
func (r *Result) Response() *Response { return r.response }

// Effects are the effects that arrived, in order.
func (r *Result) Effects() []Bag { return r.effects }

// Errors are the validation messages per field.
func (r *Result) Errors() map[string][]string { return r.errors }

// AssertHasErrors checks validation failed for these fields.
func (r *Result) AssertHasErrors(fields ...string) *Result {
	r.t.Helper()
	if len(r.errors) == 0 {
		r.t.Fatalf("admintest: %s has no validation errors", r.subject)
	}
	for _, f := range fields {
		r.fieldHasError(f)
	}

	return r
}

// AssertError checks the field failed with rule ("required", "max:200"), matched
// by the message it renders, or with that exact message.
func (r *Result) AssertError(field, ruleOrMessage string) *Result {
	r.t.Helper()
	r.fieldHasError(field)
	candidates := append([]string{ruleOrMessage}, admin.RuleMessages(field, ruleOrMessage, r.labels[field])...)
	// A translatable field's locale key reads as "Label (en)".
	if root, locale, ok := strings.Cut(field, "."); ok && r.labels[root] != "" {
		candidates = append(candidates, admin.RuleMessages(field, ruleOrMessage, r.labels[root]+" ("+locale+")")...)
	}
	for _, got := range r.errors[field] {
		for _, want := range candidates {
			if got == want {
				return r
			}
		}
	}
	r.t.Fatalf("admintest: %s error on [%s] is not [%s]: %s", r.subject, field, ruleOrMessage, show(r.errors[field]))

	return r
}

// AssertHasNoErrors checks validation passed, or that none of these fields
// failed. A refused or failed call (403, 404, 5xx) fails it.
func (r *Result) AssertHasNoErrors(fields ...string) *Result {
	r.t.Helper()
	if s := r.response.Status; s >= 400 && s != 422 {
		r.t.Fatalf("admintest: %s failed with %d: %.500s", r.subject, s, r.response.Body)
	}
	if len(fields) == 0 && len(r.errors) > 0 {
		r.t.Fatalf("admintest: %s has validation errors: %s", r.subject, show(r.errors))
	}
	for _, f := range fields {
		if msgs, ok := r.errors[f]; ok {
			r.t.Fatalf("admintest: %s has errors on [%s]: %s", r.subject, f, show(msgs))
		}
	}

	return r
}

// AssertEffect checks an effect of this kind arrived with these fields.
func (r *Result) AssertEffect(kind string, fields ...Bag) *Result {
	r.t.Helper()
	want := Bag{}
	if len(fields) > 0 {
		want = fields[0]
	}
	for _, e := range r.effects {
		if e["kind"] == kind && subset(want, e) {
			return r
		}
	}
	r.t.Fatalf("admintest: %s sent no [%s] effect matching %s. Effects: %s", r.subject, kind, show(want), show(r.effects))

	return r
}

// AssertNoEffects checks no effect of this kind arrived, or none at all.
func (r *Result) AssertNoEffects(kind ...string) *Result {
	r.t.Helper()
	for _, e := range r.effects {
		if len(kind) == 0 || e["kind"] == kind[0] {
			r.t.Fatalf("admintest: %s sent effects: %s", r.subject, show(r.effects))
		}
	}

	return r
}

// AssertNotified checks a toast with this message, at this level when given.
func (r *Result) AssertNotified(message string, level ...string) *Result {
	r.t.Helper()
	fields := Bag{"message": message}
	if len(level) > 0 {
		fields["level"] = level[0]
	}

	return r.AssertEffect("notify", fields)
}

// AssertRedirect checks the client is sent elsewhere: a redirect effect or an
// HTTP redirect other than the form's way back; to this URL when given.
func (r *Result) AssertRedirect(to ...string) *Result {
	r.t.Helper()
	targets := []string{}
	if r.redirect != "" {
		targets = append(targets, r.redirect)
	}
	for _, e := range r.effects {
		if href, ok := e["href"].(string); ok && e["kind"] == "redirect" && href != "" {
			targets = append(targets, href)
		}
	}
	if len(targets) == 0 {
		r.t.Fatalf("admintest: %s redirected nowhere", r.subject)
	}
	if len(to) == 0 {
		return r
	}
	for _, target := range targets {
		if absolute(target) == absolute(to[0]) {
			return r
		}
	}
	r.t.Fatalf("admintest: %s did not redirect to [%s]: %v", r.subject, to[0], targets)

	return r
}

// AssertModalClosed checks a closeModal effect.
func (r *Result) AssertModalClosed() *Result { r.t.Helper(); return r.AssertEffect("closeModal") }

// AssertHalted checks the modal stayed open with a message (haltModal).
func (r *Result) AssertHalted(message ...string) *Result {
	r.t.Helper()
	if len(message) > 0 {
		return r.AssertEffect("haltModal", Bag{"message": message[0]})
	}

	return r.AssertEffect("haltModal")
}

// AssertTableRefreshed checks a refreshTable effect, for this table when named.
func (r *Result) AssertTableRefreshed(table ...string) *Result {
	r.t.Helper()
	if len(table) > 0 {
		return r.AssertEffect("refreshTable", Bag{"table": table[0]})
	}

	return r.AssertEffect("refreshTable")
}

// AssertForbidden checks a 403 from the page gate or an authorize() check.
func (r *Result) AssertForbidden() *Result { r.t.Helper(); return r.AssertStatus(403) }

// AssertOK checks the call went through: a 2xx, or a form's way back without
// errors. Any other redirect is not ok; check a handler's with AssertRedirect.
func (r *Result) AssertOK() *Result {
	r.t.Helper()
	s := r.response.Status
	back := s >= 300 && s < 400 && r.redirect == "" && len(r.errors) == 0
	if s >= 300 && !back {
		r.t.Fatalf("admintest: %s responded %d (to %q)", r.subject, s, r.redirect)
	}

	return r
}

// AssertStatus checks the HTTP status: 422 for an action's validation failure.
func (r *Result) AssertStatus(status int) *Result {
	r.t.Helper()
	if r.response.Status != status {
		r.t.Fatalf("admintest: %s responded %d, expected %d", r.subject, r.response.Status, status)
	}

	return r
}

func (r *Result) fieldHasError(field string) {
	r.t.Helper()
	if _, ok := r.errors[field]; !ok {
		r.t.Fatalf("admintest: %s has no error on [%s]. Errors: %s", r.subject, field, show(r.errors))
	}
}

// subset is true when every key of want holds a loosely equal value in got.
func subset(want, got Bag) bool {
	for k, v := range want {
		if !looseEqual(v, got[k]) {
			return false
		}
	}

	return true
}

func absolute(target string) string {
	base, _ := url.Parse("http://localhost/")
	u, err := base.Parse(target)
	if err != nil {
		return target
	}

	return u.String()
}
