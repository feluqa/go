package panel

import (
	"encoding/json"
	"fmt"
	formspkg "go.feluqa.numerimondes.com/forms"
	"go.feluqa.numerimondes.com/schemas"
	"go.feluqa.numerimondes.com/support"
	supportformat "go.feluqa.numerimondes.com/support/format"
	"net/http"
	"slices"
	"sort"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

const sessionLocale = "feluqa.locale"

// requestCtx is the request's panel context: user, locale, gate, timezone.
func (p *Panel) requestCtx(r *web.Request) (*Ctx, error) {
	return p.buildCtx(r, p.contentLocales)
}

// buildCtx is requestCtx with its content locales read by locales.
func (p *Panel) buildCtx(r *web.Request, locales func(*web.Request) ([]string, string, error)) (*Ctx, error) {
	ctx := NewCtx(r.Context())
	ctx.panel = p
	ctx.User = p.user(r)
	ctx.Locale = p.currentLocale(r, ctx.User)
	ctx.Messages = p.Messages[ctx.Locale]
	ctx.ValidationMessages = p.ValidationMessages[ctx.Locale]
	ctx.Strings = p.StringsFor(ctx.Locale)
	contentLocales, def, err := locales(r)
	if err != nil {
		return nil, err
	}
	if len(contentLocales) > 0 {
		ctx.ContentLocales = contentLocales
	}
	if def != "" {
		ctx.DefaultContentLocale = def
	}
	ctx.Timezone = Timezone(r.Context())
	ctx.UnsavedGuard = !p.DisableUnsavedGuard
	user := ctx.User
	switch {
	case p.Can != nil:
		ctx.Can = func(ability string, args ...any) bool { return p.Can(user, ability, args...) }
	case p.Abilities != nil:
		ctx.Can = func(ability string, args ...any) bool {
			check := p.Abilities[ability]

			return check != nil && check(user, args...)
		}
	}

	return ctx, nil
}

// contentLocales are ContentLocalesFor's answer (a default outside it falls
// to the first), or the static ones, as before, when it is unset or gives
// none.
func (p *Panel) contentLocales(r *web.Request) ([]string, string, error) {
	if p.ContentLocalesFor != nil {
		locales, def, err := p.ContentLocalesFor(r)
		if err != nil {
			return nil, "", fmt.Errorf("panel: content locales: %w", err)
		}
		if len(locales) > 0 {
			if !slices.Contains(locales, def) {
				def = locales[0]
			}

			return locales, def, nil
		}
	}

	return p.staticContentLocales(r)
}

// staticContentLocales are ContentLocales and DefaultContentLocale.
func (p *Panel) staticContentLocales(*web.Request) ([]string, string, error) {
	def := p.DefaultContentLocale
	if def == "" && len(p.ContentLocales) > 0 {
		def = p.ContentLocales[0]
	}

	return p.ContentLocales, def, nil
}

// StringsFor is the host dictionary of locale (Panel.Strings), else the one of
// the panel's default Locale; nil when neither has one.
func (p *Panel) StringsFor(locale string) map[string]string {
	if strings, ok := p.Strings[locale]; ok {
		return strings
	}

	if p.Locale != "" {
		return p.Strings[p.Locale]
	}

	return p.Strings[p.uiLocales()[0]]
}

func (p *Panel) uiLocales() []string {
	if len(p.Locales) == 0 {
		return []string{"en"}
	}

	return p.Locales
}

// currentLocale is the user's saved locale, then the session's pick, then the default.
func (p *Panel) currentLocale(r *web.Request, user any) string {
	available := p.uiLocales()
	if user != nil && p.UserLocale != nil {
		if saved := p.UserLocale(user); slices.Contains(available, saved) {
			return saved
		}
	}
	if r.HasSession() {
		if stored, ok := r.Session().Get(sessionLocale).(string); ok && slices.Contains(available, stored) {
			return stored
		}
	}
	if p.Locale != "" {
		return p.Locale
	}

	return available[0]
}

// clientMessages are the bundled strings of the locale under the host's own.
func (p *Panel) clientMessages(locale string) map[string]string {
	catalogsOnce.Do(loadCatalogs)
	out := map[string]string{}
	for k, v := range catalogs[locale] {
		out[k] = v
	}
	for k, v := range p.Messages[locale] {
		out[k] = v
	}

	return out
}

// userProp is the signed-in user as the client sees it: panelProps when the user
// type defines it, else its JSON (json:"-" fields, like the password, stay out).
func userProp(user any) any {
	if user == nil {
		return nil
	}
	if props, ok := user.(interface{ panelProps() map[string]any }); ok {
		return props.panelProps()
	}
	raw, err := json.Marshal(user)
	if err != nil {
		return nil
	}
	var out map[string]any
	if json.Unmarshal(raw, &out) != nil {
		return nil
	}
	for _, secret := range []string{"password", "remember_token", "two_factor_secret", "two_factor_recovery_codes"} {
		delete(out, secret)
	}

	return out
}

// sharedProps is the feluqa prop: the panel's chrome, locale and signed-in user.
func (p *Panel) sharedProps(r *web.Request, ctx *Ctx) (map[string]any, error) {
	nav, err := p.buildNav(r, ctx)
	if err != nil {
		return nil, err
	}
	chrome, err := p.serializeChrome(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"panel":                p.id(),
		"user":                 userProp(ctx.User),
		"nav":                  nav,
		"userMenuItems":        p.linkItems(r, ctx, p.UserMenuItems),
		"chrome":               chrome,
		"brand":                nullString(p.Brand),
		"brandLogo":            p.brandLogoProp(),
		"favicon":              nullString(p.Favicon),
		"navigation":           p.navigationFor(r),
		"appearance":           appearanceProp(p.appearanceFor(r)),
		"environment":          p.environmentProp(r),
		"prefix":               p.prefix(),
		"apiBase":              p.prefix() + "/api",
		"locale":               ctx.Locale,
		"locales":              p.uiLocales(),
		"messages":             p.clientMessages(ctx.Locale),
		"contentLocales":       ctx.ContentLocales,
		"defaultContentLocale": ctx.DefaultLocale(),
		"timezone":             ctx.location().String(),
		"notifications":        map[string]any{"pollInterval": p.Notifications.PollMilliseconds()},
		"palette":              p.paletteProp(ctx),
	}, nil
}

func nullString(value string) any {
	if value == "" {
		return nil
	}

	return value
}

func (p *Panel) brandLogoProp() any {
	if p.BrandLogo == "" {
		return nil
	}
	out := map[string]any{"src": p.BrandLogo}
	setIf(out, "darkSrc", p.DarkModeBrandLogo)
	setIf(out, "height", p.BrandLogoHeight)

	return out
}

func appearanceProp(a Appearance) any {
	out := map[string]any{}
	if a.DisableDarkMode {
		out["darkMode"] = false
	}
	if a.DefaultThemeMode != "" && a.DefaultThemeMode != "system" {
		out["defaultTheme"] = string(a.DefaultThemeMode)
	}
	setIf(out, "maxWidth", string(a.MaxContentWidth))
	if a.Density == "compact" {
		out["density"] = "compact"
	}
	if a.StylePreset != "" && a.StylePreset != "vega" {
		out["stylePreset"] = string(a.StylePreset)
	}
	if len(out) == 0 {
		return nil
	}

	return out
}

var environmentColors = map[string]string{
	"local": "success", "development": "success", "dev": "success",
	"testing": "info", "test": "info", "staging": "warning", "stage": "warning", "production": "danger",
}

// environmentProp is the header badge: hidden in production and without an indicator.
func (p *Panel) environmentProp(r *web.Request) any {
	if p.EnvironmentIndicator == nil || p.Environment == "" {
		return nil
	}
	badge := p.EnvironmentIndicator(r, p.Environment)
	if badge == nil {
		return nil
	}
	out := *badge
	if out.Label == "" {
		out.Label = strings.ToUpper(p.Environment[:1]) + p.Environment[1:]
	}
	if out.Color == "" {
		out.Color = support.Color(environmentColors[p.Environment])
	}
	if out.Color == "" {
		out.Color = "gray"
	}

	return out
}

// ShowEnvironment is the stock indicator: every environment but production.
func ShowEnvironment(_ *web.Request, environment string) *EnvironmentBadge {
	if environment == "production" {
		return nil
	}

	return &EnvironmentBadge{}
}

func (p *Panel) paletteProp(ctx *Ctx) any {
	palette := p.CommandPalette
	if palette.Disabled {
		return nil
	}
	hotkey := palette.Hotkey
	if hotkey == "" {
		hotkey = "mod+k"
	}
	out := map[string]any{"hotkey": hotkey}
	setIf(out, "placeholder", palette.Placeholder)
	if palette.ExcludeNav {
		out["includeNav"] = false
	}
	commands := []any{}
	for _, c := range palette.Commands {
		item := map[string]any{"label": c.Label}
		setIf(item, "href", c.URL)
		setIf(item, "handler", c.Handler)
		if c.Icon != "" {
			item["icon"] = schemas.IconValue(c.Icon, nil)
		}
		setIf(item, "group", c.Group)
		if c.NewTab {
			item["newTab"] = true
		}
		if len(c.Keywords) > 0 {
			item["keywords"] = c.Keywords
		}
		commands = append(commands, item)
	}
	if len(commands) > 0 {
		out["commands"] = commands
	}

	return out
}

// serializeChrome is the three shell areas; server actions cannot live there.
func (p *Panel) serializeChrome(ctx *Ctx) (map[string]any, error) {
	c := p.Chrome
	if c == nil {
		c = &Chrome{}
	}
	s := NewS(ctx)
	header := c.Header
	if header == nil {
		header = func(s *S) Node {
			items := []Node{s.UserMenu()}
			if c.HeaderItems != nil {
				items = c.HeaderItems(s, items)
			}

			return s.Flex(items...).Align("center")
		}
	}
	sidebar := c.Sidebar
	if sidebar == nil {
		sidebar = func(s *S) Node {
			items := []Node{s.Logo(), s.NavMenu()}
			if c.SidebarItems != nil {
				items = c.SidebarItems(s, items)
			}

			return s.Stack(items...)
		}
	}
	out := map[string]any{"footer": nil}
	areas := map[string]func(*S) Node{"header": header, "sidebar": sidebar}
	if c.Footer != nil {
		areas["footer"] = c.Footer
	}
	for name, area := range areas {
		node := area(s)
		if node == nil {
			out[name] = nil

			continue
		}
		tree, err := Materialize(ctx, node)
		if err != nil {
			return nil, err
		}
		if action := serverAction(tree); action != "" {
			return nil, &HTTPError{Status: http.StatusInternalServerError, Message: "panel: chrome." + name + ": server action \"" + action + "\" cannot resolve outside a page; use URL or Custom"}
		}
		out[name] = tree
	}

	return out, nil
}

func serverAction(tree any) string {
	switch v := tree.(type) {
	case map[string]any:
		if v["kind"] == "action" {
			if spec, ok := bag(v["options"])["spec"].(map[string]any); ok && spec["type"] == "server" {
				return supportformat.ToString(v["name"])
			}
		}
		for _, child := range v {
			if found := serverAction(child); found != "" {
				return found
			}
		}
	case []any:
		for _, child := range v {
			if found := serverAction(child); found != "" {
				return found
			}
		}
	}

	return ""
}

type navItem = map[string]any

type navEntry struct {
	page    *Page
	item    navItem
	allowed bool
}

// buildNav is the sidebar: pages with a Nav and no params, gated by Authorize,
// nested by Parent, plus the panel's own links; badges resolve per request.
func (p *Panel) buildNav(r *web.Request, ctx *Ctx) ([]any, error) {
	entries := map[string]*navEntry{}
	order := []string{}
	for _, page := range p.Pages {
		if page.Nav == nil || page.hasParams() {
			continue
		}
		pctx := &PageCtx{Ctx: ctx, Params: map[string]string{}, Request: r}
		item, err := p.pageItem(ctx, page)
		if err != nil {
			return nil, err
		}
		entries[page.Path] = &navEntry{page: page, item: item, allowed: page.Authorize == nil || page.Authorize(pctx)}
		order = append(order, page.Path)
	}
	groups := map[string][]navItem{}
	groupOrder := []string{}
	push := func(group, section string, item navItem) {
		if _, ok := groups[group]; !ok {
			groupOrder = append(groupOrder, group)
		}
		if group != "" && section != "" {
			item["section"] = section
		}
		groups[group] = append(groups[group], item)
	}
	for _, path := range order {
		entry := entries[path]
		// The home page's path is "", so a root page's empty Parent must not find it.
		var parent *navEntry
		if entry.page.Nav.Parent != "" {
			parent = entries[entry.page.Nav.Parent]
		}
		if entry.allowed && (parent == nil || !parent.allowed) {
			push(entry.page.Nav.Group, entry.page.Nav.Section, withChildren(path, entries, order))
		}
	}
	for _, link := range p.allowedLinks(r, ctx, p.NavigationItems) {
		item := linkItem(ctx, link)
		item["order"] = link.Sort
		push(link.Group, link.Section, item)
	}

	return p.assembleGroups(ctx, groups, groupOrder), nil
}

func (p *Panel) pageItem(ctx *Ctx, page *Page) (navItem, error) {
	nav := page.Nav
	label := labelText(ctx, nav.Label, nav.LabelFn)
	if label == "" {
		label = ctx.Text(page.Title)
	}
	item := navItem{"label": label, "href": p.pageURL(page.Path), "order": nav.Order}
	if nav.Icon != "" {
		item["icon"] = schemas.IconValue(nav.Icon, nil)
	}
	badge := nav.Badge
	if nav.BadgeFn != nil {
		var err error
		if badge, err = nav.BadgeFn(ctx); err != nil {
			return nil, err
		}
	}
	if badge != "" {
		item["badge"] = badge
		setIf(item, "badgeColor", string(nav.BadgeColor))
	}

	return item, nil
}

func withChildren(path string, entries map[string]*navEntry, order []string) navItem {
	children := []navItem{}
	for _, child := range order {
		entry := entries[child]
		if entry.page.Nav.Parent != "" && entry.page.Nav.Parent == path && entry.allowed {
			children = append(children, withChildren(child, entries, order))
		}
	}
	sortItems(children)
	item := entries[path].item
	if len(children) > 0 {
		list := make([]any, len(children))
		for i, c := range children {
			list[i] = c
		}
		item["children"] = list
	}

	return item
}

func sortItems(items []navItem) {
	sort.SliceStable(items, func(i, j int) bool { return toInt(items[i]["order"]) < toInt(items[j]["order"]) })
}

func toInt(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case float64:
		return int(n)
	}

	return 0
}

func (p *Panel) assembleGroups(ctx *Ctx, groups map[string][]navItem, seen []string) []any {
	rank := func(key string) int {
		if key == "" {
			return -1
		}
		for i, def := range p.NavigationGroups {
			if def.Key == key {
				return i
			}
		}

		return 1 << 30
	}
	keys := slices.Clone(seen)
	sort.SliceStable(keys, func(i, j int) bool { return rank(keys[i]) < rank(keys[j]) })
	out := []any{}
	for _, key := range keys {
		out = append(out, p.wireGroup(ctx, key, groups[key]))
	}

	return out
}

func (p *Panel) navGroup(key string) *NavGroup {
	for i := range p.NavigationGroups {
		if p.NavigationGroups[i].Key == key {
			return &p.NavigationGroups[i]
		}
	}

	return nil
}

func (p *Panel) groupLabel(ctx *Ctx, key string) string {
	if def := p.navGroup(key); def != nil {
		if label := labelText(ctx, def.Label, def.LabelFn); label != "" {
			return label
		}
	}

	return key
}

func (p *Panel) wireGroup(ctx *Ctx, key string, items []navItem) map[string]any {
	sortItems(items)
	def := p.navGroup(key)
	out := map[string]any{"key": key, "group": nil}
	if key != "" {
		out["group"] = p.groupLabel(ctx, key)
	}
	declared := [][2]string{}
	if def != nil {
		for _, d := range def.Sections {
			declared = append(declared, [2]string{d[0], ctx.Text(d[1])})
		}
		if def.Icon != "" {
			out["icon"] = schemas.IconValue(def.Icon, nil)
		}
		if def.Collapsible || def.Collapsed {
			out["collapsible"] = true
		}
		if def.Collapsed {
			out["collapsed"] = true
		}
		setIf(out, "description", ctx.Text(def.Description))
	}
	arranged, sections := arrangeSections(items, declared)
	out["items"] = arranged
	if len(sections) > 0 {
		out["sections"] = sections
	}

	return out
}

// arrangeSections: unsectioned, then declared, then undeclared in first-seen order.
func arrangeSections(items []navItem, declared [][2]string) ([]any, []any) {
	keys := []string{}
	labels := map[string]string{}
	for _, d := range declared {
		keys = append(keys, d[0])
		labels[d[0]] = d[1]
	}
	buckets := map[string][]navItem{}
	out := []any{}
	for _, item := range items {
		section, _ := item["section"].(string)
		if section == "" {
			out = append(out, item)

			continue
		}
		if !slices.Contains(keys, section) {
			keys = append(keys, section)
		}
		buckets[section] = append(buckets[section], item)
	}
	sections := []any{}
	for _, key := range keys {
		if len(buckets[key]) == 0 {
			continue
		}
		for _, item := range buckets[key] {
			out = append(out, item)
		}
		label := labels[key]
		if label == "" {
			label = key
		}
		sections = append(sections, map[string]any{"key": key, "label": label})
	}

	return out, sections
}

func (p *Panel) allowedLinks(r *web.Request, ctx *Ctx, links []NavLink) []NavLink {
	out := []NavLink{}
	pctx := &PageCtx{Ctx: ctx, Params: map[string]string{}, Request: r}
	for _, link := range links {
		if link.Authorize == nil || link.Authorize(pctx) {
			out = append(out, link)
		}
	}

	return out
}

func linkItem(ctx *Ctx, link NavLink) navItem {
	item := navItem{"label": labelText(ctx, link.Label, link.LabelFn), "href": link.URL}
	if link.Icon != "" {
		item["icon"] = schemas.IconValue(link.Icon, nil)
	}
	if link.NewTab {
		item["newTab"] = true
	}

	return item
}

func (p *Panel) linkItems(r *web.Request, ctx *Ctx, links []NavLink) []any {
	out := []any{}
	for _, link := range p.allowedLinks(r, ctx, links) {
		out = append(out, linkItem(ctx, link))
	}

	return out
}

// firstPageHref is where the bare panel URL lands: the first in-panel sidebar link.
func firstPageHref(groups []any, prefix string) string {
	var walk func(items []any) string
	walk = func(items []any) string {
		for _, raw := range items {
			item := bag(raw)
			href, _ := item["href"].(string)
			if strings.HasPrefix(href, prefix+"/") && item["newTab"] != true {
				return href
			}
			children, _ := item["children"].([]any)
			if found := walk(children); found != "" {
				return found
			}
		}

		return ""
	}
	for _, group := range groups {
		items, _ := bag(group)["items"].([]any)
		if found := walk(items); found != "" {
			return found
		}
	}

	return ""
}

// breadcrumbs: the page's own, else its nav group (linked to the group's first
// page this user may open) and its title.
func (p *Panel) breadcrumbs(res *resolved) []Crumb {
	page, ctx := res.page, res.ctx
	if page.Breadcrumbs != nil {
		return page.Breadcrumbs(ctx)
	}
	title := Crumb{Label: page.title(ctx)}
	if page.Nav == nil || page.Nav.Group == "" {
		return []Crumb{title}
	}
	group := Crumb{Label: p.groupLabel(ctx.Ctx, page.Nav.Group)}
	for _, other := range p.Pages {
		if other == page || other.Nav == nil || other.Nav.Group != page.Nav.Group || other.hasParams() {
			continue
		}
		if other.Authorize == nil || other.Authorize(&PageCtx{Ctx: ctx.Ctx, Params: map[string]string{}, Request: ctx.Request}) {
			group.URL = p.pageURL(other.Path)

			break
		}
	}

	return []Crumb{group, title}
}

// pageProps are the feluqa/panel/Page props: the tree, every included form's record and
// the shared feluqa prop.
func (p *Panel) pageProps(res *resolved) (inertia.Props, error) {
	ctx := res.ctx.Ctx
	structure, err := Materialize(ctx, res.tree)
	if err != nil {
		return nil, err
	}
	data := map[string]any{}
	for _, form := range res.s.Forms() {
		if !form.included(ctx) {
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
		"title":     res.page.title(res.ctx),
		"layout":    fallbackTo(res.page.Layout, "panel"),
		"structure": structure,
		"data":      data,
		"params":    res.ctx.Params,
		"feluqa":    shared,
	}
	if subtitle := res.page.subtitle(res.ctx); subtitle != "" {
		props["subtitle"] = subtitle
	}
	if len(res.headerActions) > 0 {
		header, err := Materialize(ctx, res.headerActions)
		if err != nil {
			return nil, err
		}
		props["headerActions"] = header
	}
	if res.page.Nav != nil && res.page.Nav.Group != "" {
		props["navGroup"] = res.page.Nav.Group
	}
	if !p.DisableBreadcrumbs {
		props["breadcrumbs"] = p.breadcrumbs(res)
	}

	return props, nil
}

func fallbackTo(value, fallback string) string {
	if value == "" {
		return fallback
	}

	return value
}

// page answers a GET for one of the panel's pages.
func (p *Panel) page(r *web.Request, path string) *web.Response {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return nil
	}
	page, params := findPage(p.Pages, path)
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
				inertia.ViewData(r, "simplePage", p.AuthPage)
			}
			return inertia.Render("feluqa/panel/Page", props)
		}
	}

	return p.pageError(r, err)
}

// pageError renders a 404 or 403 a page raises as a page, not raw JSON. A
// missing row from the database (model.Find, db.First, sql.ErrNoRows) is a 404
// too, as ModelNotFoundException is in Laravel.
func (p *Panel) pageError(r *web.Request, err error) *web.Response {
	if r.ExpectsJSON() {
		return errorResponse(err)
	}
	var httpErr *HTTPError
	if asHTTP(err, &httpErr) && (httpErr.Status == http.StatusNotFound || httpErr.Status == http.StatusForbidden) {
		return p.errorPage(r, httpErr.Status)
	}
	if db.IsNotFound(err) {
		return p.errorPage(r, http.StatusNotFound)
	}

	return errorResponse(err)
}

// errorPage is feluqa/panel/ErrorPage inside the shell, or the center layout for a guest.
func (p *Panel) errorPage(r *web.Request, status int) *web.Response {
	return p.renderErrorPage(r, status, false)
}

// renderErrorPage is errorPage; refused is a user a Gate turned away, who gets
// the center layout and no nav.
func (p *Panel) renderErrorPage(r *web.Request, status int, refused bool) *web.Response {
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
func (p *Panel) fallback(r *web.Request, path string) *web.Response {
	if (r.Method != http.MethodGet && r.Method != http.MethodHead) || r.ExpectsJSON() {
		return jsonStatus(http.StatusNotFound, "Not found")
	}
	if path == "" {
		if p.loginPath() != "" && p.user(r) == nil {
			return redirectVisit(p.loginPath())
		}
		if home := strings.Trim(p.Home, "/"); home != "" {
			return redirectVisit(p.prefix() + "/" + home)
		}
		ctx, err := p.requestCtx(r)
		if err != nil {
			return web.Fail(err)
		}
		nav, err := p.buildNav(r, ctx)
		if err != nil {
			return web.Fail(err)
		}
		if home := firstPageHref(nav, p.prefix()); home != "" {
			return redirectVisit(home)
		}
	}

	return p.errorPage(r, http.StatusNotFound)
}

func redirectVisit(location string) *web.Response {
	if strings.HasPrefix(location, "/") && !strings.HasPrefix(location, "//") {
		return web.Redirect(location)
	}

	return inertia.Location(location)
}

// panelRoute is the panel's own routes: logout and the UI locale switch.
func (p *Panel) panelRoute(r *web.Request, path string) *web.Response {
	if r.Method != http.MethodPost {
		return nil
	}
	switch path {
	case "logout":
		if p.Logout != nil {
			if err := p.Logout(r); err != nil {
				return web.Fail(err)
			}
		} else if p.authConfig != nil {
			if err := auth.Logout(r); err != nil {
				return web.Fail(err)
			}
		}

		return redirectVisit(fallbackTo(p.loginPath(), p.prefix()+"/"))
	case "locale":
		return p.switchLocale(r)
	}

	return nil
}

func (p *Panel) switchLocale(r *web.Request) *web.Response {
	locale, _ := p.readInput(r)["locale"].(string)
	back := backTo(r, strings.TrimSuffix(r.URL.Path, "/locale"))
	if !slices.Contains(p.uiLocales(), locale) {
		flashErrors(r, formspkg.ValidationErrors{"locale": {"The selected locale is invalid."}})

		return back
	}
	if user := p.user(r); user != nil && p.OnLocaleChange != nil {
		if err := p.OnLocaleChange(r, user, locale); err != nil {
			return web.Fail(err)
		}
	}
	if r.HasSession() {
		r.Session().Put(sessionLocale, locale)
	}

	return back
}

// backTo redirects to the Referer when it is the same page, else to fallback.
func backTo(r *web.Request, fallback string) *web.Response {
	if referer := r.Header.Get("Referer"); referer != "" {
		if u, err := r.URL.Parse(referer); err == nil && u.Host == r.Host && u.Path == fallback {
			return web.Redirect(u.RequestURI())
		}
	}

	return web.Redirect(fallback)
}
