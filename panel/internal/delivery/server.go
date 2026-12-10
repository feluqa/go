package delivery

import tableview "go.feluqa.numerimondes.com/panel/dsl/tables"
import "go.feluqa.numerimondes.com/support"
import (
	"cmp"
	"errors"
	querydata "go.feluqa.numerimondes.com/data"
	formspkg "go.feluqa.numerimondes.com/forms"
	mcppkg "go.feluqa.numerimondes.com/mcp"
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/panel/internal/authroutes"
	"go.feluqa.numerimondes.com/panel/internal/httpkit"
	"go.feluqa.numerimondes.com/panel/internal/mediaroutes"
	"go.feluqa.numerimondes.com/panel/internal/notificationroutes"
	"go.feluqa.numerimondes.com/panel/internal/sessionroutes"
	pagebuilder "go.feluqa.numerimondes.com/panel/page"
	"go.feluqa.numerimondes.com/panel/request"
	supportformat "go.feluqa.numerimondes.com/support/format"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/web"
	"net/http"
	"strings"
)

// Invalid is a handler's refusal field by field, as a failed rule: a form
// submit or an action answers 422 and the client shows each message under its
// field (keys are field names, dotted for a nested one: "rows.0.title").
//
//	return nil, request.Invalid(panel.ValidationErrors{"slug": {"This slug is taken."}})

// fieldErrors are the errors of an Invalid refusal or of the framework's
// *web.InputError (what auth.Attempt returns for wrong credentials, as PHP's
// ValidationException); false for any other error.
func fieldErrors(err error) (formspkg.ValidationErrors, bool) {
	var decoded *formspkg.InvalidError
	if errors.As(err, &decoded) {
		return decoded.Errors, len(decoded.Errors) > 0
	}
	var input *web.InputError
	if errors.As(err, &input) && len(input.Fields) > 0 {
		errs := formspkg.ValidationErrors{}
		for _, f := range input.Fields {
			errs[f.Field] = append(errs[f.Field], f.Messages...)
		}

		return errs, true
	}
	var refusal *request.HTTPError
	if !errors.As(err, &refusal) || refusal.Status != http.StatusUnprocessableEntity {
		return nil, false
	}
	errs, ok := refusal.Body["errors"].(formspkg.ValidationErrors)

	return errs, ok && len(errs) > 0
}

func (p *Server) Prefix() string { return strings.TrimRight(p.Services.Prefix(), "/") }

func (p *Server) LoginPath() string {
	if p.Services.AuthConfig() == nil {
		return ""
	}
	for _, flow := range p.Services.AuthConfig().Flows() {
		if flow.ID() == "login" {
			return p.Services.PageURL(flow.Path())
		}
	}
	return ""
}

func (p *Server) Id() string {
	if p.Services.ID() == "" {
		return "panel"
	}

	return p.Services.ID()
}

func (p *Server) driver(table *tableview.TableBuilder) querydata.QueryDriver {
	if table != nil {
		if d, ok := table.DriverOverride().(querydata.QueryDriver); ok && d != nil {
			return d
		}
	}
	if p.Services.Driver() != nil {
		return p.Services.Driver()
	}

	return querydata.DefaultDriver
}

// dispatch answers one request under the panel prefix, inside the middleware
// of the page that owns the path.
func (p *Server) Dispatch(r *web.Request) *web.Response {
	path, ok := stripPrefix(r.URL.Path, p.Prefix())
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	serve := func(r *web.Request) *web.Response { return p.serve(r, path) }
	if owner := p.owner(r, path); owner != nil && len(owner.Middleware) > 0 {
		return web.Handler(serve).Through(owner.Middleware...)(r)
	}

	return serve(r)
}

// owner is the page whose cluster the path belongs to: the page itself, or the
// page an endpoint hangs under.
func (p *Server) owner(r *web.Request, path string) *pagebuilder.Page {
	if match := httpkit.MatchEndpoint(r.Method, p.routeEndpoints(path)); match != nil {
		return match.Page
	}
	page, _ := FindPage(p.Services.Pages(), path)

	return page
}

func (p *Server) serve(r *web.Request, path string) *web.Response {
	if res := p.Services.Gate(r, path); res != nil {
		return res
	}
	if p.Services.AuthConfig() != nil {
		routes := authroutes.Handler{
			Config: p.Services.AuthConfig(), Prefix: p.Prefix(), PanelID: p.Id(), PageURL: p.Services.PageURL,
			ReadInput: p.readInput,
			Locale:    func(r *web.Request) string { return p.CurrentLocale(r, p.User(r)) },
			SignedIn:  func(r *web.Request) bool { return p.User(r) != nil },
		}
		if res := routes.Serve(r, path); res != nil {
			return res
		}
	}
	session := sessionroutes.Handler{
		Logout: p.Services.Logout(), AuthEnabled: p.Services.AuthConfig() != nil,
		LogoutURL: func() string { return FallbackTo(p.LoginPath(), p.Prefix()+"/") },
		ReadInput: p.readInput, Locales: p.uiLocales, User: p.User, OnLocaleChange: p.Services.OnLocaleChange(),
	}
	if res := session.Serve(r, path); res != nil {
		return res
	}
	if res := notificationroutes.Serve(r, path, p.Services.Notifications(), p.User, p.LoginPath() != "" || !p.Services.AllowGuests()); res != nil {
		return res
	}
	media := mediaroutes.Handler{
		Ingestor: p.Services.MediaIngestor(), Authorize: p.authorizeMedia, ReadInput: p.readInput,
		Disk: disk, Invalid: request.Invalid, ErrorResponse: ErrorResponse,
	}
	if res := media.Serve(r, path); res != nil {
		return res
	}
	if res := p.endpoint(r, path); res != nil {
		return res
	}
	if res := p.page(r, path); res != nil {
		return res
	}

	return p.fallback(r, path)
}

func stripPrefix(pathname, prefix string) (string, bool) {
	if pathname != prefix && !strings.HasPrefix(pathname, prefix+"/") {
		return "", false
	}

	return strings.Trim(pathname[len(prefix):], "/"), true
}

// user is the signed-in user, nil for a guest (a typed nil counts as a guest).
// An MCP call acts as the user its Authenticate returned.
func (p *Server) User(r *web.Request) any {
	if agentUser := mcppkg.User(r.Context()); !support.IsNil(agentUser) {
		return agentUser
	}
	if p.Services.User() == nil {
		return nil
	}
	if u := p.Services.User()(r); !support.IsNil(u) {
		return u
	}

	return nil
}

// denyGuest is the auth middleware: a guest on a non-public page goes to the login
// page; the JSON endpoints answer 401.
func (p *Server) denyGuest(r *web.Request, page *pagebuilder.Page, jsonOnly bool) *web.Response {
	if page.Public || p.User(r) != nil {
		return nil
	}
	if p.LoginPath() == "" {
		if p.Services.AllowGuests() {
			return nil
		}

		return httpkit.JSONStatus(http.StatusUnauthorized, "Unauthenticated.")
	}
	if jsonOnly && r.Header.Get("X-Inertia") == "" {
		return httpkit.JSONStatus(http.StatusUnauthorized, "Unauthenticated.")
	}
	rememberIntended(r, jsonOnly)

	return httpkit.RedirectVisit(p.LoginPath())
}

// intendedKey is where Laravel (and laravel-go's auth) keep the URL a guest
// was sent away from; auth.RedirectIntended after sign-in returns there.
const intendedKey = "url.intended"

// rememberIntended saves a page visit a guest was turned away from, so the
// host's sign-in sends them back to it rather than to the panel's home.
func rememberIntended(r *web.Request, endpoint bool) {
	if endpoint || r.Method != http.MethodGet || !r.HasSession() {
		return
	}
	r.Session().Put(intendedKey, r.FullURL())
}

// errorResponse answers an request.HTTPError with its JSON body, an auth denial with its
// status (403 by default), a missing record with 404; anything else fails the request.
func ErrorResponse(err error) *web.Response {
	var formError *formspkg.InvalidError
	if errors.As(err, &formError) {
		err = request.Invalid(formError.Errors)
	}
	if errs, ok := fieldErrors(err); ok {
		err = request.Invalid(errs)
	}
	var httpErr *request.HTTPError
	if errors.As(err, &httpErr) {
		body := map[string]any{"message": httpErr.Message}
		for k, v := range httpErr.Body {
			body[k] = v
		}

		return web.JSON(body).WithStatus(httpErr.Status)
	}
	var denial *auth.Denial
	if errors.As(err, &denial) {
		return web.JSON(map[string]any{"message": denial.Error()}).WithStatus(cmp.Or(denial.Status, http.StatusForbidden))
	}
	if db.IsNotFound(err) {
		return web.JSON(map[string]any{"message": "Record not found."}).WithStatus(http.StatusNotFound)
	}

	return web.Fail(err)
}

// resolved is one page rebuilt for one request: handlers are found by name in s.
type resolved struct {
	page          *pagebuilder.Page
	ctx           *pagebuilder.PageCtx
	s             *pagebuilder.PageBuilder
	tree          any
	headerActions []any
}

func (p *Server) resolve(r *web.Request, page *pagebuilder.Page, params map[string]string) (*resolved, error) {
	base, err := p.requestCtx(r)
	if err != nil {
		return nil, err
	}
	ctx := &pagebuilder.PageCtx{Ctx: base, Params: params, Request: r}
	if page.Authorize != nil && !page.Authorize(ctx) {
		return nil, &request.HTTPError{Status: http.StatusForbidden, Message: "This action is unauthorized."}
	}
	s := pagebuilder.NewPageBuilder(ctx.Ctx)
	var tree any
	if page.View != nil {
		var err error
		if tree, err = page.View(s, ctx); err != nil {
			return nil, err
		}
	}
	var header []any
	if page.HeaderActions != nil {
		header = wire.ToAnyList(page.HeaderActions(s, ctx))
	}
	if len(page.Edits) > 0 {
		if tree, header, err = page.ApplyEdits(s, ctx, tree, header); err != nil {
			return nil, err
		}
	}
	s.CheckNames(ctx.Ctx)

	return &resolved{page: page, ctx: ctx, s: s, tree: tree, headerActions: header}, nil
}

func (p *Server) readInput(r *web.Request) map[string]any {
	return p.trim(httpkit.ReadInput(r))
}

func (p *Server) trim(body map[string]any) map[string]any {
	if p.Services.DisableTrim() {
		return body
	}
	trimmed, _ := formspkg.TrimStrings(body, p.Services.TrimExcept()).(map[string]any)

	return trimmed
}

func bag(value any) map[string]any {
	if m, ok := value.(map[string]any); ok {
		return m
	}

	return map[string]any{}
}

func scalarString(value any) (string, bool) {
	return supportformat.ScalarString(value)
}

func (p *Server) authorizeMedia(r *web.Request) (mediaroutes.Context, *web.Response) {
	if p.User(r) == nil && (p.LoginPath() != "" || !p.Services.AllowGuests()) {
		return nil, httpkit.JSONStatus(http.StatusUnauthorized, "Unauthenticated.")
	}
	ctx, err := p.requestCtx(r)
	if err != nil {
		return nil, web.Fail(err)
	}
	if gate := p.Services.Media().Gate; gate != "" && !ctx.Allows(gate, nil) {
		return nil, httpkit.JSONStatus(http.StatusForbidden, "This action is unauthorized.")
	}
	return ctx, nil
}
