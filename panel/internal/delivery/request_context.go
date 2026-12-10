package delivery

import (
	"fmt"

	"go.feluqa.numerimondes.com/panel/internal/sessionroutes"

	"go.feluqa.numerimondes.com/panel/request"

	"go.laravel.com/web"

	"slices"
)

// requestCtx is the request's panel context: user, locale, gate, timezone.
func (p *Server) requestCtx(r *web.Request) (*request.Ctx, error) {
	return p.buildCtx(r, p.contentLocales)
}

// buildCtx is requestCtx with its content locales read by locales.
func (p *Server) buildCtx(r *web.Request, locales func(*web.Request) ([]string, string, error)) (*request.Ctx, error) {
	ctx := request.NewCtx(r.Context())
	ctx.LookupField = func(kind, name string) any {
		if factory := p.Services.Fields()[kind]; factory != nil {
			return factory(name)
		}
		return nil
	}
	ctx.ResolveURL = p.Services.URL
	ctx.HostRules = p.Services.HostRules
	ctx.User = p.User(r)
	ctx.Locale = p.CurrentLocale(r, ctx.User)
	ctx.Messages = p.Services.Messages()[ctx.Locale]
	ctx.ValidationMessages = p.Services.ValidationMessages()[ctx.Locale]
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
	ctx.Timezone = p.Services.RuntimeTimezone(r.Context())
	ctx.UnsavedGuard = !p.Services.DisableUnsavedGuard()
	user := ctx.User
	switch {
	case p.Services.Can() != nil:
		ctx.Can = func(ability string, args ...any) bool { return p.Services.Can()(user, ability, args...) }
	case p.Services.Abilities() != nil:
		ctx.Can = func(ability string, args ...any) bool {
			check := p.Services.Abilities()[ability]

			return check != nil && check(user, args...)
		}
	}

	return ctx, nil
}

// contentLocales are ContentLocalesFor's answer (a default outside it falls
// to the first), or the static ones, as before, when it is unset or gives
// none.
func (p *Server) contentLocales(r *web.Request) ([]string, string, error) {
	if p.Services.ContentLocalesFor() != nil {
		locales, def, err := p.Services.ContentLocalesFor()(r)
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
func (p *Server) staticContentLocales(*web.Request) ([]string, string, error) {
	def := p.Services.DefaultContentLocale()
	if def == "" && len(p.Services.ContentLocales()) > 0 {
		def = p.Services.ContentLocales()[0]
	}

	return p.Services.ContentLocales(), def, nil
}

// StringsFor is the host dictionary of locale (Panel.Strings), else the one of
// the panel's default Locale; nil when neither has one.
func (p *Server) StringsFor(locale string) map[string]string {
	if strings, ok := p.Services.Strings()[locale]; ok {
		return strings
	}

	if p.Services.Locale() != "" {
		return p.Services.Strings()[p.Services.Locale()]
	}

	return p.Services.Strings()[p.uiLocales()[0]]
}

func (p *Server) uiLocales() []string {
	if len(p.Services.Locales()) == 0 {
		return []string{"en"}
	}

	return p.Services.Locales()
}

// currentLocale is the user's saved locale, then the session's pick, then the default.
func (p *Server) CurrentLocale(r *web.Request, user any) string {
	available := p.uiLocales()
	if user != nil && p.Services.UserLocale() != nil {
		if saved := p.Services.UserLocale()(user); slices.Contains(available, saved) {
			return saved
		}
	}
	if r.HasSession() {
		if stored, ok := sessionroutes.Locale(r); ok && slices.Contains(available, stored) {
			return stored
		}
	}
	if p.Services.Locale() != "" {
		return p.Services.Locale()
	}

	return available[0]
}

// clientMessages are the bundled strings of the locale under the host's own.
func (p *Server) clientMessages(locale string) map[string]string {
	out := request.BundledMessages(locale)
	for k, v := range p.Services.Messages()[locale] {
		out[k] = v
	}

	return out
}
