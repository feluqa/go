package panel

import (
	"errors"
	actionspkg "go.feluqa.numerimondes.com/actions"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"go.laravel.com/web"
)

type mcpTool func(r *web.Request, args map[string]any) (any, error)

func (p *Panel) mcpTools() map[string]mcpTool {
	return map[string]mcpTool{"search": p.mcpSearch, "query": p.mcpQuery, "execute": p.mcpExecute}
}

func asAgent(err error, target **agentError) bool { return errors.As(err, target) }

// mcpPages are the pages an agent may see: never public ones (login, reset).
func (p *Panel) mcpPages() []*Page {
	out := []*Page{}
	for _, page := range p.Pages {
		if !page.Public && !page.HideFromMCP {
			out = append(out, page)
		}
	}

	return out
}

func (p *Panel) mcpPage(id string) (*Page, error) {
	for _, page := range p.mcpPages() {
		if page.Path == id {
			return page, nil
		}
	}

	return nil, agentErr("Unknown page %q. Call search() to list pages.", id)
}

var mcpPathParam = regexp.MustCompile(`\{([^}/]+)\}`)

func pageParams(page *Page) []string {
	out := []string{}
	for _, m := range mcpPathParam.FindAllStringSubmatch(page.Path, -1) {
		out = append(out, m[1])
	}

	return out
}

// routeParams are the page's own params out of args; a missing one is an agent error.
func routeParams(page *Page, args map[string]any) (map[string]string, error) {
	names := pageParams(page)
	out := map[string]string{}
	for _, name := range names {
		value, ok := scalarString(args[name])
		if _, isBool := args[name].(bool); !ok || isBool || value == "" {
			return nil, agentErr("Page %q needs params: %s.", page.Path, strings.Join(names, ", "))
		}
		out[name] = value
	}

	return out, nil
}

// mcpOpen resolves a page with its params behind its gate: the first step of every tool.
func (p *Panel) mcpOpen(r *web.Request, id string, params any) (*endpointCtx, error) {
	page, err := p.mcpPage(id)
	if err != nil {
		return nil, err
	}
	values, err := routeParams(page, bag(params))
	if err != nil {
		return nil, err
	}
	at := r.WithContext(r.Context())
	at.URL = &url.URL{Path: p.pageURL(fillPath(page.Path, values))}
	res, err := p.resolve(at, page, values)
	if err != nil {
		return nil, err
	}

	return &endpointCtx{panel: p, r: at, res: res}, nil
}

func fillPath(path string, params map[string]string) string {
	return mcpPathParam.ReplaceAllStringFunc(path, func(m string) string {
		return url.PathEscape(params[strings.Trim(m, "{}")])
	})
}

func (p *Panel) mcpSearch(r *web.Request, args map[string]any) (any, error) {
	if id, _ := args["page"].(string); id != "" {
		c, err := p.mcpOpen(r, id, args["params"])
		if err != nil {
			return nil, err
		}
		out := map[string]any{"page": c.res.page.Path, "title": c.res.page.title(c.res.ctx)}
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
func (p *Panel) mcpListed(r *web.Request, page *Page) map[string]any {
	if params := pageParams(page); len(params) > 0 {
		return map[string]any{"page": page.Path, "title": fallbackTo(page.Title, page.Path), "params": params}
	}
	c, err := p.mcpOpen(r, page.Path, nil)
	var httpErr *HTTPError
	if asHTTP(err, &httpErr) && httpErr.Status == 403 {
		return nil
	}
	if err == nil {
		var brief map[string]any
		if brief, err = c.briefSurface(); err == nil {
			out := map[string]any{"page": page.Path, "title": page.title(c.res.ctx)}
			for k, v := range brief {
				out[k] = v
			}

			return out
		}
	}
	reportAgentFailure(r.Context(), err)

	return map[string]any{"page": page.Path, "error": "This page failed to build; see the application log."}
}

var queryKeys = map[string]string{
	"pageNumber": "page", "perPage": "perPage", "search": "search", "columnSearch": "colSearch",
	"filters": "filters", "tab": "tab", "sort": "sort", "dir": "dir",
}

func (p *Panel) mcpQuery(r *web.Request, args map[string]any) (any, error) {
	page, _ := args["page"].(string)
	c, err := p.mcpOpen(r, page, args["params"])
	if err != nil {
		return nil, err
	}
	if options, err := c.optionsLookup(args); options != nil || err != nil {
		return options, err
	}
	name := phpString(args["table"])
	table, ok := c.res.s.ReachableTable(c.ctx(), name)
	if !ok || table.QueryClosure() == nil {
		return nil, agentErr("Table %q has no query on this page.", name)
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

func (p *Panel) mcpExecute(r *web.Request, args map[string]any) (any, error) {
	id := phpString(args["id"])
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
	if err := assertNeedsSent(id, action.Needs(), args); err != nil {
		return nil, err
	}
	payload := map[string]any{}
	if len(input) > 0 {
		payload["form"] = input
	}
	if row := bag(args["row"]); len(row) > 0 {
		payload["row"] = row
	}
	if keys := selectionKeys(args["selection"]); len(keys) > 0 {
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
	wired, err := Materialize(c.ctx(), bag(body)["effects"])
	if err != nil {
		return nil, err
	}
	effects, _ := jsonValue(wired).([]any)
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
		return nil, invalid(outcome.Errors)
	}
	if outcome.Redirect != "" {
		out := map[string]any{"ok": true, "redirect": outcome.Redirect}
		for k, v := range c.panel.locate(outcome.Redirect) {
			out[k] = v
		}

		return out, nil
	}
	wired, err := Materialize(c.ctx(), outcome.Effects)
	if err != nil {
		return nil, err
	}

	return map[string]any{"ok": true, "effects": jsonValue(wired)}, nil
}

// locateEffect adds the page and params a redirect effect opens.
func (p *Panel) locateEffect(effect any) any {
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
func (p *Panel) locate(href string) map[string]any {
	u, err := url.Parse(href)
	if err != nil || !strings.HasPrefix(u.Path, p.prefix()+"/") {
		return nil
	}
	page, params := findPage(p.mcpPages(), strings.Trim(strings.TrimPrefix(u.Path, p.prefix()), "/"))
	if page == nil {
		return nil
	}
	if len(params) == 0 {
		return map[string]any{"page": page.Path}
	}

	return map[string]any{"page": page.Path, "params": params}
}

var hints = map[string]string{
	"form": "Pass form with the fields search() lists.", "row": "Pass a row from query().",
	"selection": "Pass the `_key` of rows from query() as selection.",
}

// assertNeedsSent refuses a call that omits what the handler reads, so it never
// runs on a missing row or selection and reports a false success.
func assertNeedsSent(id string, needs []actionspkg.Need, args map[string]any) error {
	_, hasForm := args["form"].(map[string]any)
	row, hasRow := args["row"].(map[string]any)
	list, _ := args["selection"].([]any)
	hasSelection := len(list) > 0
	for _, k := range list {
		hasSelection = hasSelection && isRowKey(k)
	}
	given := map[string]bool{"form": hasForm, "row": hasRow, "selection": hasSelection}
	missing, tips := []string{}, []string{}
	for _, need := range needs {
		if ok, known := given[string(need)]; known && !ok {
			missing = append(missing, string(need))
			tips = append(tips, hints[string(need)])
		}
	}
	if len(missing) > 0 {
		return agentErr("%q needs %s. %s", id, strings.Join(missing, ", "), strings.Join(tips, " "))
	}
	for _, need := range needs {
		if need == actionspkg.NeedRow {
			key := row["_key"]
			if key == nil {
				key = row["id"]
			}
			if !isRowKey(key) {
				return agentErr(`%q needs a row with its key "_key". Pass a row from query() unchanged.`, id)
			}
		}
	}

	return nil
}

func isRowKey(k any) bool {
	switch v := k.(type) {
	case float64:
		return v == float64(int64(v))
	case string:
		return v != ""
	}

	return false
}

var canonicalInt = regexp.MustCompile(`^(0|-?[1-9]\d*)$`)

// selectionKeys are row keys as the browser sends them: an integer string goes back to a number.
func selectionKeys(value any) []any {
	list, _ := value.([]any)
	out := make([]any, len(list))
	for i, k := range list {
		out[i] = k
		if s, ok := k.(string); ok && canonicalInt.MatchString(s) {
			if n, err := strconv.ParseInt(s, 10, 64); err == nil {
				out[i] = float64(n)
			}
		}
	}

	return out
}

// jsonValue is a wired value as decoded JSON (maps of any, float64 numbers).
func jsonValue(v any) any {
	var out any
	_ = jsonRoundTrip(v, &out)

	return out
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)

	return out
}
