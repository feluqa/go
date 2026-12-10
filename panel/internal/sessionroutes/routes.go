package sessionroutes

import (
	"net/http"
	"slices"
	"strings"

	formspkg "go.feluqa.numerimondes.com/forms"
	"go.feluqa.numerimondes.com/panel/internal/httpkit"
	"go.laravel.com/auth"
	"go.laravel.com/web"
)

const sessionLocale = "feluqa.locale"

// Locale reads the request's session locale.
func Locale(r *web.Request) (string, bool) {
	if !r.HasSession() {
		return "", false
	}
	locale, ok := r.Session().Get(sessionLocale).(string)
	return locale, ok
}

// Handler connects session routes to the panel's logout and locale hooks.
type Handler struct {
	Logout         func(*web.Request) error
	LogoutURL      func() string
	AuthEnabled    bool
	ReadInput      func(*web.Request) map[string]any
	Locales        func() []string
	User           func(*web.Request) any
	OnLocaleChange func(*web.Request, any, string) error
}

// Serve handles logout and UI locale changes.
func (h Handler) Serve(r *web.Request, path string) *web.Response {
	if r.Method != http.MethodPost {
		return nil
	}
	switch path {
	case "logout":
		if h.Logout != nil {
			if err := h.Logout(r); err != nil {
				return web.Fail(err)
			}
		} else if h.AuthEnabled {
			if err := auth.Logout(r); err != nil {
				return web.Fail(err)
			}
		}

		return httpkit.RedirectVisit(h.LogoutURL())
	case "locale":
		return h.switchLocale(r)
	}

	return nil
}

func (h Handler) switchLocale(r *web.Request) *web.Response {
	locale, _ := h.ReadInput(r)["locale"].(string)
	back := httpkit.BackTo(r, strings.TrimSuffix(r.URL.Path, "/locale"))
	if !slices.Contains(h.Locales(), locale) {
		httpkit.FlashErrors(r, formspkg.ValidationErrors{"locale": {"The selected locale is invalid."}})

		return back
	}
	if user := h.User(r); user != nil && h.OnLocaleChange != nil {
		if err := h.OnLocaleChange(r, user, locale); err != nil {
			return web.Fail(err)
		}
	}
	if r.HasSession() {
		r.Session().Put(sessionLocale, locale)
	}

	return back
}
