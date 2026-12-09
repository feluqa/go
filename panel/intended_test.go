package panel_test

import (
	"testing"

	authpkg "go.feluqa.numerimondes.com/auth"
	panelpkg "go.feluqa.numerimondes.com/panel"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// A guest sent from a page to the sign-in comes back to that page: the panel
// saves the intended URL, the host's sign-in redirects with
// auth.RedirectIntended.
func TestAGuestReturnsToThePageTheyOpened(t *testing.T) {
	panel := postsPanel()
	panel.AllowGuests = false
	panel.Auth(authpkg.New())
	panel.User = func(*web.Request) any { return nil }
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{panelpkg.New(panel)},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(inertia.Middleware{})
		},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/signed-in", func(*web.Request) *web.Response { return auth.RedirectIntended("/panel") })
		}},
	}, laraveltest.Env(map[string]string{"SESSION_DRIVER": "memory", "INERTIA_SSR": "false"})).WithoutRedirects()

	client.Get("/panel/posts/7/edit").AssertRedirect("/panel/login")
	client.Get("/signed-in").AssertRedirectContains("/panel/posts/7/edit")

	client.GetJSON("/panel/posts/data/posts").AssertUnauthorized()
	client.Get("/signed-in").AssertRedirect("/panel")
}
