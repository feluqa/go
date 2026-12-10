package delivery

import (
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/panel/internal/httpkit"

	pagebuilder "go.feluqa.numerimondes.com/panel/page"
	"go.feluqa.numerimondes.com/panel/request"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
	"net/http"

	"strings"
)

// breadcrumbs: the page's own, else its nav group (linked to the group's first
// page this user may open) and its title.
func (p *Server) breadcrumbs(res *resolved) []pagebuilder.Crumb {
	page, ctx := res.page, res.ctx
	if page.Breadcrumbs != nil {
		return page.Breadcrumbs(ctx)
	}
	title := pagebuilder.Crumb{Label: page.DisplayTitle(ctx)}
	if page.Nav == nil || page.Nav.Group == "" {
		return []pagebuilder.Crumb{title}
	}
	group := pagebuilder.Crumb{Label: p.groupLabel(ctx.Ctx, page.Nav.Group)}
	for _, other := range p.Services.Pages() {
		if other == page || other.Nav == nil || other.Nav.Group != page.Nav.Group || other.HasParams() {
			continue
		}
		if other.Authorize == nil || other.Authorize(&pagebuilder.PageCtx{Ctx: ctx.Ctx, Params: map[string]string{}, Request: ctx.Request}) {
			group.URL = p.Services.PageURL(other.Path)

			break
		}
	}

	return []pagebuilder.Crumb{group, title}
}

// pageProps are the feluqa/panel/Page props: the tree, every included form's record and
// the shared feluqa prop.
func (p *Server) pageProps(res *resolved) (inertia.Props, error) {
	ctx := res.ctx.Ctx
	structure, err := wire.Materialize(ctx, res.tree)
	if err != nil {
		return nil, err
	}
	data := map[string]any{}
	for _, form := range res.s.Forms() {
		if !form.Included(ctx) {
			continue
		}
		record := form.RecordData(ctx)
		data[form.Name()] = p.withUploadURLs(res, record, form.Fields())
	}
	shared, err := p.sharedProps(res.ctx.Request, ctx)
	if err != nil {
		return nil, err
	}
	props := inertia.Props{
		"slug":      res.page.Path,
		"title":     res.page.DisplayTitle(res.ctx),
		"layout":    FallbackTo(res.page.Layout, "panel"),
		"structure": structure,
		"data":      data,
		"params":    res.ctx.Params,
		"feluqa":    shared,
	}
	if subtitle := res.page.DisplaySubtitle(res.ctx); subtitle != "" {
		props["subtitle"] = subtitle
	}
	if len(res.headerActions) > 0 {
		header, err := wire.Materialize(ctx, res.headerActions)
		if err != nil {
			return nil, err
		}
		props["headerActions"] = header
	}
	if res.page.Nav != nil && res.page.Nav.Group != "" {
		props["navGroup"] = res.page.Nav.Group
	}
	if !p.Services.DisableBreadcrumbs() {
		props["breadcrumbs"] = p.breadcrumbs(res)
	}

	return props, nil
}

func FallbackTo(value, fallback string) string {
	if value == "" {
		return fallback
	}

	return value
}

// page answers a GET for one of the panel's pages.
func (p *Server) page(r *web.Request, path string) *web.Response {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return nil
	}
	page, params := FindPage(p.Services.Pages(), path)
	if page == nil {
		return nil
	}
	if denied := p.denyGuest(r, page, false); denied != nil {
		return denied
	}
	res, err := p.resolve(r, page, params)
	if err == nil {
		var props inertia.Props
		if props, err = p.pageProps(res); err == nil {
			if res.page.Layout == "center" {
				inertia.ViewData(r, "pageLayout", "simple")
				inertia.ViewData(r, "simplePage", p.Services.AuthPage())
			}
			return inertia.Render("feluqa/panel/Page", props)
		}
	}

	return p.pageError(r, err)
}

// pageError renders a 404 or 403 a page raises as a page, not raw JSON. A
// missing row from the database (model.Find, db.First, sql.ErrNoRows) is a 404
// too, as ModelNotFoundException is in Laravel.
func (p *Server) pageError(r *web.Request, err error) *web.Response {
	if r.ExpectsJSON() {
		return ErrorResponse(err)
	}
	var httpErr *request.HTTPError
	if asHTTP(err, &httpErr) && (httpErr.Status == http.StatusNotFound || httpErr.Status == http.StatusForbidden) {
		return p.errorPage(r, httpErr.Status)
	}
	if db.IsNotFound(err) {
		return p.errorPage(r, http.StatusNotFound)
	}

	return ErrorResponse(err)
}

// errorPage is feluqa/panel/ErrorPage inside the shell, or the center layout for a guest.
func (p *Server) errorPage(r *web.Request, status int) *web.Response {
	return p.RenderErrorPage(r, status, false)
}

// renderErrorPage is errorPage; refused is a user a Gate turned away, who gets
// the center layout and no nav.
func (p *Server) RenderErrorPage(r *web.Request, status int, refused bool) *web.Response {
	// An error page edits no content: a failed ContentLocalesFor must not
	// turn its 404 or 403 into a 500.
	ctx, err := p.buildCtx(r, p.staticContentLocales)
	if err != nil {
		return web.Fail(err)
	}
	keys := map[int][2]string{
		http.StatusNotFound:  {"state.pageNotFound", "state.pageNotFoundHint"},
		http.StatusForbidden: {"state.forbidden", "state.forbidden"},
	}[status]
	shared, err := p.sharedProps(r, ctx)
	if err != nil {
		return web.Fail(err)
	}
	layout := "panel"
	if ctx.User == nil || refused {
		layout = "center"
	}
	if refused {
		shared["nav"] = []any{}
		shared["userMenuItems"] = []any{}
	}

	return inertia.Render("feluqa/panel/ErrorPage", inertia.Props{
		"status":  status,
		"title":   ctx.Trans(keys[0]),
		"message": ctx.Trans(keys[1]),
		"layout":  layout,
		"feluqa":  shared,
	}).WithStatus(status)
}

// fallback: the bare prefix goes home (login for a guest), anything else is the 404 page.
func (p *Server) fallback(r *web.Request, path string) *web.Response {
	if (r.Method != http.MethodGet && r.Method != http.MethodHead) || r.ExpectsJSON() {
		return httpkit.JSONStatus(http.StatusNotFound, "Not found")
	}
	if path == "" {
		if p.LoginPath() != "" && p.User(r) == nil {
			return httpkit.RedirectVisit(p.LoginPath())
		}
		if home := strings.Trim(p.Services.Home(), "/"); home != "" {
			return httpkit.RedirectVisit(p.Prefix() + "/" + home)
		}
		ctx, err := p.requestCtx(r)
		if err != nil {
			return web.Fail(err)
		}
		nav, err := p.buildNav(r, ctx)
		if err != nil {
			return web.Fail(err)
		}
		if home := firstPageHref(nav, p.Prefix()); home != "" {
			return httpkit.RedirectVisit(home)
		}
	}

	return p.errorPage(r, http.StatusNotFound)
}
