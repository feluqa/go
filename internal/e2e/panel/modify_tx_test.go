package panel_test

import actionview "go.feluqa.numerimondes.com/panel/dsl/actions"
import pagebuilder "go.feluqa.numerimondes.com/panel/page"
import "go.feluqa.numerimondes.com/panel/dsl/wire"
import (
	"errors"
	actionspkg "go.feluqa.numerimondes.com/actions"
	"path/filepath"
	"testing"

	panelpkg "go.feluqa.numerimondes.com/panel"
	testkit "go.feluqa.numerimondes.com/testkit"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/laraveltest"
)

// A host hook that fails after the package saved rolls the package's write back.
func TestAFailingAfterSubmitRollsBackTheFormsSave(t *testing.T) {
	panel := &panelpkg.Panel{Prefix: "/panel", AllowGuests: true, Pages: []*pagebuilder.Page{{
		Path: "post", Name: "post",
		View: func(s *pagebuilder.PageBuilder, _ *pagebuilder.PageCtx) (wire.Node, error) {
			return s.Form("post", s.Text("title")).OnSubmit(func(actx *actionview.ActionCtx, in map[string]any) (actionspkg.Outcome, error) {
				return actionspkg.NewEffects(), db.Table("posts").Insert(actx, db.Values{"title": in["title"]})
			}), nil
		},
	}}}
	panel.Modify("post", func(p *pagebuilder.Page) {
		p.EditView(func(_ *pagebuilder.PageBuilder, _ *pagebuilder.PageCtx, v *pagebuilder.View) error {
			v.Form("post").AfterSubmit(func(*actionview.ActionCtx, map[string]any) error { return errors.New("crm is down") })

			return nil
		})
	})
	options := laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{panelpkg.New(panel)},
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

	testkit.New(t, client.Client, "/panel").Page("post").Form("post").Fill(testkit.Bag{"title": "Hi"}).Submit().AssertStatus(500)
	client.AssertDatabaseCount("posts", 0)
}

// A save that cannot open its transaction does not run outside one: the
// package's handler and the host's hook would fail to roll back together.
func TestASaveThatCannotBeginItsTransactionDoesNotRun(t *testing.T) {
	ran := false
	panel := &panelpkg.Panel{Prefix: "/panel", AllowGuests: true, Pages: []*pagebuilder.Page{{
		Path: "post", Name: "post",
		View: func(s *pagebuilder.PageBuilder, _ *pagebuilder.PageCtx) (wire.Node, error) {
			return s.Form("post", s.Text("title")).OnSubmit(func(*actionview.ActionCtx, map[string]any) (actionspkg.Outcome, error) {
				ran = true

				return actionspkg.NewEffects(), nil
			}), nil
		},
	}}}
	panel.Modify("post", func(p *pagebuilder.Page) {
		p.EditView(func(_ *pagebuilder.PageBuilder, _ *pagebuilder.PageCtx, v *pagebuilder.View) error {
			v.Form("post").AfterSubmit(func(*actionview.ActionCtx, map[string]any) error { return nil })

			return nil
		})
	})
	client := laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{panelpkg.New(panel)},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(inertia.Middleware{})
		},
	}, laraveltest.Env(map[string]string{
		"SESSION_DRIVER": "memory", "INERTIA_SSR": "false",
		"DATABASE_URL": "sqlite://" + filepath.Join(t.TempDir(), "app.sqlite"),
	}))
	page := testkit.New(t, client.Client, "/panel").Page("post")
	if err := db.From(client.Context()).Close(); err != nil {
		t.Fatal(err)
	}

	page.Form("post").Fill(testkit.Bag{"title": "Hi"}).Submit().AssertStatus(500)
	if ran {
		t.Fatal("the form's save ran outside a transaction")
	}
}
