package delivery

import (
	mcppkg "go.feluqa.numerimondes.com/mcp"
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/panel/internal/mcpsurface"
	pagebuilder "go.feluqa.numerimondes.com/panel/page"
	"go.feluqa.numerimondes.com/panel/request"
	supportformat "go.feluqa.numerimondes.com/support/format"
	"go.laravel.com/web"
	"net/url"
	"strings"
)

// MCPTools adapts this panel's tools to the protocol package.
func (p *Server) MCPTools() mcppkg.Tools {
	return mcpsurface.Tools{
		Handlers: map[string]mcpsurface.Tool{"search": p.mcpSearch, "query": p.mcpQuery, "execute": p.mcpExecute},
		PagePaths: func() (string, []string) {
			pages := make([]string, len(p.Services.Pages()))
			for i, page := range p.Services.Pages() {
				pages[i] = page.Path
			}
			return p.Prefix(), pages
		},
	}
}

// mcpPages are the pages an agent may see: never public ones (login, reset).
func (p *Server) mcpPages() []*pagebuilder.Page {
	out := []*pagebuilder.Page{}
	for _, page := range p.Services.Pages() {
		if !page.Public && !page.HideFromMCP {
			out = append(out, page)
		}
	}

	return out
}

func (p *Server) mcpPage(id string) (*pagebuilder.Page, error) {
	for _, page := range p.mcpPages() {
		if page.Path == id {
			return page, nil
		}
	}

	return nil, mcppkg.AgentErrorf("Unknown page %q. Call search() to list pages.", id)
}

// mcpOpen resolves a page with its params behind its gate: the first step of every tool.
func (p *Server) mcpOpen(r *web.Request, id string, params any) (*endpointCtx, error) {
	page, err := p.mcpPage(id)
	if err != nil {
		return nil, err
	}
	values, err := mcppkg.RouteParams(page.Path, bag(params))
	if err != nil {
		return nil, err
	}
	at := r.WithContext(r.Context())
	at.URL = &url.URL{Path: p.Services.PageURL(mcppkg.FillPath(page.Path, values))}
	res, err := p.resolve(at, page, values)
	if err != nil {
		return nil, err
	}

	return &endpointCtx{panel: p, r: at, res: res}, nil
}

func (p *Server) mcpSearch(r *web.Request, args map[string]any) (any, error) {
	if id, _ := args["page"].(string); id != "" {
		c, err := p.mcpOpen(r, id, args["params"])
		if err != nil {
			return nil, err
		}
		out := map[string]any{"page": c.res.page.Path, "title": c.res.page.DisplayTitle(c.res.ctx)}
		surface, err := c.describeSurface(args["values"] == true)
		if err != nil {
			return nil, err
		}
		for k, v := range surface {
			out[k] = v
		}

		return out, nil
	}
	pages := []any{}
	for _, page := range p.mcpPages() {
		if entry := p.mcpListed(r, page); entry != nil {
			pages = append(pages, entry)
		}
	}

	return map[string]any{"pages": pages}, nil
}

// mcpListed is a page in the bare listing: with params it is listed as is (its
// gate runs when opened); a failing page is listed with an error.
func (p *Server) mcpListed(r *web.Request, page *pagebuilder.Page) map[string]any {
	if params := mcppkg.PageParams(page.Path); len(params) > 0 {
		return map[string]any{"page": page.Path, "title": FallbackTo(page.Title, page.Path), "params": params}
	}
	c, err := p.mcpOpen(r, page.Path, nil)
	var httpErr *request.HTTPError
	if asHTTP(err, &httpErr) && httpErr.Status == 403 {
		return nil
	}
	if err == nil {
		var brief map[string]any
		if brief, err = c.briefSurface(); err == nil {
			out := map[string]any{"page": page.Path, "title": page.DisplayTitle(c.res.ctx)}
			for k, v := range brief {
				out[k] = v
			}

			return out
		}
	}
	mcpsurface.ReportFailure(r.Context(), err)

	return map[string]any{"page": page.Path, "error": "This page failed to build; see the application log."}
}

var queryKeys = map[string]string{
	"pageNumber": "page", "perPage": "perPage", "search": "search", "columnSearch": "colSearch",
	"filters": "filters", "tab": "tab", "sort": "sort", "dir": "dir",
}

func (p *Server) mcpQuery(r *web.Request, args map[string]any) (any, error) {
	page, _ := args["page"].(string)
	c, err := p.mcpOpen(r, page, args["params"])
	if err != nil {
		return nil, err
	}
	if options, err := c.optionsLookup(args); options != nil || err != nil {
		return options, err
	}
	name := supportformat.ToString(args["table"])
	table, ok := c.res.s.ReachableTable(c.ctx(), name)
	if !ok || table.QueryClosure() == nil {
		return nil, mcppkg.AgentErrorf("Table %q has no query on this page.", name)
	}
	checked, err := c.checkTableArgs(table, args)
	if err != nil {
		return nil, err
	}
	params := map[string]any{}
	for arg, key := range queryKeys {
		if v, ok := checked[arg]; ok && v != nil {
			params[key] = v
		}
	}
	result, err := runTable(c.step(table, params))
	if err != nil {
		return nil, err
	}

	return result.Wire(), nil
}

func (p *Server) mcpExecute(r *web.Request, args map[string]any) (any, error) {
	id := supportformat.ToString(args["id"])
	slug, name, _ := strings.Cut(id, ":")
	c, err := p.mcpOpen(r, slug, args["params"])
	if err != nil {
		return nil, err
	}
	action, form, err := c.executable(name)
	if err != nil {
		return nil, err
	}
	input := bag(args["form"])
	if form != nil {
		if err := c.assertSendable(form, input); err != nil {
			return nil, err
		}
		if err := c.fetchInto(form, input); err != nil {
			return nil, err
		}
	}
	input = p.trim(input)
	if action == nil {
		return c.mcpSubmitForm(name, input)
	}
	if err := mcppkg.ValidateNeeds(id, action.Needs(), args); err != nil {
		return nil, err
	}
	payload := map[string]any{}
	if len(input) > 0 {
		payload["form"] = input
	}
	if row := bag(args["row"]); len(row) > 0 {
		payload["row"] = row
	}
	if keys := mcppkg.SelectionKeys(args["selection"]); len(keys) > 0 {
		payload["selection"] = keys
	}
	if table := c.bulkTableOf(name); table != "" {
		payload["bulk"] = map[string]any{"table": table, "all": false}
	}
	c.input = map[string]any{"payload": payload}
	body, err := c.runActionWith(name, payload)
	if err != nil {
		return nil, err
	}
	wired, err := wire.Materialize(c.ctx(), bag(body)["effects"])
	if err != nil {
		return nil, err
	}
	effects, _ := mcppkg.JSONValue(wired).([]any)
	for i, effect := range effects {
		effects[i] = p.locateEffect(effect)
	}

	return map[string]any{"ok": true, "effects": effects}, nil
}

func (c *endpointCtx) mcpSubmitForm(name string, input map[string]any) (any, error) {
	c.input = input
	outcome, err := c.submitFormOutcome(name, input)
	if err != nil {
		return nil, err
	}
	if outcome.Errors != nil {
		return nil, request.Invalid(outcome.Errors)
	}
	if outcome.Redirect != "" {
		out := map[string]any{"ok": true, "redirect": outcome.Redirect}
		for k, v := range c.panel.locate(outcome.Redirect) {
			out[k] = v
		}

		return out, nil
	}
	wired, err := wire.Materialize(c.ctx(), outcome.Effects)
	if err != nil {
		return nil, err
	}

	return map[string]any{"ok": true, "effects": mcppkg.JSONValue(wired)}, nil
}

// locateEffect adds the page and params a redirect effect opens.
func (p *Server) locateEffect(effect any) any {
	e := bag(effect)
	href, ok := e["href"].(string)
	if e["kind"] != "redirect" || !ok {
		return effect
	}
	for k, v := range p.locate(href) {
		e[k] = v
	}

	return e
}

// locate is the page and params a panel URL opens, so an agent can search() it next.
func (p *Server) locate(href string) map[string]any {
	u, err := url.Parse(href)
	if err != nil || !strings.HasPrefix(u.Path, p.Prefix()+"/") {
		return nil
	}
	page, params := FindPage(p.mcpPages(), strings.Trim(strings.TrimPrefix(u.Path, p.Prefix()), "/"))
	if page == nil {
		return nil
	}
	if len(params) == 0 {
		return map[string]any{"page": page.Path}
	}

	return map[string]any{"page": page.Path, "params": params}
}
