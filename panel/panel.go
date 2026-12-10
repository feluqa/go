package panel

import formsview "go.feluqa.numerimondes.com/panel/dsl/forms"
import (
	"fmt"
	authpkg "go.feluqa.numerimondes.com/auth"
	querydata "go.feluqa.numerimondes.com/data"
	formspkg "go.feluqa.numerimondes.com/forms"
	mediapkg "go.feluqa.numerimondes.com/media"
	uploadspkg "go.feluqa.numerimondes.com/media/uploads"
	notificationpkg "go.feluqa.numerimondes.com/notifications"
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	panelfrontend "go.feluqa.numerimondes.com/panel/frontend"
	"go.feluqa.numerimondes.com/panel/internal/delivery"
	pagebuilder "go.feluqa.numerimondes.com/panel/page"
	"go.feluqa.numerimondes.com/support"
	"go.laravel.com/web"
	"regexp"
	"strings"
)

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
	Pages []*pagebuilder.Page
	// Dashboard builds the panel's dashboard page. Its node tree uses the same
	// shadcn-style cards, stats, charts and layout builders as other pages.
	// When set, the package registers /dashboard and uses it as Home by default.
	Dashboard      func(s *pagebuilder.PageBuilder, ctx *pagebuilder.PageCtx) (wire.Node, error)
	frontendBuild  *panelfrontend.Build
	frontendAssets *panelfrontend.Assets
	authConfig     *authpkg.Config
	// User reads the signed-in user; nil (or a nil result) is a guest.
	User func(r *web.Request) any
	// AuthPage customizes the shared simple-page layout for login, registration
	// and password recovery. Set Layout to "center" or "split"; Image is optional.
	AuthPage *pagebuilder.AuthPageLayout
	// Home is the page path the bare prefix opens ("dashboard" → /panel/dashboard)
	// when no page sits at the root; empty opens the first sidebar link.
	Home string
	// AllowGuests opens the panel to guests when no login flow is configured.
	AllowGuests bool
	// Logout runs on POST {prefix}/logout before the redirect to the login flow.
	Logout func(r *web.Request) error
	// Driver runs table, relation and reorder queries; data.DefaultDriver when nil.
	Driver querydata.QueryDriver
	// Notifications turns on the header bell and its API under {prefix}/api/notifications.
	Notifications *notificationpkg.Config
	// HostRules are rules only the host can check (unique, exists).
	HostRules map[string]formspkg.HostRule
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
	Fields map[string]func(name string) formsview.Field
	// DisableUnsavedGuard turns off the "leave with unsaved changes?" prompt of forms.
	DisableUnsavedGuard bool

	// Navigation is the shell layout; NavSidebar by default.
	Navigation support.Navigation
	// NavigationGroups order and label the sidebar groups pages name in NavEntry.Group.
	NavigationGroups []pagebuilder.NavGroup
	// NavigationItems are extra sidebar links that are not pages (docs, the site).
	NavigationItems []pagebuilder.NavLink
	// UserMenuItems are extra links in the user menu.
	UserMenuItems []pagebuilder.NavLink
	Chrome        *pagebuilder.Chrome
	Appearance    pagebuilder.Appearance
	// CommandPalette configures the ⌘K palette.
	CommandPalette     pagebuilder.Palette
	DisableBreadcrumbs bool
	// Environment names the app environment; EnvironmentIndicator decides the badge.
	Environment          string
	EnvironmentIndicator func(r *web.Request, environment string) *pagebuilder.EnvironmentBadge
	// BrandLogo and DarkModeBrandLogo are image URLs shown instead of Brand.
	BrandLogo         string
	DarkModeBrandLogo string
	// BrandLogoHeight is a CSS length in px, rem or em ("2rem").
	BrandLogoHeight string
	Favicon         string

	// Uploads limits the file and image fields' uploads.
	Uploads uploadspkg.Config
	// Media turns on the media library API under {prefix}/api/media (MediaLibraryPage,
	// the media picker field).
	Media *mediapkg.Config

	// Packages extend the panel when panel.New installs it, in order: each adds
	// its pages, field kinds, rules, nav groups and Gates to the panel the host
	// built (Packages: []panel.Package{site} for the cms).
	Packages []Package
	Plugins  []Plugin
	// Gates decide whether a signed-in user may use the panel at all, like a
	// panel gate in PHP; every gate must pass. See PanelGate.
	Gates []PanelGate

	extended  bool
	extending bool
	extendErr error
	mods      []pageMod
}

// Auth installs replaceable authentication flows on this panel.
func (p *Panel) Auth(config *authpkg.Config) *Panel { p.authConfig = config; return p }

func hasPage(pages []*pagebuilder.Page, path string) bool {
	for _, page := range pages {
		if page != nil && strings.Trim(page.Path, "/") == strings.Trim(path, "/") {
			return true
		}
	}
	return false
}

var (
	navigations = []string{"sidebar", "topbar", "topbar-sidebar", "rail-sidebar"}

	logoHeight = regexp.MustCompile(`^\d+(\.\d+)?(px|rem|em)$`)
)

// check fails at startup on a panel the client cannot render.
func (p *Panel) check() error {
	if p.authConfig != nil {
		if err := p.authConfig.Validate(); err != nil {
			return fmt.Errorf("panel: authentication: %w", err)
		}
		paths := map[string]bool{}
		for _, flow := range p.authConfig.Flows() {
			path := strings.Trim(flow.Path(), "/")
			if paths[path] {
				return fmt.Errorf("panel: authentication flows share path %q", path)
			}
			paths[path] = true
			if page, _ := delivery.FindPage(p.Pages, path); page != nil {
				return fmt.Errorf("panel: authentication flow %q conflicts with page %q", flow.ID(), path)
			}
		}
	}
	if err := pagebuilder.Allowed(string(p.Navigation), navigations, "navigation"); err != nil {
		return err
	}
	if err := p.Appearance.Check(); err != nil {
		return err
	}
	if p.BrandLogoHeight != "" && !logoHeight.MatchString(p.BrandLogoHeight) {
		return fmt.Errorf("panel: invalid brand logo height %q; expected a px, rem or em length", p.BrandLogoHeight)
	}
	if (p.UserLocale == nil) != (p.OnLocaleChange == nil) {
		return fmt.Errorf("panel: UserLocale and OnLocaleChange go together: pass both or neither")
	}
	if p.AuthPage != nil {
		if err := pagebuilder.Allowed(p.AuthPage.Layout, []string{"center", "split"}, "auth page layout"); err != nil {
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
		if err := p.Media.Validate(); err != nil {
			return err
		}
	}

	return p.checkNav()
}

func (p *Panel) checkNav() error {
	eligible := map[string]*pagebuilder.NavEntry{}
	for _, page := range p.Pages {
		if page.Nav != nil && !page.HasParams() {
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
		return delivery.FallbackTo(p.server().Prefix(), "/")
	}

	return p.server().Prefix() + "/" + pagePath
}

// checkHome fails on a Home that names no page the bare prefix could open.
func (p *Panel) checkHome() error {
	home := strings.Trim(p.Home, "/")
	if home == "" {
		return nil
	}
	for _, page := range p.Pages {
		if strings.Trim(page.Path, "/") == home && !page.HasParams() {
			return nil
		}
	}

	return fmt.Errorf("panel: Panel.Home %q names no page without params", p.Home)
}
