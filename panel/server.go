package panel

import (
	"cmp"
	"errors"
	querydata "go.feluqa.numerimondes.com/data"
	formspkg "go.feluqa.numerimondes.com/forms"
	"go.feluqa.numerimondes.com/panel/internal/authroutes"
	"go.feluqa.numerimondes.com/panel/internal/httpkit"
	"go.feluqa.numerimondes.com/panel/internal/mediaroutes"
	"go.feluqa.numerimondes.com/panel/internal/notificationroutes"
	"go.feluqa.numerimondes.com/panel/internal/sessionroutes"
	"net/http"
	"reflect"
	"strings"

	mcppkg "go.feluqa.numerimondes.com/mcp"
	supportformat "go.feluqa.numerimondes.com/support/format"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/web"
)

// HTTPError is an error the endpoint layer answers with its status (abort() in Laravel).
type HTTPError struct {
	Status  int            // Status is the HTTP response status.
	Message string         // Message is the human-readable error.
	Body    map[string]any // Body contains additional serialized error details.
}

// Error returns the message the response carries.
func (e *HTTPError) Error() string { return e.Message }

// MCPStatus returns the HTTP status exposed through the MCP error adapter.
func (e *HTTPError) MCPStatus() int { return e.Status }

// MCPMessage returns the message exposed through the MCP error adapter.
func (e *HTTPError) MCPMessage() string { return e.Message }

// MCPBody returns structured error details exposed through the MCP adapter.
func (e *HTTPError) MCPBody() map[string]any { return e.Body }

func notFound(message string) error { return &HTTPError{Status: http.StatusNotFound, Message: message} }

func unprocessable(message string) error {
	return &HTTPError{Status: http.StatusUnprocessableEntity, Message: message}
}

// Invalid is a handler's refusal field by field, as a failed rule: a form
// submit or an action answers 422 and the client shows each message under its
// field (keys are field names, dotted for a nested one: "rows.0.title").
//
//	return nil, panel.Invalid(panel.ValidationErrors{"slug": {"This slug is taken."}})
func Invalid(errs formspkg.ValidationErrors) error { return invalid(errs) }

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
	var refusal *HTTPError
	if !errors.As(err, &refusal) || refusal.Status != http.StatusUnprocessableEntity {
		return nil, false
	}
	errs, ok := refusal.Body["errors"].(formspkg.ValidationErrors)

	return errs, ok && len(errs) > 0
}

func invalid(errs formspkg.ValidationErrors) error {
	return &HTTPError{Status: http.StatusUnprocessableEntity, Message: "The given data was invalid.", Body: map[string]any{"errors": errs}}
}

func (p *Panel) prefix() string { return strings.TrimRight(p.Prefix, "/") }

func (p *Panel) loginPath() string {
	if p.authConfig == nil {
		return ""
	}
	for _, flow := range p.authConfig.Flows() {
		if flow.ID() == "login" {
			return p.pageURL(flow.Path())
		}
	}
	return ""
}

func (p *Panel) id() string {
	if p.ID == "" {
		return "panel"
	}

	return p.ID
}

func (p *Panel) driver(table *TableBuilder) querydata.QueryDriver {
	if table != nil {
		if d, ok := table.DriverOverride().(querydata.QueryDriver); ok && d != nil {
			return d
		}
	}
	if p.Driver != nil {
		return p.Driver
	}

	return querydata.DefaultDriver
}

// dispatch answers one request under the panel prefix, inside the middleware
// of the page that owns the path.
func (p *Panel) dispatch(r *web.Request) *web.Response {
	path, ok := stripPrefix(r.URL.Path, p.prefix())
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
func (p *Panel) owner(r *web.Request, path string) *Page {
	if match := httpkit.MatchEndpoint(r.Method, p.routeEndpoints(path)); match != nil {
		return match.Page
	}
	page, _ := findPage(p.Pages, path)

	return page
}

func (p *Panel) serve(r *web.Request, path string) *web.Response {
	if res := p.gate(r, path); res != nil {
		return res
	}
	if p.authConfig != nil {
		routes := authroutes.Handler{
			Config: p.authConfig, Prefix: p.prefix(), PanelID: p.id(), PageURL: p.pageURL,
			ReadInput: p.readInput,
			Locale:    func(r *web.Request) string { return p.currentLocale(r, p.user(r)) },
			SignedIn:  func(r *web.Request) bool { return p.user(r) != nil },
		}
		if res := routes.Serve(r, path); res != nil {
			return res
		}
	}
	session := sessionroutes.Handler{
		Logout: p.Logout, AuthEnabled: p.authConfig != nil,
		LogoutURL: func() string { return fallbackTo(p.loginPath(), p.prefix()+"/") },
		ReadInput: p.readInput, Locales: p.uiLocales, User: p.user, OnLocaleChange: p.OnLocaleChange,
	}
	if res := session.Serve(r, path); res != nil {
		return res
	}
	if res := notificationroutes.Serve(r, path, p.Notifications, p.user, p.loginPath() != "" || !p.AllowGuests); res != nil {
		return res
	}
	media := mediaroutes.Handler{
		Ingestor: p.mediaIngestor(), Authorize: p.authorizeMedia, ReadInput: p.readInput,
		Disk: disk, Invalid: invalid, ErrorResponse: errorResponse,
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
func (p *Panel) user(r *web.Request) any {
	if agentUser := mcppkg.User(r.Context()); !isNil(agentUser) {
		return agentUser
	}
	if p.User == nil {
		return nil
	}
	if u := p.User(r); !isNil(u) {
		return u
	}

	return nil
}

func isNil(u any) bool {
	if u == nil {
		return true
	}
	v := reflect.ValueOf(u)

	return (v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface || v.Kind() == reflect.Map) && v.IsNil()
}

// denyGuest is the auth middleware: a guest on a non-public page goes to the login
// page; the JSON endpoints answer 401.
func (p *Panel) denyGuest(r *web.Request, page *Page, jsonOnly bool) *web.Response {
	if page.Public || p.user(r) != nil {
		return nil
	}
	if p.loginPath() == "" {
		if p.AllowGuests {
			return nil
		}

		return httpkit.JSONStatus(http.StatusUnauthorized, "Unauthenticated.")
	}
	if jsonOnly && r.Header.Get("X-Inertia") == "" {
		return httpkit.JSONStatus(http.StatusUnauthorized, "Unauthenticated.")
	}
	rememberIntended(r, jsonOnly)

	return httpkit.RedirectVisit(p.loginPath())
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

// errorResponse answers an HTTPError with its JSON body, an auth denial with its
// status (403 by default), a missing record with 404; anything else fails the request.
func errorResponse(err error) *web.Response {
	var formError *formspkg.InvalidError
	if errors.As(err, &formError) {
		err = invalid(formError.Errors)
	}
	if errs, ok := fieldErrors(err); ok {
		err = invalid(errs)
	}
	var httpErr *HTTPError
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
	page          *Page
	ctx           *PageCtx
	s             *PageBuilder
	tree          any
	headerActions []any
}

func (p *Panel) resolve(r *web.Request, page *Page, params map[string]string) (*resolved, error) {
	base, err := p.requestCtx(r)
	if err != nil {
		return nil, err
	}
	ctx := &PageCtx{Ctx: base, Params: params, Request: r}
	if page.Authorize != nil && !page.Authorize(ctx) {
		return nil, &HTTPError{Status: http.StatusForbidden, Message: "This action is unauthorized."}
	}
	s := NewPageBuilder(ctx.Ctx)
	var tree any
	if page.View != nil {
		var err error
		if tree, err = page.View(s, ctx); err != nil {
			return nil, err
		}
	}
	var header []any
	if page.HeaderActions != nil {
		header = toAnyList(page.HeaderActions(s, ctx))
	}
	if len(page.edits) > 0 {
		if tree, header, err = page.applyEdits(s, ctx, tree, header); err != nil {
			return nil, err
		}
	}
	s.checkNames(ctx.Ctx)

	return &resolved{page: page, ctx: ctx, s: s, tree: tree, headerActions: header}, nil
}

func (p *Panel) readInput(r *web.Request) map[string]any {
	return p.trim(httpkit.ReadInput(r))
}

func (p *Panel) trim(body map[string]any) map[string]any {
	if p.DisableTrim {
		return body
	}
	trimmed, _ := formspkg.TrimStrings(body, p.TrimExcept).(map[string]any)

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

func (p *Panel) authorizeMedia(r *web.Request) (mediaroutes.Context, *web.Response) {
	if p.user(r) == nil && (p.loginPath() != "" || !p.AllowGuests) {
		return nil, httpkit.JSONStatus(http.StatusUnauthorized, "Unauthenticated.")
	}
	ctx, err := p.requestCtx(r)
	if err != nil {
		return nil, web.Fail(err)
	}
	if gate := p.Media.Gate; gate != "" && !ctx.can(gate, nil) {
		return nil, httpkit.JSONStatus(http.StatusForbidden, "This action is unauthorized.")
	}
	return ctx, nil
}
