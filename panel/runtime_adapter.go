package panel

import formsview "go.feluqa.numerimondes.com/panel/dsl/forms"
import (
	context "context"
	authpkg "go.feluqa.numerimondes.com/auth"
	data "go.feluqa.numerimondes.com/data"
	forms "go.feluqa.numerimondes.com/forms"
	mcppkg "go.feluqa.numerimondes.com/mcp"
	media "go.feluqa.numerimondes.com/media"
	uploads "go.feluqa.numerimondes.com/media/uploads"
	notifications "go.feluqa.numerimondes.com/notifications"
	"go.feluqa.numerimondes.com/panel/internal/delivery"
	pagebuilder "go.feluqa.numerimondes.com/panel/page"
	web "go.laravel.com/web"
	time "time"
)

type runtimeHost struct{ panel *Panel }

func (p *Panel) server() *delivery.Server { return &delivery.Server{Services: runtimeHost{panel: p}} }

func (h runtimeHost) AppearanceFor(r *web.Request) pagebuilder.Appearance {
	return h.panel.appearanceFor(r)
}

func (h runtimeHost) Gate(r *web.Request, path string) *web.Response {
	return h.panel.gate(r, path)
}

func (h runtimeHost) HostRules() map[string]forms.HostRule { return h.panel.hostRules() }

func (h runtimeHost) MediaIngestor() media.Ingestor { return h.panel.mediaIngestor() }

func (h runtimeHost) NavigationFor(r *web.Request) string {
	return h.panel.navigationFor(r)
}

func (h runtimeHost) PageURL(pagePath string) string { return h.panel.pageURL(pagePath) }

func (h runtimeHost) RuntimeTimezone(ctx context.Context) *time.Location {
	return Timezone(ctx)
}

func (h runtimeHost) URL(page string, params ...any) (string, error) {
	return h.panel.URL(page, params...)
}

func (h runtimeHost) Abilities() map[string]func(user any, args ...any) bool {
	return h.panel.Abilities
}

func (h runtimeHost) AllowGuests() bool { return h.panel.AllowGuests }

func (h runtimeHost) AuthConfig() *authpkg.Config { return h.panel.authConfig }

func (h runtimeHost) AuthPage() *pagebuilder.AuthPageLayout { return h.panel.AuthPage }

func (h runtimeHost) Brand() string { return h.panel.Brand }

func (h runtimeHost) BrandLogo() string { return h.panel.BrandLogo }

func (h runtimeHost) BrandLogoHeight() string { return h.panel.BrandLogoHeight }

func (h runtimeHost) Can() func(user any, ability string, args ...any) bool { return h.panel.Can }

func (h runtimeHost) Chrome() *pagebuilder.Chrome { return h.panel.Chrome }

func (h runtimeHost) CommandPalette() pagebuilder.Palette { return h.panel.CommandPalette }

func (h runtimeHost) ContentLocales() []string { return h.panel.ContentLocales }

func (h runtimeHost) ContentLocalesFor() func(r *web.Request) (locales []string, defaultLocale string, err error) {
	return h.panel.ContentLocalesFor
}

func (h runtimeHost) DarkModeBrandLogo() string { return h.panel.DarkModeBrandLogo }

func (h runtimeHost) DefaultContentLocale() string { return h.panel.DefaultContentLocale }

func (h runtimeHost) DisableBreadcrumbs() bool { return h.panel.DisableBreadcrumbs }

func (h runtimeHost) DisableTrim() bool { return h.panel.DisableTrim }

func (h runtimeHost) DisableUnsavedGuard() bool { return h.panel.DisableUnsavedGuard }

func (h runtimeHost) Driver() data.QueryDriver { return h.panel.Driver }

func (h runtimeHost) Environment() string { return h.panel.Environment }

func (h runtimeHost) EnvironmentIndicator() func(r *web.Request, environment string) *pagebuilder.EnvironmentBadge {
	return h.panel.EnvironmentIndicator
}

func (h runtimeHost) Favicon() string { return h.panel.Favicon }

func (h runtimeHost) Fields() map[string]func(name string) formsview.Field {
	return h.panel.Fields
}

func (h runtimeHost) Home() string { return h.panel.Home }

func (h runtimeHost) ID() string { return h.panel.ID }

func (h runtimeHost) Locale() string { return h.panel.Locale }

func (h runtimeHost) Locales() []string { return h.panel.Locales }

func (h runtimeHost) Logout() func(r *web.Request) error { return h.panel.Logout }

func (h runtimeHost) Media() *media.Config { return h.panel.Media }

func (h runtimeHost) Messages() map[string]map[string]string { return h.panel.Messages }

func (h runtimeHost) NavigationGroups() []pagebuilder.NavGroup { return h.panel.NavigationGroups }

func (h runtimeHost) NavigationItems() []pagebuilder.NavLink { return h.panel.NavigationItems }

func (h runtimeHost) Notifications() *notifications.Config { return h.panel.Notifications }

func (h runtimeHost) OnLocaleChange() func(r *web.Request, user any, locale string) error {
	return h.panel.OnLocaleChange
}

func (h runtimeHost) Pages() []*pagebuilder.Page { return h.panel.Pages }

func (h runtimeHost) Prefix() string { return h.panel.Prefix }

func (h runtimeHost) Strings() map[string]map[string]string { return h.panel.Strings }

func (h runtimeHost) TrimExcept() []string { return h.panel.TrimExcept }

func (h runtimeHost) Uploads() uploads.Config { return h.panel.Uploads }

func (h runtimeHost) User() func(r *web.Request) any { return h.panel.User }

func (h runtimeHost) UserLocale() func(user any) string { return h.panel.UserLocale }

func (h runtimeHost) UserMenuItems() []pagebuilder.NavLink { return h.panel.UserMenuItems }

func (h runtimeHost) ValidationMessages() map[string]map[string]string {
	return h.panel.ValidationMessages
}

// MCPTools binds the panel runtime to the MCP protocol.
func (p *Panel) MCPTools() mcppkg.Tools { return p.server().MCPTools() }
