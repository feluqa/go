package panel

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"sort"
	"strings"
	"time"

	"go.feluqa.numerimondes.com/agents/skills"
	panelfrontend "go.feluqa.numerimondes.com/panel/frontend"
	"go.feluqa.numerimondes.com/schemas"
	supportformat "go.feluqa.numerimondes.com/support/format"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Host is the feluqa panel package: one or more panels installed in a Laravel
// for Go application. List it in bootstrap/app.go:
//
//	Packages: []laravel.Package{
//		panel.New(panelpanel.Panel()),
//	},
//
// Register checks every panel and fails the application's start on a panel the
// client cannot render, a duplicate ID or prefix, or two pages whose paths
// overlap. Each panel's pages become named GET routes in the web group
// ("{panel}.{page}", e.g. panel.posts.edit), so route:list shows them and
// urls.Route builds their URLs; the page endpoints (forms, tables, actions…)
// stay one catch-all route under the prefix.
type Host struct {
	panels []*Panel
	err    error
	// zone is APP_TIMEZONE, the zone of every panel: a panel has none of its own.
	zone *time.Location
}

// New returns the package with its panels, each extended by its
// Panel.Packages first.
func New(panels ...*Panel) *Host {
	a := &Host{panels: panels}
	for _, p := range panels {
		if p == nil {
			a.err = errors.New("panel: New got a nil panel")
			return a
		}
		if err := p.registerPlugins(); err != nil {
			a.err = fmt.Errorf("panel %q: %w", p.id(), err)
			return a
		}
	}
	for _, p := range panels {
		if err := p.extend(); err != nil {
			a.err = fmt.Errorf("panel %q: %w", p.id(), err)

			break
		}
		p.installDashboardPage()
	}
	for _, p := range panels {
		p.bootPlugins()
	}

	return a
}

func (p *Panel) installDashboardPage() {
	if hasPage(p.Pages, "dashboard") {
		return
	}
	view := p.Dashboard
	if view == nil {
		view = p.defaultDashboard
	}
	p.Pages = append(p.Pages, &Page{
		Path: "dashboard", Title: "Dashboard", Subtitle: "An overview of this panel.",
		Nav:  &NavEntry{Label: "Dashboard", Icon: "layout-dashboard", Order: -100},
		View: view,
	})
	if p.Home == "" {
		p.Home = "dashboard"
	}
}

func (p *Panel) defaultDashboard(s *S, _ *PageCtx) (Node, error) {
	var pages, navigation int
	groups := map[string]int{}
	for _, page := range p.Pages {
		if page == nil || page.Public || strings.Trim(page.Path, "/") == "dashboard" {
			continue
		}
		pages++
		group := "Other pages"
		if page.Nav != nil && !page.hasParams() {
			navigation++
			group = "Pages"
			if page.Nav.Group != "" {
				group = page.Nav.Group
			} else if page.Nav.Section != "" {
				group = page.Nav.Section
			}
		}
		groups[group]++
	}
	navLinks := navigation + len(p.NavigationItems)
	locales := len(p.Locales)
	if locales == 0 {
		locales = 1
	}
	authStatus, authDescription := "Open", "Guest access is enabled"
	if p.loginPath() != "" {
		authStatus, authDescription = "Protected", "Sign-in is required"
	}
	stats := s.Grid(schemas.Breakpoints{SM: 2, LG: 4},
		s.Stat("Pages").Value(pages).Description("Registered in this panel").Icon("files"),
		s.Stat("Navigation links").Value(navLinks).Description("Pages and custom links").Icon("panel-left"),
		s.Stat("Languages").Value(locales).Description("Available in the interface").Icon("languages"),
		s.Stat("Access").Value(authStatus).Description(authDescription).Icon("shield-check"),
	).Gap(4)

	labels := make([]string, 0, len(groups))
	for label := range groups {
		labels = append(labels, label)
	}
	sort.Strings(labels)
	rows := make([]map[string]any, 0, len(labels))
	for _, label := range labels {
		rows = append(rows, map[string]any{"section": label, "pages": groups[label]})
	}
	if len(rows) == 0 {
		rows = append(rows, map[string]any{"section": "No pages", "pages": 0})
	}
	chart := s.Chart("pages-by-section", "bar").Data(rows).XKey("section").Series(map[string]any{
		"dataKey": "pages", "label": "Pages",
	}).Height(280)

	pageList := s.List("registered-pages").Items(func(*Ctx) ([]*ListItem, error) {
		items := make([]*ListItem, 0, pages)
		for _, page := range p.Pages {
			if page == nil || page.Public || strings.Trim(page.Path, "/") == "dashboard" {
				continue
			}
			label := page.Title
			if label == "" {
				label = page.Path
			}
			item := s.ListItem(label).Meta("Page")
			if page.Nav != nil && !page.hasParams() {
				item.URL(p.pageURL(page.Path))
			}
			items = append(items, item)
		}
		return items, nil
	})

	return s.Stack(
		stats,
		s.Grid(schemas.Breakpoints{LG: 7},
			s.Section(chart).Title("Pages by section").Description("Your panel navigation, grouped by section.").ColSpan(schemas.Cols(4)),
			s.Section(pageList).Title("Registered pages").Description("Pages currently available in this panel.").ColSpan(schemas.Cols(3)),
		).Gap(4),
	), nil
}

// From returns the Host the context's application installed.
func From(ctx context.Context) *Host {
	return laravel.ServicesOf[*Host](ctx)
}

// Timezone is the application's zone, APP_TIMEZONE (Laravel's app.timezone),
// that every date shown to a person is in: panel pages, mails, notifications,
// exports; UTC when it is unset. Stored times stay UTC: convert one only to
// show it. Like From, it panics when ctx's application has no Host.
//
//	at := row.CreatedAt.In(panel.Timezone(ctx)).Format("02.01.2006 15:04")
func Timezone(ctx context.Context) *time.Location {
	if a := From(ctx); a != nil && a.zone != nil {
		return a.zone
	}

	return time.UTC
}

// Panel is the installed panel with id, nil when there is none.
func (a *Host) Panel(id string) *Panel {
	for _, p := range a.panels {
		if p.id() == id {
			return p
		}
	}

	return nil
}

// Panels are the installed panels in the order New got them.
func (a *Host) Panels() []*Panel { return a.panels }

// Register installs the panels' routes and the package's service.
func (a *Host) Register(app *laravel.Registrar) error {
	if len(a.panels) == 0 {
		return errors.New("panel: New needs at least one panel")
	}
	if a.err != nil {
		return a.err
	}
	if err := checkPanels(a.panels); err != nil {
		return err
	}
	a.zone = app.Env().Value("APP_TIMEZONE", time.UTC, time.LoadLocation)
	for _, p := range a.panels {
		p.devFrontend(app)
	}
	builds := make([]panelfrontend.Build, len(a.panels))
	names := make([]string, len(a.panels))
	for i, p := range a.panels {
		builds[i] = p.frontend()
		names[i] = p.id()
	}
	frontends, err := panelfrontend.Register(names, builds, app.Assets)
	if err != nil {
		return err
	}
	for i, assets := range frontends {
		a.panels[i].frontendAssets = assets
	}
	viewFiles, err := fs.Sub(clientViews, "views")
	if err != nil {
		return err
	}
	app.Views(panelfrontend.ViewNamespace, viewFiles)
	app.Services(a)
	app.Commands(skills.NewInstallCommand(a.packageSkills))
	app.Web(func(route *routing.Router, _ *config.Config) {
		for _, p := range a.panels {
			p.routes(route)
		}
	})

	return nil
}

// checkPanels is every startup check across the installed panels.
func checkPanels(panels []*Panel) error {
	ids := map[string]bool{}
	prefixes := map[string]string{}
	for _, p := range panels {
		if p == nil {
			return errors.New("panel: New got a nil panel")
		}
		if err := p.check(); err != nil {
			return fmt.Errorf("panel %q: %w", p.id(), err)
		}
		if ids[p.id()] {
			return fmt.Errorf("panel: two panels have the ID %q; give each its own Panel.ID", p.id())
		}
		ids[p.id()] = true
		if other, taken := prefixes[p.prefix()]; taken {
			return fmt.Errorf("panel: panels %q and %q are both under the prefix %q", other, p.id(), p.prefix())
		}
		prefixes[p.prefix()] = p.id()
	}

	return nil
}

// checkPages fails on a page the router could not tell from another: equal or
// overlapping paths, or two pages with one route name.
func (p *Panel) checkPages() error {
	names := map[string]string{}
	for i, page := range p.Pages {
		if page == nil {
			return fmt.Errorf("panel: Pages[%d] is nil", i)
		}
		if err := checkPagePath(page.Path); err != nil {
			return err
		}
		for _, other := range p.Pages[:i] {
			if pathsOverlap(other.Path, page.Path) {
				return fmt.Errorf("panel: pages %q and %q match the same URLs; make one path more specific", other.Path, page.Path)
			}
		}
		name := page.routeName()
		if other, taken := names[name]; taken {
			return fmt.Errorf("panel: pages %q and %q both take the route name %q; set Page.Name on one", other, page.Path, p.id()+"."+name)
		}
		names[name] = page.Path
	}

	return nil
}

func checkPagePath(path string) error {
	seen := map[string]bool{}
	for _, segment := range splitPath(path) {
		if !strings.ContainsAny(segment, "{}") {
			continue
		}
		m := pathParam.FindStringSubmatch(segment)
		if m == nil {
			return fmt.Errorf("panel: page path %q: a {param} must be a whole segment, such as posts/{post}/edit", path)
		}
		if seen[m[1]] {
			return fmt.Errorf("panel: page path %q names {%s} twice", path, m[1])
		}
		seen[m[1]] = true
	}

	return nil
}

// pathsOverlap reports two page paths that some URL matches and neither is
// strictly more specific than the other, which Go's router refuses at start.
func pathsOverlap(a, b string) bool {
	as, bs := splitPath(a), splitPath(b)
	if len(as) != len(bs) {
		return false
	}
	aWider, bWider := false, false
	for i := range as {
		aParam, bParam := pathParam.MatchString(as[i]), pathParam.MatchString(bs[i])
		switch {
		case !aParam && !bParam && as[i] != bs[i]:
			return false
		case aParam && !bParam:
			aWider = true
		case bParam && !aParam:
			bWider = true
		}
	}

	return aWider == bWider
}

// routeName is the page's name within its panel: Page.Name, else its path's
// literal segments joined by dots, ".show" when it ends in a {param}, and
// "home" for the panel's root page.
func (page *Page) routeName() string {
	if page.Name != "" {
		return page.Name
	}
	parts := []string{}
	last := ""
	for _, segment := range splitPath(page.Path) {
		last = segment
		if !pathParam.MatchString(segment) {
			parts = append(parts, segment)
		}
	}
	switch {
	case len(parts) == 0 && last == "":
		return "home"
	case pathParam.MatchString(last):
		parts = append(parts, "show")
	}

	return strings.Join(parts, ".")
}

// routes registers the panel: a named GET route per page and one catch-all for
// the endpoints, logout and the locale switch, all behind Panel.Middleware.
func (p *Panel) routes(route *routing.Router) {
	route = route.Without(inertia.Middleware{}).Middleware(panelfrontend.NewRoot(p.frontendAssets, func(r *web.Request) string {
		return p.currentLocale(r, p.user(r))
	}))
	route.Middleware(p.Middleware...).Group(func(route *routing.Router) {
		for _, page := range p.Pages {
			name := page.RouteName
			if name == "" {
				name = p.id() + "." + page.routeName()
			}
			route.Get(p.pageURL(page.Path), p.dispatch).Name(name)
		}
		if p.authConfig != nil {
			for _, flow := range p.authConfig.Flows() {
				registered := route.Any(p.pageURL(flow.Path()), p.dispatch)
				if flow.ID() == "reset-password" {
					registered.Name("password.reset")
				}
				if flow.ID() == "verify-email" {
					route.Get(p.pageURL("/verify-email/{id}/{hash}"), p.dispatch).Name("verification.verify")
				}
			}
		}
		route.Any(p.prefix()+"/{feluqaPath...}", p.dispatch)
		if p.prefix() != "" && !p.hasHome() {
			route.Any(p.prefix(), p.dispatch)
		}
	})
}

func (p *Panel) hasHome() bool {
	for _, page := range p.Pages {
		if strings.Trim(page.Path, "/") == "" {
			return true
		}
	}

	return false
}

// URL is the path of one of the panel's pages by its route name, its {params}
// filled in order: p.URL("posts.edit", post.ID) is "/panel/posts/7/edit". Pass
// one map to fill them by name instead. urls.Route(ctx, "panel.posts.edit", "post", 7)
// gives the absolute URL of the same route.
func (p *Panel) URL(page string, params ...any) (string, error) {
	for _, candidate := range p.Pages {
		if candidate.routeName() == page {
			return fillPageURL(p.pageURL(candidate.Path), params)
		}
	}

	return "", fmt.Errorf("panel: panel %q has no page named %q", p.id(), page)
}

func fillPageURL(pattern string, params []any) (string, error) {
	named, byName := map[string]any{}, false
	if len(params) == 1 {
		switch m := params[0].(type) {
		case map[string]any:
			named, byName = m, true
		case map[string]string:
			for k, v := range m {
				named[k] = v
			}
			byName = true
		}
	}
	segments := strings.Split(pattern, "/")
	next := 0
	for i, segment := range segments {
		m := pathParam.FindStringSubmatch(segment)
		if m == nil {
			continue
		}
		var value any
		switch {
		case byName:
			value = named[m[1]]
		case next < len(params):
			value = params[next]
			next++
		}
		text := supportformat.ToString(value)
		if value == nil || text == "" {
			return "", fmt.Errorf("panel: page %q needs a value for {%s}", pattern, m[1])
		}
		segments[i] = url.PathEscape(text)
	}
	if !byName && next < len(params) {
		return "", fmt.Errorf("panel: page %q takes %d params, got %d", pattern, next, len(params))
	}

	return strings.Join(segments, "/"), nil
}

// URL is the path of a page of the panel serving this request, by its route
// name: ctx.URL("posts.edit", post.ID). An unknown name or a missing param
// panics, as any other mistake in a page does.
func (c *Ctx) URL(page string, params ...any) string {
	if c.panel == nil {
		panic("panel: Ctx.URL needs a request served by a panel")
	}
	path, err := c.panel.URL(page, params...)
	if err != nil {
		panic(err)
	}

	return path
}
