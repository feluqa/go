package admintest

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"testing"

	"go.laravel.com/webtest"
)

// Response is one answer, read once: status, headers, body and its JSON.
type Response struct {
	Status int
	Header http.Header
	Body   string
	// JSON is the parsed body; an Inertia page's HTML gives its page object.
	JSON any
}

func (r *Response) bag() Bag {
	b, _ := r.JSON.(map[string]any)

	return b
}

// client sends requests the way the React client does, redirects not followed.
type client struct {
	t       testing.TB
	web     *webtest.Client
	version string
}

func (c *client) send(method, target string, body any, header http.Header) *Response {
	c.t.Helper()
	var reader *bytes.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			c.t.Fatalf("admintest: encode body: %v", err)
		}
		reader = bytes.NewReader(raw)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, target, reader)
	for k, v := range header {
		req.Header[k] = v
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res := c.web.WithoutRedirects().Do(req)

	return &Response{Status: res.Status, Header: res.Header, Body: res.Body, JSON: parse(res.Body)}
}

var pageScript = regexp.MustCompile(`(?is)<script\s(?:[^>]*\s)?data-page(?:[\s=][^>]*)?>(.*?)</script>`)

func parse(body string) any {
	var out any
	if json.Unmarshal([]byte(body), &out) == nil {
		return out
	}
	if match := pageScript.FindStringSubmatch(body); match != nil && json.Unmarshal([]byte(match[1]), &out) == nil {
		return out
	}

	return nil
}

// visit is an Inertia visit carrying the asset version (learned from a 409).
func (c *client) visit(target string) *Response {
	c.t.Helper()
	res := c.send(http.MethodGet, target, nil, c.inertia())
	if res.Status == http.StatusConflict && res.Header.Get("X-Inertia-Version") != c.version {
		c.version = res.Header.Get("X-Inertia-Version")
		res = c.send(http.MethodGet, target, nil, c.inertia())
	}

	return res
}

func (c *client) inertia() http.Header {
	return http.Header{"X-Inertia": {"true"}, "X-Inertia-Version": {c.version}, "Accept": {"text/html, application/xhtml+xml"}}
}

// submit is a form post from the page, so back() returns there.
func (c *client) submit(target string, data Bag, from string) *Response {
	c.t.Helper()
	header := c.inertia()
	header.Set("Referer", "http://localhost"+from)

	return c.send(http.MethodPost, target, data, header)
}

// action posts {payload} as JSON.
func (c *client) action(target string, payload Bag) *Response {
	c.t.Helper()

	return c.send(http.MethodPost, target, Bag{"payload": payload}, http.Header{"Accept": {"application/json"}})
}

// fetch is a JSON GET with PHP-style bracketed query params.
func (c *client) fetch(target string, query Bag) *Response {
	c.t.Helper()
	if encoded := phpQuery(query, ""); encoded != "" {
		target += "?" + encoded
	}

	return c.send(http.MethodGet, target, nil, http.Header{"Accept": {"application/json"}})
}

// phpQuery is http_build_query: nested maps as a[b]=c, nils dropped.
func phpQuery(value Bag, prefix string) string {
	keys := make([]string, 0, len(value))
	for k := range value {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := []string{}
	for _, k := range keys {
		name := k
		if prefix != "" {
			name = prefix + "[" + k + "]"
		}
		switch v := value[k].(type) {
		case nil:
		case map[string]any:
			if nested := phpQuery(v, name); nested != "" {
				parts = append(parts, nested)
			}
		case []any:
			list := Bag{}
			for i, item := range v {
				list[itoa(i)] = item
			}
			if nested := phpQuery(list, name); nested != "" {
				parts = append(parts, nested)
			}
		default:
			parts = append(parts, url.QueryEscape(name)+"="+url.QueryEscape(text(v)))
		}
	}

	return strings.Join(parts, "&")
}
