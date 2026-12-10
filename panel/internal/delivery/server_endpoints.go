package delivery

import (
	"errors"
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/panel/internal/httpkit"
	pagebuilder "go.feluqa.numerimondes.com/panel/page"
	"go.feluqa.numerimondes.com/panel/request"
	"go.laravel.com/web"
	"net/http"
)

// endpointCtx is one endpoint call: the resolved page, the pattern's args and the panel.
type endpointCtx struct {
	panel *Server
	r     *web.Request
	res   *resolved
	args  []string
	input map[string]any
	// issuedHere are paths stored during this call without a session (MCP {url} uploads).
	issuedHere map[string][]string
}

func (c *endpointCtx) ctx() *request.Ctx { return c.res.ctx.Ctx }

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

var endpoints []httpkit.Endpoint[*endpointCtx]

func init() {
	endpoints = append(endpoints, formEndpoints()...)
	endpoints = append(endpoints, tableEndpoints()...)
	endpoints = append(endpoints, fieldEndpoints()...)
	endpoints = append(endpoints, dataEndpoints()...)
	endpoints = append(endpoints, uploadEndpoints()...)
	endpoints = append(endpoints, exportEndpoints()...)
}

func (p *Server) endpoint(r *web.Request, path string) *web.Response {
	routed := p.routeEndpoints(path)
	match := httpkit.MatchEndpoint(r.Method, routed)
	if match == nil {
		if len(routed) > 0 {
			return httpkit.JSONStatus(http.StatusMethodNotAllowed, "Method not allowed")
		}

		return nil
	}
	if denied := p.denyGuest(r, match.Page, true); denied != nil {
		return denied
	}
	res, err := p.resolve(r, match.Page, match.Params)
	if err != nil {
		return ErrorResponse(err)
	}
	c := &endpointCtx{panel: p, r: r, res: res, args: match.Args}
	body, err := match.Endpoint.Run(c)
	if err != nil {
		return ErrorResponse(err)
	}
	if response, ok := body.(*web.Response); ok {
		return response
	}
	wired, err := wire.Materialize(c.ctx(), body)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(wired)
}

func asHTTP(err error, target **request.HTTPError) bool { return errors.As(err, target) }

func (p *Server) routeEndpoints(path string) []httpkit.EndpointMatch[*endpointCtx, pagebuilder.Page] {
	return httpkit.RouteEndpoints(path, endpoints, func(path string) (*pagebuilder.Page, map[string]string) {
		return FindPage(p.Services.Pages(), path)
	})
}
