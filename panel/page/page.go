package page

import (
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/panel/request"

	"go.laravel.com/web"
)

// Page is one panel page. View runs on every request with a fresh PageBuilder: closures are
// found again by name, never serialized.
type Page struct {
	// Path is relative to the panel prefix, with {name} params: "posts/{post}/edit".
	Path string
	// Name is the page's route name within the panel, "{panel}.{name}"; by default
	// the path's literal segments joined by dots ("posts.edit"), ".show" after a
	// trailing {param} ("posts.show") and "home" for the root page.
	Name string
	// RouteName overrides the fully qualified route name. Most panel pages use
	// "{panel}.{page}"; integrations can request a conventional global name.
	RouteName string
	// Middleware runs inside Panel.Middleware for the page and every endpoint of
	// its cluster (forms, tables, actions, uploads…).
	Middleware []web.Middleware
	Title      string
	TitleFn    func(ctx *PageCtx) string
	Subtitle   string
	SubtitleFn func(ctx *PageCtx) string
	// Layout is "panel" (default) or "center". Centered auth pages use the
	// Feluqa simple-page composition in the panel's Go HTML root layout.
	Layout string
	Nav    *NavEntry
	// Authorize returning false answers 403.
	Authorize func(ctx *PageCtx) bool
	// Breadcrumbs overrides the crumbs built from Nav (group, then the page title).
	Breadcrumbs func(ctx *PageCtx) []Crumb
	// Public pages are reachable without a user when authentication is configured.
	Public bool
	// HideFromMCP keeps the page off the panel's MCP server; public pages always are.
	HideFromMCP   bool
	View          func(s *PageBuilder, ctx *PageCtx) (wire.Node, error)
	HeaderActions func(s *PageBuilder, ctx *PageCtx) []wire.Node

	// edits run after View on every request, in the order EditView added them.
	Edits []ViewEdit
}

// PageCtx is what a page's closures read: the request context, the route params
// and the HTTP request.
type PageCtx struct {
	*request.Ctx
	Params  map[string]string
	Request *web.Request
}
