package testkit

import pagebuilder "go.feluqa.numerimondes.com/panel/page"
import (
	"fmt"
	"html"
	"sort"
	"strings"

	panelpkg "go.feluqa.numerimondes.com/panel"
)

// CheckPages renders every page of panel as the client's user, then loads every
// table on it, and reports each one that does not answer 200. A page's View
// runs per request, so a DSL mistake (an unknown option, a duplicate name, a
// mistyped column) only shows on a visit: this one test puts every page in CI.
//
// A page with {params} needs them in params, keyed by its Path; one that has
// none there is reported, so a new record page cannot slip past the check:
//
//	testkit.CheckPages(panel.New(), map[string]testkit.Params{
//		"posts/{post}/edit": {"post": postID},
//	})
//
// A Public page that redirects the signed-in user (a sign-in screen behind
// auth.RedirectIfAuthenticated) passes: visit it as a guest in its own test.
func (p *Panel) CheckPages(panel *panelpkg.Panel, params map[string]Params) {
	p.t.Helper()
	for _, page := range panel.Pages {
		if failure := p.checkPage(page, params); failure != "" {
			p.t.Errorf("testkit: page [%s]: %s", page.Path, failure)
		}
	}
	for path := range params {
		if !hasPage(panel, path) {
			p.t.Errorf("testkit: CheckPages got params for [%s], which is not a page of the panel", path)
		}
	}
}

func (p *Panel) checkPage(pg *pagebuilder.Page, params map[string]Params) string {
	path := pg.Path
	values, given := params[path]
	if missing := missingParams(path, values); len(missing) > 0 {
		if !given {
			return fmt.Sprintf("needs params %s: pass them to CheckPages", strings.Join(missing, ", "))
		}

		return fmt.Sprintf("params lack %s", strings.Join(missing, ", "))
	}
	page := p.Page(path, values)
	v := page.visit
	if pg.Public && v.response.Status >= 300 && v.response.Status < 400 {
		return ""
	}
	if !v.rendered() {
		return answered(v.response)
	}
	failures := []string{}
	for _, table := range ofKind(v.trees(), "table") {
		if res := v.http.fetch(v.endpoint("table", table.name()), Bag{}); res.Status != 200 {
			failures = append(failures, fmt.Sprintf("table [%s] %s", table.name(), answered(res)))
		}
	}
	sort.Strings(failures)

	return strings.Join(failures, "; ")
}

func missingParams(path string, values Params) []string {
	out := []string{}
	for _, m := range placeholder.FindAllStringSubmatch(path, -1) {
		if _, ok := values[m[1]]; !ok {
			out = append(out, "{"+m[1]+"}")
		}
	}

	return out
}

func hasPage(panel *panelpkg.Panel, path string) bool {
	for _, page := range panel.Pages {
		if page.Path == path {
			return true
		}
	}

	return false
}

// answered is a failed response in one line: its status and its message.
func answered(res *Response) string {
	message, _ := res.bag()["message"].(string)
	if m := errorTitle.FindStringSubmatch(res.Body); message == "" && m != nil {
		message = html.UnescapeString(m[1])
	}
	if message == "" {
		message = res.Body
		if len(message) > 200 {
			message = message[:200] + "…"
		}
	}

	return fmt.Sprintf("answered %d: %s", res.Status, strings.TrimSpace(message))
}
