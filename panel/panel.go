package panel

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"go.laravel.com/web"
)

// Page is one panel page. View runs on every request with a fresh S: closures are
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
	// Public pages are reachable without a user when the panel has a LoginPath.
	Public bool
	// HideFromMCP keeps the page off the panel's MCP server; public pages always are.
	HideFromMCP   bool
	View          func(s *S, ctx *PageCtx) (Node, error)
	HeaderActions func(s *S, ctx *PageCtx) []Node

	// edits run after View on every request, in the order EditView added them.
	edits []ViewEdit
}

// PageCtx is what a page's closures read: the request context, the route params
// and the HTTP request.
type PageCtx struct {
	*Ctx
	Params  map[string]string
	Request *web.Request
}

// NavEntry is a page's sidebar entry.
type NavEntry struct {
	Label   string
	LabelFn func(ctx *Ctx) string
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
	BadgeFn    func(ctx *Ctx) (string, error)
	BadgeColor Color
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
	LabelFn     func(ctx *Ctx) string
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
	LabelFn func(ctx *Ctx) string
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
	DefaultThemeMode ThemeMode
	// MaxContentWidth centers the page content: SizeSm … Size7xl, SizeFull, SizeProse.
	MaxContentWidth Size
	Density         Density
	// StylePreset is the shadcn style; StyleVega by default.
	StylePreset StylePreset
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
	Label string `json:"label"`
	Color Color  `json:"color"`
}

// Chrome is the shell in the DSL; nil areas keep the stock shell.
type Chrome struct {
	Header       func(s *S) Node
	Sidebar      func(s *S) Node
	Footer       func(s *S) Node
	HeaderItems  func(s *S, defaults []Node) []Node
	SidebarItems func(s *S, defaults []Node) []Node
}

// Abilities are named authorize() checks: the user (nil for a guest) and the
// builder's arguments.
type Abilities map[string]func(user any, args ...any) bool

// Panel is one panel panel: its prefix, pages, auth, locales and shell.
type Panel struct {
	// ID is unique among the host's panels and starts its route names; default "panel".
	ID string
	// Prefix is the URL path every page sits under, such as "/panel".
	Prefix string
	// Middleware runs for every route of the panel: pages, endpoints, logout and
	// the locale switch. The web group's middleware (session, CSRF, the host's
	// auth.Session and inertia.Middleware) runs before it.
	Middleware []web.Middleware
	// Brand is the panel's name in the header and the browser title.
	Brand string
	// Pages are the host's pages; Packages add theirs when panel.New installs the panel.
	Pages []*Page
	// Dashboard builds the panel's dashboard page. Its node tree uses the same
	// shadcn-style cards, stats, charts and layout builders as other pages.
	// When set, the package registers /dashboard and uses it as Home by default.
	Dashboard func(s *S, ctx *PageCtx) (Node, error)
	// Client is the browser client the panel's pages load: nil is the one a
	// Package set, else DefaultClient, the panel's prebuilt bundle, so the host
	// needs no client build. HostClient() keeps the host's own Vite build and
	// root view. A Package sets it in ExtendPanel only while it is nil.
	Client *Client
	// ClientPlugins load on top of the client: the field clients and blocks of
	// a package or the host, each a small build that imports the client's
	// shared modules (see Client). A Package appends its own in ExtendPanel.
	ClientPlugins []*Client
	// User reads the signed-in user; nil (or a nil result) is a guest.
	User func(r *web.Request) any
	// LoginPath is where guests visiting a non-public page go.
	LoginPath string
	// Registration installs the built-in registration page at {prefix}/register.
	// The callback creates the application user; the panel then signs them in
	// with Laravel's configured auth provider. Nil disables public registration.
	Registration RegistrationHandler
	// AuthPage customizes the shared simple-page layout for login, registration
	// and password recovery. Set Layout to "center" or "split"; Image is optional.
	AuthPage *AuthPageLayout
	// PasswordReset enables the built-in forgot/reset password pages.
	PasswordReset *PasswordReset
	// Home is the page path the bare prefix opens ("dashboard" → /panel/dashboard)
	// when no page sits at the root; empty opens the first sidebar link.
	Home string
	// AllowGuests opens the panel to guests when there is no LoginPath.
	AllowGuests bool
	// Logout runs on POST {prefix}/logout before the redirect to LoginPath.
	Logout func(r *web.Request) error
	// Driver runs table, relation and reorder queries; DefaultDriver when nil.
	Driver QueryDriver
	// Notifications turns on the header bell and its API under {prefix}/api/notifications.
	Notifications *Notifications
	// HostRules are rules only the host can check (unique, exists).
	HostRules map[string]HostRule
	// TrimExcept names more keys TrimStrings leaves alone; DisableTrim turns trimming off.
	TrimExcept  []string
	DisableTrim bool

	// Locales are the UI locales a user can switch between; ["en"] when empty.
	Locales []string
	// Locale is the default UI locale: the one used when neither the user
	// (UserLocale) nor the session picked one; the first of Locales when empty.
	Locale string
	// Messages override the bundled UI strings by locale and key, and are sent
	// to the client: Messages["uk"]["actions.save"] = "Зберегти".
	Messages map[string]map[string]string
	// ValidationMessages override validation messages by locale and rule
	// ("required", "max.string").
	ValidationMessages map[string]map[string]string
	// Strings are the host's own texts by UI locale: a label, helper text,
	// placeholder, title or static option label that equals a key here is
	// shown translated (Strings["uk"]["blocks.hero"] = "Банер"); any other
	// text is shown as written. The request's locale is used, else Locale's
	// dictionary. Unlike Messages they never override package strings and
	// are not sent to the client.
	Strings map[string]map[string]string
	// ContentLocales are the locales translatable fields hold, the first (or
	// DefaultContentLocale) the default.
	ContentLocales       []string
	DefaultContentLocale string
	// ContentLocalesFor reads them per request instead (a CMS's languages
	// table): the locales, the default (the first when it is not one of
	// them) and an error, which fails the request rather than falling back,
	// so the form and its save rules never differ. An empty list keeps
	// ContentLocales.
	ContentLocalesFor func(r *web.Request) (locales []string, defaultLocale string, err error)
	// UserLocale reads the UI locale a user saved; it wins over the session.
	UserLocale func(user any) string
	// OnLocaleChange runs when a user switches the UI locale, to save it on the user.
	OnLocaleChange func(r *web.Request, user any, locale string) error
	// Abilities answer the authorize() checks of builders by name, like Laravel's
	// Gate::define: Abilities{"edit-post": func(user any, args ...any) bool {…}}.
	// An ability the map lacks is denied.
	Abilities Abilities
	// Can answers every authorize() check instead of Abilities, for a host with
	// its own gate.
	Can func(user any, ability string, args ...any) bool
	// Fields are custom field kinds by name, for s.Field("rating", "score"); the
	// client half is defineFieldClient. A Go page may call the constructor
	// directly instead: Fields only serves pages that name kinds as strings.
	Fields map[string]func(name string) Field
	// DisableUnsavedGuard turns off the "leave with unsaved changes?" prompt of forms.
	DisableUnsavedGuard bool

	// Navigation is the shell layout; NavSidebar by default.
	Navigation Navigation
	// NavigationGroups order and label the sidebar groups pages name in NavEntry.Group.
	NavigationGroups []NavGroup
	// NavigationItems are extra sidebar links that are not pages (docs, the site).
	NavigationItems []NavLink
	// UserMenuItems are extra links in the user menu.
	UserMenuItems []NavLink
	Chrome        *Chrome
	Appearance    Appearance
	// CommandPalette configures the ⌘K palette.
	CommandPalette     Palette
	DisableBreadcrumbs bool
	// Environment names the app environment; EnvironmentIndicator decides the badge.
	Environment          string
	EnvironmentIndicator func(r *web.Request, environment string) *EnvironmentBadge
	// BrandLogo and DarkModeBrandLogo are image URLs shown instead of Brand.
	BrandLogo         string
	DarkModeBrandLogo string
	// BrandLogoHeight is a CSS length in px, rem or em ("2rem").
	BrandLogoHeight string
	Favicon         string

	// Uploads limits the file and image fields' uploads.
	Uploads Uploads
	// Media turns on the media library API under {prefix}/api/media (MediaLibraryPage,
	// the media picker field).
	Media *Media

	// Packages extend the panel when panel.New installs it, in order: each adds
	// its pages, field kinds, rules, nav groups and Gates to the panel the host
	// built (Packages: []panel.Package{site} for the cms).
	Packages []Package
	// Gates decide whether a signed-in user may use the panel at all, like a
	// panel gate in PHP; every gate must pass. See PanelGate.
	Gates []PanelGate

	extended  bool
	extending bool
	extendErr error
	mods      []pageMod
}

// RegistrationInput is the validated data submitted to Panel.Registration.
// The application owns persistence and password hashing for its user model.
type RegistrationInput struct {
	Name     string
	Email    string
	Password string
}

// RegistrationHandler creates a user through the application's own model and
// password hasher. The panel validates the input before calling it.
type RegistrationHandler func(r *web.Request, input RegistrationInput) error

// AuthPageLayout configures the visual slots around built-in authentication
// pages. Application styles may further customize the app-simple-page classes.
type AuthPageLayout struct {
	Layout      string
	Image       string
	ImageAlt    string
	Title       string
	Description string
}

// PasswordReset connects the built-in forgot/reset password pages to the
// application's user model and mail delivery.
type PasswordReset struct {
	Send  func(r *web.Request, email string) error
	Reset func(r *web.Request, email, token, password string) error
}

var pathParam = regexp.MustCompile(`^\{([A-Za-z_][A-Za-z0-9_]*)\}$`)

// matchPath matches "posts/{post}/edit" against "posts/7/edit".
func matchPath(pattern, path string) (map[string]string, bool) {
	want := splitPath(pattern)
	got := splitPath(path)
	if len(want) != len(got) {
		return nil, false
	}
	params := map[string]string{}
	for i, segment := range want {
		if m := pathParam.FindStringSubmatch(segment); m != nil {
			value, err := url.PathUnescape(got[i])
			if err != nil {
				return nil, false
			}
			params[m[1]] = value
		} else if segment != got[i] {
			return nil, false
		}
	}

	return params, true
}

func splitPath(path string) []string {
	out := []string{}
	for _, part := range strings.Split(path, "/") {
		if part != "" {
			out = append(out, part)
		}
	}

	return out
}

func findPage(pages []*Page, path string) (*Page, map[string]string) {
	for _, page := range pages {
		if params, ok := matchPath(page.Path, path); ok {
			return page, params
		}
	}

	return nil, nil
}

func (p *Page) title(ctx *PageCtx) string {
	if p.TitleFn != nil {
		return p.TitleFn(ctx)
	}

	return ctx.Text(p.Title)
}

func (p *Page) subtitle(ctx *PageCtx) string {
	if p.SubtitleFn != nil {
		return p.SubtitleFn(ctx)
	}

	return ctx.Text(p.Subtitle)
}

func (p *Page) hasParams() bool { return strings.Contains(p.Path, "{") }

func labelText(ctx *Ctx, label string, fn func(*Ctx) string) string {
	if fn != nil {
		return fn(ctx)
	}

	return ctx.Text(label)
}

var (
	navigations  = []string{"sidebar", "topbar", "topbar-sidebar", "rail-sidebar"}
	maxWidths    = []string{"sm", "md", "lg", "xl", "2xl", "3xl", "4xl", "5xl", "6xl", "7xl", "full", "prose"}
	stylePresets = []string{"vega", "nova", "maia", "lyra", "mira", "luma", "sera", "rhea"}
	logoHeight   = regexp.MustCompile(`^\d+(\.\d+)?(px|rem|em)$`)
)

func allowed(value string, list []string, what string) error {
	if value == "" || contains(list, value) {
		return nil
	}

	return fmt.Errorf("panel: unknown %s %q; expected one of: %s", what, value, strings.Join(list, ", "))
}

// check fails on an appearance the client cannot render.
func (a Appearance) check() error {
	for _, err := range []error{
		allowed(string(a.DefaultThemeMode), []string{"light", "dark", "system"}, "theme mode"),
		allowed(string(a.MaxContentWidth), maxWidths, "max content width"),
		allowed(string(a.Density), []string{"default", "compact"}, "density"),
		allowed(string(a.StylePreset), stylePresets, "style preset"),
	} {
		if err != nil {
			return err
		}
	}

	return nil
}

// check fails at startup on a panel the client cannot render.
func (p *Panel) check() error {
	if p.Registration != nil && p.LoginPath == "" {
		return fmt.Errorf("panel: Panel.Registration needs LoginPath so new users can sign in")
	}
	if err := allowed(string(p.Navigation), navigations, "navigation"); err != nil {
		return err
	}
	if err := p.Appearance.check(); err != nil {
		return err
	}
	if p.BrandLogoHeight != "" && !logoHeight.MatchString(p.BrandLogoHeight) {
		return fmt.Errorf("panel: invalid brand logo height %q; expected a px, rem or em length", p.BrandLogoHeight)
	}
	if (p.UserLocale == nil) != (p.OnLocaleChange == nil) {
		return fmt.Errorf("panel: UserLocale and OnLocaleChange go together: pass both or neither")
	}
	if p.AuthPage != nil {
		if err := allowed(p.AuthPage.Layout, []string{"center", "split"}, "auth page layout"); err != nil {
			return err
		}
	}

	if err := p.checkPages(); err != nil {
		return err
	}
	if err := p.checkHome(); err != nil {
		return err
	}
	if p.Media != nil {
		if err := p.Media.validate(); err != nil {
			return err
		}
	}

	return p.checkNav()
}

func (p *Panel) checkNav() error {
	eligible := map[string]*NavEntry{}
	for _, page := range p.Pages {
		if page.Nav != nil && !page.hasParams() {
			eligible[page.Path] = page.Nav
		}
	}
	for path, nav := range eligible {
		if nav.Parent == "" {
			continue
		}
		if _, ok := eligible[nav.Parent]; !ok {
			return fmt.Errorf("panel: page %q declares nav parent %q, which is not a nav-eligible page in this panel", path, nav.Parent)
		}
		seen := map[string]bool{path: true}
		for at := nav.Parent; at != ""; at = eligible[at].Parent {
			if seen[at] {
				return fmt.Errorf("panel: nav parent cycle: %q is its own ancestor via %q", at, path)
			}
			seen[at] = true
		}
	}

	return nil
}

// pageURL is the URL of a page path under the panel prefix; the home page ("") is the prefix itself.
func (p *Panel) pageURL(pagePath string) string {
	if pagePath = strings.Trim(pagePath, "/"); pagePath == "" {
		return fallbackTo(p.prefix(), "/")
	}

	return p.prefix() + "/" + pagePath
}

// checkHome fails on a Home that names no page the bare prefix could open.
func (p *Panel) checkHome() error {
	home := strings.Trim(p.Home, "/")
	if home == "" {
		return nil
	}
	for _, page := range p.Pages {
		if strings.Trim(page.Path, "/") == home && !page.hasParams() {
			return nil
		}
	}

	return fmt.Errorf("panel: Panel.Home %q names no page without params", p.Home)
}
