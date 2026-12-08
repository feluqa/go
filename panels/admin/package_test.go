package admin_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"go.feluqa.numerimondes.com/panels/admin"
	"go.feluqa.numerimondes.com/panels/admin/admintest"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/laraveltest"
	"go.laravel.com/urls"
	"go.laravel.com/web"
	"go.laravel.com/webtest"
)

// install builds an application with the given panels, as bootstrap/app.go does.
func install(t *testing.T, panels ...*admin.Panel) *laraveltest.Client {
	t.Helper()

	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{admin.New(panels...)},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(inertia.Middleware{})
		},
	}, laraveltest.Env(map[string]string{"SESSION_DRIVER": "memory", "INERTIA_SSR": "false"}))
}

func startErr(panels ...*admin.Panel) error {
	_, err := laravel.New(laravel.Options{
		Config:   laraveltest.Config(),
		Env:      config.NewEnv(nil),
		Packages: []laravel.Package{admin.New(panels...)},
	})

	return err
}

func view(text string) func(*admin.S, *admin.PageCtx) (admin.Node, error) {
	return func(s *admin.S, _ *admin.PageCtx) (admin.Node, error) { return s.DisplayText(text), nil }
}

func postsPanel(middleware ...web.Middleware) *admin.Panel {
	return &admin.Panel{
		Prefix:      "/admin",
		AllowGuests: true,
		Pages: []*admin.Page{
			{Path: "posts", Title: "Posts", View: func(s *admin.S, _ *admin.PageCtx) (admin.Node, error) {
				return s.Chart("posts", "bar").Query(func(*admin.Ctx, map[string]any) ([]map[string]any, error) {
					return []map[string]any{{"day": "mon", "posts": 1}}, nil
				}), nil
			}, Middleware: middleware},
			{Path: "posts/{post}/edit", Title: "Edit", View: func(s *admin.S, ctx *admin.PageCtx) (admin.Node, error) {
				return s.DisplayText("post " + ctx.Params["post"] + " back " + ctx.URL("posts")), nil
			}},
			{Path: "", Title: "Home", View: view("home")},
		},
	}
}

type stamp struct{ name string }

func (m stamp) Handle(r *web.Request, next web.Next) *web.Response {
	return next(r).WithHeader("X-Stamp", m.name)
}

func TestPagesAreNamedRoutes(t *testing.T) {
	client := install(t, postsPanel())

	if got, err := urls.Route(client.Context(), "admin.posts.edit", "post", 7); err != nil || !strings.HasSuffix(got, "/admin/posts/7/edit") {
		t.Errorf("urls.Route = %q, %v", got, err)
	}
	if got, err := urls.Route(client.Context(), "admin.home"); err != nil || !strings.HasSuffix(got, "/admin") {
		t.Errorf("urls.Route home = %q, %v", got, err)
	}
	inertiaGet(client, "/admin/posts/7/edit").AssertOK().AssertSee("post 7 back /admin/posts")
}

func TestPageMiddlewareWrapsThePageAndItsEndpoints(t *testing.T) {
	client := install(t, postsPanel(stamp{"posts"}))

	inertiaGet(client, "/admin/posts").AssertOK().AssertHeader("X-Stamp", "posts")
	client.GetJSON("/admin/posts/data/posts").AssertOK().AssertHeader("X-Stamp", "posts")
	inertiaGet(client, "/admin/posts/1/edit").AssertOK().AssertHeaderMissing("X-Stamp")
}

func TestPanelMiddlewareWrapsEveryRoute(t *testing.T) {
	panel := postsPanel()
	panel.Middleware = []web.Middleware{stamp{"panel"}}
	client := install(t, panel)

	inertiaGet(client, "/admin").AssertOK().AssertHeader("X-Stamp", "panel")
	client.GetJSON("/admin/posts/data/posts").AssertOK().AssertHeader("X-Stamp", "panel")
	client.GetJSON("/admin/nowhere").AssertNotFound().AssertHeader("X-Stamp", "panel")
}

func TestTwoPanelsServeSideBySide(t *testing.T) {
	staff := &admin.Panel{ID: "staff", Prefix: "/staff", AllowGuests: true, Pages: []*admin.Page{{Path: "posts", View: view("staff posts")}}}
	client := install(t, postsPanel(), staff)

	inertiaGet(client, "/staff/posts").AssertOK().AssertSee("staff posts")
	inertiaGet(client, "/admin/posts/3/edit").AssertOK().AssertSee("post 3")
	if got, _ := urls.Route(client.Context(), "staff.posts"); !strings.HasSuffix(got, "/staff/posts") {
		t.Errorf("staff.posts = %q", got)
	}
}

func TestBrokenPanelsStopTheApplication(t *testing.T) {
	page := func(path string) *admin.Page { return &admin.Page{Path: path, View: view(path)} }
	cases := map[string]struct {
		panels []*admin.Panel
		want   string
	}{
		"same ID": {[]*admin.Panel{
			{Prefix: "/a", Pages: []*admin.Page{page("x")}},
			{Prefix: "/b", Pages: []*admin.Page{page("x")}},
		}, `two panels have the ID "admin"`},
		"same prefix": {[]*admin.Panel{
			{ID: "a", Prefix: "/admin", Pages: []*admin.Page{page("x")}},
			{ID: "b", Prefix: "/admin/", Pages: []*admin.Page{page("x")}},
		}, `both under the prefix "/admin"`},
		"overlapping pages": {[]*admin.Panel{
			{Prefix: "/admin", Pages: []*admin.Page{page("posts/{post}/edit"), page("{section}/new/edit")}},
		}, "match the same URLs"},
		"equal pages": {[]*admin.Panel{
			{Prefix: "/admin", Pages: []*admin.Page{page("posts/{post}"), page("posts/{id}")}},
		}, "match the same URLs"},
		"same route name": {[]*admin.Panel{
			{Prefix: "/admin", Pages: []*admin.Page{page("posts/{post}/edit"), page("posts/edit")}},
		}, `route name "admin.posts.edit"`},
		"bad param": {[]*admin.Panel{
			{Prefix: "/admin", Pages: []*admin.Page{page("posts/{post}x")}},
		}, "must be a whole segment"},
		"no panels": {nil, "at least one panel"},
		"unknown home": {[]*admin.Panel{
			{Prefix: "/admin", Home: "dashbord", Pages: []*admin.Page{page("dashboard")}},
		}, `Panel.Home "dashbord" names no page`},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			err := startErr(c.panels...)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %v, want an error containing %q", err, c.want)
			}
		})
	}
}

func TestAMoreSpecificPageWins(t *testing.T) {
	client := install(t, &admin.Panel{Prefix: "/admin", AllowGuests: true, Pages: []*admin.Page{
		{Path: "posts/{post}", View: view("show")},
		{Path: "posts/new", View: view("new")},
	}})

	inertiaGet(client, "/admin/posts/new").AssertOK().AssertSee("new")
	inertiaGet(client, "/admin/posts/5").AssertOK().AssertSee("show")
}

// inertiaGet visits a page as the client does after its first load: JSON back.
// It sends the version the panel answers with, as the loaded bundle does.
func inertiaGet(client *laraveltest.Client, path string) *webtest.Response {
	res := client.WithHeader("X-Inertia", "true").Get(path)
	if version := res.Header.Get("X-Inertia-Version"); res.Status == http.StatusConflict && version != "" {
		res = client.WithHeader("X-Inertia", "true").WithHeader("X-Inertia-Version", version).Get(path)
	}

	return res
}

func TestPanelURLFillsParams(t *testing.T) {
	panel := postsPanel()
	for _, c := range []struct {
		name   string
		params []any
		want   string
	}{
		{"posts", nil, "/admin/posts"},
		{"posts.edit", []any{7}, "/admin/posts/7/edit"},
		{"posts.edit", []any{map[string]any{"post": "a b"}}, "/admin/posts/a%20b/edit"},
		{"home", nil, "/admin"},
	} {
		if got, err := panel.URL(c.name, c.params...); err != nil || got != c.want {
			t.Errorf("URL(%q, %v) = %q, %v; want %q", c.name, c.params, got, err, c.want)
		}
	}
	for _, bad := range [][]any{{"nope"}, {"posts.edit"}, {"posts.edit", 1, 2}} {
		if _, err := panel.URL(bad[0].(string), bad[1:]...); err == nil {
			t.Errorf("URL%v: want an error", bad)
		}
	}
}

func TestAbilitiesAndFieldKindsBelongToThePanel(t *testing.T) {
	page := &admin.Page{Path: "posts", View: func(s *admin.S, _ *admin.PageCtx) (admin.Node, error) {
		return s.Stack(
			s.Form("post", s.Field("rating", "score")),
			s.Action("publish").URL("/p").Authorize("publish"),
			s.Action("purge").URL("/q").Authorize("purge"),
		), nil
	}}
	panel := &admin.Panel{Prefix: "/admin", AllowGuests: true, Pages: []*admin.Page{page},
		Abilities: admin.Abilities{"publish": func(any, ...any) bool { return true }},
		Fields:    map[string]func(string) admin.Field{"rating": func(name string) admin.Field { return admin.NewCustomField("rating", name) }},
	}
	other := &admin.Panel{ID: "other", Prefix: "/other", AllowGuests: true, Pages: []*admin.Page{page}}
	client := install(t, panel, other)

	res := inertiaGet(client, "/admin/posts").AssertOK().AssertSee(`"kind":"rating"`).AssertSee(`"publish"`)
	if strings.Contains(res.Body, `"purge"`) {
		t.Error("an ability the panel does not define must deny")
	}
	// The other panel declares neither: the kind is unknown there, and the page fails.
	inertiaGet(client, "/other/posts").AssertServerError()
}

// recorder keeps a test's reported errors instead of failing it.
type recorder struct {
	testing.TB
	errors []string
}

func (r *recorder) Errorf(format string, args ...any) {
	r.errors = append(r.errors, fmt.Sprintf(format, args...))
}

func TestCheckPagesReportsEveryBrokenPage(t *testing.T) {
	panel := &admin.Panel{Prefix: "/admin", AllowGuests: true, Pages: []*admin.Page{
		{Path: "fine", View: view("fine")},
		{Path: "broken", View: func(s *admin.S, _ *admin.PageCtx) (admin.Node, error) {
			return s.Stack(s.Action("orphan")), nil
		}},
		{Path: "posts/{post}", View: view("post")},
		{Path: "posts/{post}/edit", View: view("edit")},
	}}
	rec := &recorder{TB: t}
	admintest.New(rec, install(t, panel).Client, "/admin").CheckPages(panel, map[string]admintest.Params{
		"posts/{post}/edit": {"post": 1},
		"gone":              {},
	})

	joined := strings.Join(rec.errors, "\n")
	for _, want := range []string{"page [broken]: answered 500", "page [posts/{post}]: needs params {post}", "params for [gone]"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in:\n%s", want, joined)
		}
	}
	if len(rec.errors) != 3 {
		t.Errorf("want 3 failures, got:\n%s", joined)
	}
}
