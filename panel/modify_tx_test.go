package admin_test

import (
	"errors"
	"path/filepath"
	"testing"

	"go.feluqa.numerimondes.com/panels/admin"
	"go.feluqa.numerimondes.com/panels/admin/admintest"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/laraveltest"
)

// A host hook that fails after the package saved rolls the package's write back.
func TestAFailingAfterSubmitRollsBackTheFormsSave(t *testing.T) {
	panel := &admin.Panel{Prefix: "/admin", AllowGuests: true, Pages: []*admin.Page{{
		Path: "post", Name: "post",
		View: func(s *admin.S, _ *admin.PageCtx) (admin.Node, error) {
			return s.Form("post", s.Text("title")).OnSubmit(func(actx *admin.ActionCtx, in map[string]any) (admin.Outcome, error) {
				return admin.NewEffects(), db.Table("posts").Insert(actx, db.Values{"title": in["title"]})
			}), nil
		},
	}}}
	panel.Modify("post", func(p *admin.Page) {
		p.EditView(func(_ *admin.S, _ *admin.PageCtx, v *admin.View) error {
			v.Form("post").AfterSubmit(func(*admin.ActionCtx, map[string]any) error { return errors.New("crm is down") })

			return nil
		})
	})
	options := laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{admin.New(panel)},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(inertia.Middleware{})
		},
	}
	client := laraveltest.New(t, options, laraveltest.Env(map[string]string{
		"SESSION_DRIVER": "memory", "INERTIA_SSR": "false",
		"DATABASE_URL": "sqlite://" + filepath.Join(t.TempDir(), "app.sqlite"),
	}))
	if _, err := db.Exec(client.Context(), "create table posts (title text)"); err != nil {
		t.Fatal(err)
	}

	admintest.New(t, client.Client, "/admin").Page("post").Form("post").Fill(admintest.Bag{"title": "Hi"}).Submit().AssertStatus(500)
	client.AssertDatabaseCount("posts", 0)
}

// A save that cannot open its transaction does not run outside one: the
// package's handler and the host's hook would no longer roll back together.
func TestASaveThatCannotBeginItsTransactionDoesNotRun(t *testing.T) {
	ran := false
	panel := &admin.Panel{Prefix: "/admin", AllowGuests: true, Pages: []*admin.Page{{
		Path: "post", Name: "post",
		View: func(s *admin.S, _ *admin.PageCtx) (admin.Node, error) {
			return s.Form("post", s.Text("title")).OnSubmit(func(*admin.ActionCtx, map[string]any) (admin.Outcome, error) {
				ran = true

				return admin.NewEffects(), nil
			}), nil
		},
	}}}
	panel.Modify("post", func(p *admin.Page) {
		p.EditView(func(_ *admin.S, _ *admin.PageCtx, v *admin.View) error {
			v.Form("post").AfterSubmit(func(*admin.ActionCtx, map[string]any) error { return nil })

			return nil
		})
	})
	client := laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{admin.New(panel)},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(inertia.Middleware{})
		},
	}, laraveltest.Env(map[string]string{
		"SESSION_DRIVER": "memory", "INERTIA_SSR": "false",
		"DATABASE_URL": "sqlite://" + filepath.Join(t.TempDir(), "app.sqlite"),
	}))
	page := admintest.New(t, client.Client, "/admin").Page("post")
	if err := db.From(client.Context()).Close(); err != nil {
		t.Fatal(err)
	}

	page.Form("post").Fill(admintest.Bag{"title": "Hi"}).Submit().AssertStatus(500)
	if ran {
		t.Fatal("the form's save ran outside a transaction")
	}
}
