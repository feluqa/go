package delivery

import formsview "go.feluqa.numerimondes.com/panel/dsl/forms"
import (
	context "context"
	authpkg "go.feluqa.numerimondes.com/auth"
	data "go.feluqa.numerimondes.com/data"
	forms "go.feluqa.numerimondes.com/forms"
	media "go.feluqa.numerimondes.com/media"
	uploads "go.feluqa.numerimondes.com/media/uploads"
	notifications "go.feluqa.numerimondes.com/notifications"
	pagebuilder "go.feluqa.numerimondes.com/panel/page"
	web "go.laravel.com/web"
	time "time"
)

type runtimeServices interface {
	AppearanceFor(r *web.Request) pagebuilder.Appearance
	Gate(r *web.Request, path string) *web.Response
	HostRules() map[string]forms.HostRule
	MediaIngestor() media.Ingestor
	NavigationFor(r *web.Request) string
	PageURL(pagePath string) string
	RuntimeTimezone(ctx context.Context) *time.Location
	URL(page string, params ...any) (string, error)
	Abilities() map[string]func(user any, args ...any) bool
	AllowGuests() bool
	AuthConfig() *authpkg.Config
	AuthPage() *pagebuilder.AuthPageLayout
	Brand() string
	BrandLogo() string
	BrandLogoHeight() string
	Can() func(user any, ability string, args ...any) bool
	Chrome() *pagebuilder.Chrome
	CommandPalette() pagebuilder.Palette
	ContentLocales() []string
	ContentLocalesFor() func(r *web.Request) (locales []string, defaultLocale string, err error)
	DarkModeBrandLogo() string
	DefaultContentLocale() string
	DisableBreadcrumbs() bool
	DisableTrim() bool
	DisableUnsavedGuard() bool
	Driver() data.QueryDriver
	Environment() string
	EnvironmentIndicator() func(r *web.Request, environment string) *pagebuilder.EnvironmentBadge
	Favicon() string
	Fields() map[string]func(name string) formsview.Field
	Home() string
	ID() string
	Locale() string
	Locales() []string
	Logout() func(r *web.Request) error
	Media() *media.Config
	Messages() map[string]map[string]string
	NavigationGroups() []pagebuilder.NavGroup
	NavigationItems() []pagebuilder.NavLink
	Notifications() *notifications.Config
	OnLocaleChange() func(r *web.Request, user any, locale string) error
	Pages() []*pagebuilder.Page
	Prefix() string
	Strings() map[string]map[string]string
	TrimExcept() []string
	Uploads() uploads.Config
	User() func(r *web.Request) any
	UserLocale() func(user any) string
	UserMenuItems() []pagebuilder.NavLink
	ValidationMessages() map[string]map[string]string
}

type Server struct{ Services runtimeServices }
