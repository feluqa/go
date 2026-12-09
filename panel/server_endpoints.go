package panel

import (
	"errors"
	"net/http"
	"net/url"
	"sort"
	"strings"

	formspkg "go.feluqa.numerimondes.com/forms"
	"go.laravel.com/session"
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

// endpointCtx is one endpoint call: the resolved page, the pattern's args and the panel.
type endpointCtx struct {
	panel *Panel
	r     *web.Request
	res   *resolved
	args  []string
	input map[string]any
	// issuedHere are paths stored during this call without a session (MCP {url} uploads).
	issuedHere map[string][]string
}

func (c *endpointCtx) ctx() *Ctx { return c.res.ctx.Ctx }

func (c *endpointCtx) arg(i int) string {
	if i < len(c.args) {
		return c.args[i]
	}

	return ""
}

// body is the trimmed JSON body, read once.
func (c *endpointCtx) body() map[string]any {
	if c.input == nil {
		c.input = c.panel.readInput(c.r)
	}

	return c.input
}

// endpoint is one route of the page-scoped cluster: the segments after the page path.
type endpoint struct {
	method  string
	pattern []string
	// run answers a JSON body, or a finished *web.Response.
	run func(c *endpointCtx) (any, error)
}

var endpoints []endpoint

func init() {
	endpoints = append(endpoints, formEndpoints()...)
	endpoints = append(endpoints, tableEndpoints()...)
	endpoints = append(endpoints, fieldEndpoints()...)
	endpoints = append(endpoints, dataEndpoints()...)
	endpoints = append(endpoints, uploadEndpoints()...)
	endpoints = append(endpoints, exportEndpoints()...)
}

type endpointMatch struct {
	endpoint *endpoint
	page     *Page
	params   map[string]string
	args     []string
}

// routeEndpoints is every endpoint the path could be, paired with the page that owns it.
func (p *Panel) routeEndpoints(path string) []endpointMatch {
	segments := splitPath(path)
	out := []endpointMatch{}
	for i := range endpoints {
		e := &endpoints[i]
		if len(segments) < len(e.pattern) {
			continue
		}
		// The home page ("") owns endpoints too, unless a page has that exact path.
		if len(segments) == len(e.pattern) {
			if page, _ := findPage(p.Pages, path); page != nil {
				continue
			}
		}
		tail := segments[len(segments)-len(e.pattern):]
		args := []string{}
		fits := true
		for j, part := range e.pattern {
			switch {
			case strings.HasPrefix(part, ":"):
				value, err := url.PathUnescape(tail[j])
				if err != nil {
					fits = false
				}
				args = append(args, value)
			case part != tail[j]:
				fits = false
			}
		}
		if !fits {
			continue
		}
		page, params := findPage(p.Pages, strings.Join(segments[:len(segments)-len(e.pattern)], "/"))
		if page != nil {
			out = append(out, endpointMatch{endpoint: e, page: page, params: params, args: args})
		}
	}

	return out
}

// matchEndpoint is the endpoint the request's method and path call, nil for none.
func (p *Panel) matchEndpoint(r *web.Request, path string) *endpointMatch {
	routed := p.routeEndpoints(path)
	for i := range routed {
		if routed[i].endpoint.method == r.Method || (r.Method == http.MethodHead && routed[i].endpoint.method == http.MethodGet) {
			return &routed[i]
		}
	}

	return nil
}

func (p *Panel) endpoint(r *web.Request, path string) *web.Response {
	match := p.matchEndpoint(r, path)
	if match == nil {
		if len(p.routeEndpoints(path)) > 0 {
			return jsonStatus(http.StatusMethodNotAllowed, "Method not allowed")
		}

		return nil
	}
	if denied := p.denyGuest(r, match.page, true); denied != nil {
		return denied
	}
	res, err := p.resolve(r, match.page, match.params)
	if err != nil {
		return errorResponse(err)
	}
	c := &endpointCtx{panel: p, r: r, res: res, args: match.args}
	body, err := match.endpoint.run(c)
	if err != nil {
		return errorResponse(err)
	}
	if response, ok := body.(*web.Response); ok {
		return response
	}
	wired, err := Materialize(c.ctx(), body)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(wired)
}

func asHTTP(err error, target **HTTPError) bool { return errors.As(err, target) }

// flashErrors puts validation errors in the session's default bag; Inertia's
// middleware hands the first message per key to the page (under the visit's error bag).
func flashErrors(r *web.Request, errs formspkg.ValidationErrors) {
	if !r.HasSession() {
		return
	}
	keys := make([]string, 0, len(errs))
	for key := range errs {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	fields := validation.Errors{}
	for _, key := range keys {
		for _, message := range errs[key] {
			fields.Add(key, message)
		}
	}
	r.Session().FlashErrors(session.DefaultBag, fields)
}
