package delivery

import (
	"encoding/json"

	"go.feluqa.numerimondes.com/panel/dsl/node"
	"go.feluqa.numerimondes.com/panel/dsl/wire"

	pagebuilder "go.feluqa.numerimondes.com/panel/page"
	"go.feluqa.numerimondes.com/panel/request"
	"go.feluqa.numerimondes.com/schemas"
	"go.feluqa.numerimondes.com/support"
	supportformat "go.feluqa.numerimondes.com/support/format"

	"go.laravel.com/web"
	"net/http"

	"strings"
)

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
func (p *Server) sharedProps(r *web.Request, ctx *request.Ctx) (map[string]any, error) {
	nav, err := p.buildNav(r, ctx)
	if err != nil {
		return nil, err
	}
	chrome, err := p.serializeChrome(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"panel":                p.Id(),
		"user":                 userProp(ctx.User),
		"nav":                  nav,
		"userMenuItems":        p.linkItems(r, ctx, p.Services.UserMenuItems()),
		"chrome":               chrome,
		"brand":                nullString(p.Services.Brand()),
		"brandLogo":            p.brandLogoProp(),
		"favicon":              nullString(p.Services.Favicon()),
		"navigation":           p.Services.NavigationFor(r),
		"appearance":           appearanceProp(p.Services.AppearanceFor(r)),
		"environment":          p.environmentProp(r),
		"prefix":               p.Prefix(),
		"apiBase":              p.Prefix() + "/api",
		"locale":               ctx.Locale,
		"locales":              p.uiLocales(),
		"messages":             p.clientMessages(ctx.Locale),
		"contentLocales":       ctx.ContentLocales,
		"defaultContentLocale": ctx.DefaultLocale(),
		"timezone":             ctx.Location().String(),
		"notifications":        map[string]any{"pollInterval": p.Services.Notifications().PollMilliseconds()},
		"palette":              p.paletteProp(ctx),
	}, nil
}

func nullString(value string) any {
	if value == "" {
		return nil
	}

	return value
}

func (p *Server) brandLogoProp() any {
	if p.Services.BrandLogo() == "" {
		return nil
	}
	out := map[string]any{"src": p.Services.BrandLogo()}
	node.SetText(out, "darkSrc", p.Services.DarkModeBrandLogo())
	node.SetText(out, "height", p.Services.BrandLogoHeight())

	return out
}

func appearanceProp(a pagebuilder.Appearance) any {
	out := map[string]any{}
	if a.DisableDarkMode {
		out["darkMode"] = false
	}
	if a.DefaultThemeMode != "" && a.DefaultThemeMode != "system" {
		out["defaultTheme"] = string(a.DefaultThemeMode)
	}
	node.SetText(out, "maxWidth", string(a.MaxContentWidth))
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
func (p *Server) environmentProp(r *web.Request) any {
	if p.Services.EnvironmentIndicator() == nil || p.Services.Environment() == "" {
		return nil
	}
	badge := p.Services.EnvironmentIndicator()(r, p.Services.Environment())
	if badge == nil {
		return nil
	}
	out := *badge
	if out.Label == "" {
		out.Label = strings.ToUpper(p.Services.Environment()[:1]) + p.Services.Environment()[1:]
	}
	if out.Color == "" {
		out.Color = support.Color(environmentColors[p.Services.Environment()])
	}
	if out.Color == "" {
		out.Color = "gray"
	}

	return out
}

// ShowEnvironment is the stock indicator: every environment but production.
func ShowEnvironment(_ *web.Request, environment string) *pagebuilder.EnvironmentBadge {
	if environment == "production" {
		return nil
	}

	return &pagebuilder.EnvironmentBadge{}
}

func (p *Server) paletteProp(ctx *request.Ctx) any {
	palette := p.Services.CommandPalette()
	if palette.Disabled {
		return nil
	}
	hotkey := palette.Hotkey
	if hotkey == "" {
		hotkey = "mod+k"
	}
	out := map[string]any{"hotkey": hotkey}
	node.SetText(out, "placeholder", palette.Placeholder)
	if palette.ExcludeNav {
		out["includeNav"] = false
	}
	commands := []any{}
	for _, c := range palette.Commands {
		item := map[string]any{"label": c.Label}
		node.SetText(item, "href", c.URL)
		node.SetText(item, "handler", c.Handler)
		if c.Icon != "" {
			item["icon"] = schemas.IconValue(c.Icon, nil)
		}
		node.SetText(item, "group", c.Group)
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
func (p *Server) serializeChrome(ctx *request.Ctx) (map[string]any, error) {
	c := p.Services.Chrome()
	if c == nil {
		c = &pagebuilder.Chrome{}
	}
	s := pagebuilder.NewPageBuilder(ctx)
	header := c.Header
	if header == nil {
		header = func(s *pagebuilder.PageBuilder) wire.Node {
			items := []wire.Node{s.UserMenu()}
			if c.HeaderItems != nil {
				items = c.HeaderItems(s, items)
			}

			return s.Flex(items...).Align("center")
		}
	}
	sidebar := c.Sidebar
	if sidebar == nil {
		sidebar = func(s *pagebuilder.PageBuilder) wire.Node {
			items := []wire.Node{s.Logo(), s.NavMenu()}
			if c.SidebarItems != nil {
				items = c.SidebarItems(s, items)
			}

			return s.Stack(items...)
		}
	}
	out := map[string]any{"footer": nil}
	areas := map[string]func(*pagebuilder.PageBuilder) wire.Node{"header": header, "sidebar": sidebar}
	if c.Footer != nil {
		areas["footer"] = c.Footer
	}
	for name, area := range areas {
		node := area(s)
		if node == nil {
			out[name] = nil

			continue
		}
		tree, err := wire.Materialize(ctx, node)
		if err != nil {
			return nil, err
		}
		if action := serverAction(tree); action != "" {
			return nil, &request.HTTPError{Status: http.StatusInternalServerError, Message: "panel: chrome." + name + ": server action \"" + action + "\" cannot resolve outside a page; use URL or Custom"}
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
