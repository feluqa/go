package httpkit

import (
	"net/http"
	"net/url"
	"strings"
)

// Endpoint is one route of the page-scoped cluster: the segments after the page path.
type Endpoint[C any] struct {
	Method  string
	Pattern []string
	// Run answers a JSON body, or a finished *web.Response.
	Run func(c C) (any, error)
}

// EndpointMatch pairs an endpoint with the page that owns it.
type EndpointMatch[C, P any] struct {
	Endpoint *Endpoint[C]
	Page     *P
	Params   map[string]string
	Args     []string
}

// RouteEndpoints is every endpoint the path could be, paired with the page that owns it.
func RouteEndpoints[C, P any](path string, endpoints []Endpoint[C], findPage func(string) (*P, map[string]string)) []EndpointMatch[C, P] {
	segments := SplitPath(path)
	out := []EndpointMatch[C, P]{}
	for i := range endpoints {
		e := &endpoints[i]
		if len(segments) < len(e.Pattern) {
			continue
		}
		// The home page ("") owns endpoints too, unless a page has that exact path.
		if len(segments) == len(e.Pattern) {
			if page, _ := findPage(path); page != nil {
				continue
			}
		}
		tail := segments[len(segments)-len(e.Pattern):]
		args := []string{}
		fits := true
		for j, part := range e.Pattern {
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
		page, params := findPage(strings.Join(segments[:len(segments)-len(e.Pattern)], "/"))
		if page != nil {
			out = append(out, EndpointMatch[C, P]{Endpoint: e, Page: page, Params: params, Args: args})
		}
	}

	return out
}

// MatchEndpoint is the endpoint the request's method and path call, nil for none.
func MatchEndpoint[C, P any](method string, routed []EndpointMatch[C, P]) *EndpointMatch[C, P] {
	for i := range routed {
		if routed[i].Endpoint.Method == method || (method == http.MethodHead && routed[i].Endpoint.Method == http.MethodGet) {
			return &routed[i]
		}
	}

	return nil
}
