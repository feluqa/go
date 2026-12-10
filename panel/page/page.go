package page

import (
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/panel/request"
	"go.feluqa.numerimondes.com/support"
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

// NavEntry is a page's sidebar entry.
type NavEntry struct {
	Label   string
	LabelFn func(ctx *request.Ctx) string
	// Group is the key of a sidebar group; declare its label and icon in Panel.NavigationGroups.
	Group string
	// Section is a section key within the group.
	Section string
	// Parent is the path of the page this one nests under.
	Parent string
	Icon   string
	Order  int
	Badge  string
	// BadgeFn resolves the badge per request (a count query); it wins over Badge.
	BadgeFn    func(ctx *request.Ctx) (string, error)
	BadgeColor support.Color
}

// Crumb is one breadcrumb; the current page has no URL.
type Crumb struct {
	Label string `json:"label"`
	URL   string `json:"url,omitempty"`
}

// NavGroup is the meta of a sidebar group that pages name in NavEntry.Group.
type NavGroup struct {
	Key         string
	Label       string
	LabelFn     func(ctx *request.Ctx) string
	Description string
	Icon        string
	Collapsible bool
	Collapsed   bool
	// Sections are the group's named sections in order: key, label pairs.
	Sections [][2]string
}

// NavLink is a sidebar or profile-menu link with no page.
type NavLink struct {
	Label   string
	LabelFn func(ctx *request.Ctx) string
	URL     string
	// Authorize hides the link when it returns false.
	Authorize func(ctx *PageCtx) bool
	Icon      string
	NewTab    bool
	Group     string
	Section   string
	Sort      int
}

// Appearance is what CSS alone can't say about the shell.
type Appearance struct {
	DisableDarkMode bool
	// DefaultThemeMode is the theme before the visitor picks one; ThemeSystem by default.
	DefaultThemeMode support.ThemeMode
	// MaxContentWidth centers the page content: SizeSm … Size7xl, SizeFull, SizeProse.
	MaxContentWidth support.Size
	Density         support.Density
	// StylePreset is the shadcn style; StyleVega by default.
	StylePreset support.StylePreset
}

// PaletteCommand is a ⌘K palette entry: a URL, or a client handler.
type PaletteCommand struct {
	Label    string
	URL      string
	Handler  string
	Icon     string
	Group    string
	NewTab   bool
	Keywords []string
}

// Palette configures the ⌘K command palette.
type Palette struct {
	Disabled    bool
	Placeholder string
	Hotkey      string
	ExcludeNav  bool
	Commands    []PaletteCommand
}

// EnvironmentBadge is the header's environment indicator.
type EnvironmentBadge struct {
	Label string        `json:"label"`
	Color support.Color `json:"color"`
}

// Chrome is the shell in the DSL; nil areas keep the stock shell.
type Chrome struct {
	Header       func(s *PageBuilder) wire.Node
	Sidebar      func(s *PageBuilder) wire.Node
	Footer       func(s *PageBuilder) wire.Node
	HeaderItems  func(s *PageBuilder, defaults []wire.Node) []wire.Node
	SidebarItems func(s *PageBuilder, defaults []wire.Node) []wire.Node
}

// ViewEdit changes a page's tree for one request; see Page.EditView.
type ViewEdit func(s *PageBuilder, ctx *PageCtx, v *View) error

// AuthPageLayout configures the visual slots around authentication pages.
type AuthPageLayout struct {
	Layout      string
	Image       string
	ImageAlt    string
	Title       string
	Description string
}
