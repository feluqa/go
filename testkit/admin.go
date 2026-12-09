// Package admintest drives a feluqa panel in tests the way the React client
// does: it visits a page, reads the structure it shipped, and calls the
// page's real endpoints, so the page gate, authorize() and validation all run.
//
//	client := tests.New(t).ActingAs(&admin)
//	panel := admintest.New(t, client.Client, "/admin")
//	page := panel.Page("posts/{post}/edit", admintest.Params{"post": 1}).AssertOK()
//	page.Form("post").Fill(admintest.Bag{"slug": "taken"}).Submit().AssertHasErrors("slug")
//
// There is no implicit login: the webtest client acts as whoever it acts as.
package admintest

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/webtest"
)

// Bag is a JSON object: form values, a row, a query.
type Bag = map[string]any

// Params fill a page path's {placeholders}.
type Params = map[string]any

// Panel is one panel under test.
type Panel struct {
	t      testing.TB
	http   *client
	prefix string
}

// New tests the panel served under prefix through the webtest client.
func New(t testing.TB, http *webtest.Client, prefix string) *Panel {
	t.Helper()

	return &Panel{t: t, http: &client{t: t, web: http}, prefix: strings.TrimRight(prefix, "/")}
}

var placeholder = regexp.MustCompile(`\{([^}/]+)\}`)

// Page visits a page by its Page.Path, "posts/{post}/edit", with its params.
func (p *Panel) Page(path string, params ...Params) *Page {
	p.t.Helper()
	values := Params{}
	for _, list := range params {
		for k, v := range list {
			values[k] = v
		}
	}
	missing := ""
	filled := placeholder.ReplaceAllStringFunc(path, func(match string) string {
		name := strings.Trim(match, "{}")
		value, ok := values[name]
		if !ok {
			missing = name
		}

		return url.PathEscape(fmt.Sprint(key(p.t, value)))
	})
	if missing != "" {
		p.t.Fatalf("admintest: page [%s] needs the [%s] param", path, missing)
	}
	full := p.prefix + "/" + strings.Trim(filled, "/")

	return &Page{visit: &visit{t: p.t, http: p.http, path: path, url: full, response: p.http.visit(full)}}
}
