package panel_test

import actionview "go.feluqa.numerimondes.com/panel/dsl/actions"
import "go.feluqa.numerimondes.com/panel/request"
import pagebuilder "go.feluqa.numerimondes.com/panel/page"
import "go.feluqa.numerimondes.com/panel/dsl/wire"
import (
	"fmt"
	actionspkg "go.feluqa.numerimondes.com/actions"
	formspkg "go.feluqa.numerimondes.com/forms"
	"net/http"
	"strings"
	"testing"

	panelpkg "go.feluqa.numerimondes.com/panel"
	testkit "go.feluqa.numerimondes.com/testkit"
)

// blog is a package with a post page whose sections carry keys.
type blog struct{}

func (blog) ExtendPanel(p *panelpkg.Panel) error {
	p.Pages = append(p.Pages, &pagebuilder.Page{
		Path: "blog/posts/{post}/edit", Name: "blog.posts.edit", Title: "Post",
		View: func(s *pagebuilder.PageBuilder, ctx *pagebuilder.PageCtx) (wire.Node, error) {
			sections := []wire.Node{
				s.Section(s.DisplayText("main of " + ctx.Params["post"])).Title("Main").Key("main"),
				s.Section(s.DisplayText("seo")).Title("SEO").Key("seo"),
			}
			if ctx.Params["post"] == "noted" {
				sections = append(sections, s.Section(s.DisplayText("note")).Key("note"))
			}

			return s.Stack(append(sections,
				s.Form("post", s.Text("title"), s.Text("slug")).OnSubmit(func(*actionview.ActionCtx, map[string]any) (actionspkg.Outcome, error) {
					return actionspkg.NewEffects().Notify("saved"), nil
				}),
				s.Tabs(s.Tab("Body").Name("body").Children(s.DisplayText("body text"))).Name("tabs"),
			)...), nil
		},
		HeaderActions: func(s *pagebuilder.PageBuilder, _ *pagebuilder.PageCtx) []wire.Node {
			return []wire.Node{s.Action("archive").Label("Archive").Handle(func(*actionview.ActionCtx) (actionspkg.Outcome, error) {
				return actionspkg.NewEffects().Notify("archived"), nil
			})}
		},
	})

	return nil
}

// stats is a package that adds to the blog's page, listed before the blog.
type stats struct{}

func (stats) ExtendPanel(p *panelpkg.Panel) error {
	p.Modify("blog.posts.edit", func(page *pagebuilder.Page) {
		page.EditView(func(s *pagebuilder.PageBuilder, _ *pagebuilder.PageCtx, v *pagebuilder.View) error {
			v.Section("seo").After(s.Section(s.DisplayText("views: 42")).Key("stats"))

			return nil
		})
	})

	return nil
}

func blogPanel(packages ...panelpkg.Package) *panelpkg.Panel {
	return &panelpkg.Panel{Prefix: "/panel", AllowGuests: true, Packages: append(packages, blog{})}
}

func blogPage(t *testing.T, panel *panelpkg.Panel, post string) *testkit.Page {
	t.Helper()

	return testkit.New(t, install(t, panel).Client, "/panel").Page("blog/posts/{post}/edit", testkit.Params{"post": post})
}

func edit(panel *panelpkg.Panel, fn pagebuilder.ViewEdit) {
	panel.Modify("blog.posts.edit", func(p *pagebuilder.Page) { p.EditView(fn) })
}

func TestAHostInsertsBesideAKeyedSection(t *testing.T) {
	panel := blogPanel()
	edit(panel, func(s *pagebuilder.PageBuilder, ctx *pagebuilder.PageCtx, v *pagebuilder.View) error {
		v.Section("seo").After(s.Section(s.DisplayText("telegram for " + ctx.Params["post"])).Key("telegram"))
		v.Section("main").Before(s.DisplayText("first"))

		return nil
	})
	page := blogPage(t, panel, "7").AssertOK()

	body := page.Response().Body
	order := []string{"first", "main of 7", "seo", "telegram for 7", "body text"}
	for i := 1; i < len(order); i++ {
		if strings.Index(body, order[i-1]) > strings.Index(body, order[i]) || !strings.Contains(body, order[i]) {
			t.Fatalf("%q is not before %q in %s", order[i-1], order[i], body)
		}
	}
}

func TestThePackagesEditsRunBeforeTheHostsWhateverTheOrder(t *testing.T) {
	panel := blogPanel(stats{})
	edit(panel, func(s *pagebuilder.PageBuilder, _ *pagebuilder.PageCtx, v *pagebuilder.View) error {
		v.Node("stats").After(s.DisplayText("host after stats"))

		return nil
	})
	body := blogPage(t, panel, "1").AssertOK().Response().Body

	if strings.Index(body, "views: 42") > strings.Index(body, "host after stats") || !strings.Contains(body, "host after stats") {
		t.Fatalf("the host's edit did not see the package's: %s", body)
	}
}

func TestModifyingAPageNoOneHasStopsTheStart(t *testing.T) {
	panel := blogPanel()
	panel.Modify("blog.post.edit", func(*pagebuilder.Page) {})

	err := startErr(panel)
	if err == nil || !strings.Contains(err.Error(), `Modify("blog.post.edit"): no page has that name; pages: blog.posts.edit`) {
		t.Fatalf("start error = %v", err)
	}
}

func TestModifyChangesThePagesFields(t *testing.T) {
	panel := blogPanel()
	panel.Modify("blog.posts.edit", func(p *pagebuilder.Page) { p.Title = "Article" })

	blogPage(t, panel, "1").AssertOK().AssertTitle("Article")
}

func TestAMissingKeyFailsTheRequest(t *testing.T) {
	panel := blogPanel()
	edit(panel, func(s *pagebuilder.PageBuilder, _ *pagebuilder.PageCtx, v *pagebuilder.View) error {
		v.Section("totals").After(s.DisplayText("never"))

		return nil
	})

	if res := inertiaGet(install(t, panel), "/panel/blog/posts/1/edit"); res.Status != http.StatusInternalServerError {
		t.Fatalf("visit status %d, want 500", res.Status)
	}
}

func TestOptionalSkipsANodeThePageLacks(t *testing.T) {
	panel := blogPanel()
	edit(panel, func(s *pagebuilder.PageBuilder, _ *pagebuilder.PageCtx, v *pagebuilder.View) error {
		v.Section("note").Optional().After(s.DisplayText("after note"))

		return nil
	})

	blogPage(t, panel, "1").AssertOK()
	if body := blogPage(t, panel, "noted").AssertOK().Response().Body; !strings.Contains(body, "after note") {
		t.Fatalf("the optional edit did not run where the node is: %s", body)
	}
}

func TestAHeaderActionTheHostAddsRuns(t *testing.T) {
	panel := blogPanel()
	edit(panel, func(s *pagebuilder.PageBuilder, _ *pagebuilder.PageCtx, v *pagebuilder.View) error {
		v.Header().After("archive", s.Action("resend").Label("Resend").Handle(func(*actionview.ActionCtx) (actionspkg.Outcome, error) {
			return actionspkg.NewEffects().Notify("resent"), nil
		}))

		return nil
	})

	blogPage(t, panel, "1").AssertOK().CallAction("resend").AssertNotified("resent")
}

func TestARemovedActionCannotBeCalled(t *testing.T) {
	panel := blogPanel()
	edit(panel, func(_ *pagebuilder.PageBuilder, _ *pagebuilder.PageCtx, v *pagebuilder.View) error {
		v.Header().Remove("archive")

		return nil
	})
	client := install(t, panel)
	page := testkit.New(t, client.Client, "/panel").Page("blog/posts/{post}/edit", testkit.Params{"post": "1"})

	page.AssertOK().AssertActionHidden("archive")
	if res := client.PostJSON(page.URL("action", "archive"), map[string]any{}); res.Status != http.StatusNotFound {
		t.Fatalf("calling the removed action answered %d, want 404", res.Status)
	}
}

func TestAFieldTheHostAddsIsSubmitted(t *testing.T) {
	panel := blogPanel()
	edit(panel, func(s *pagebuilder.PageBuilder, _ *pagebuilder.PageCtx, v *pagebuilder.View) error {
		v.Field("slug").After(s.Text("telegram").Required())

		return nil
	})

	page := blogPage(t, panel, "1").AssertOK().AssertFieldVisible("telegram")
	page.Form("post").Fill(testkit.Bag{"title": "Hi", "slug": "hi"}).Submit().AssertHasErrors("telegram")
	page.Form("post").Fill(testkit.Bag{"title": "Hi", "slug": "hi", "telegram": "t.me/x"}).Submit().AssertNotified("saved")
}

func TestATabTakesContentAndNeighbours(t *testing.T) {
	panel := blogPanel()
	edit(panel, func(s *pagebuilder.PageBuilder, _ *pagebuilder.PageCtx, v *pagebuilder.View) error {
		v.Tab("body").Append(s.DisplayText("appended to body"))
		v.Tab("body").After(s.Tab("Telegram").Name("telegram").Children(s.DisplayText("tg tab")))

		return nil
	})

	body := blogPage(t, panel, "1").AssertOK().Response().Body
	for _, want := range []string{"appended to body", "tg tab", `"telegram"`} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
}

func TestThePageCanBePrependedAndWrapped(t *testing.T) {
	panel := blogPanel()
	edit(panel, func(s *pagebuilder.PageBuilder, _ *pagebuilder.PageCtx, v *pagebuilder.View) error {
		v.Prepend(s.DisplayText("tiles"))
		v.Wrap(func(content wire.Node) wire.Node { return s.Section(content).Title("Wrapped") })

		return nil
	})

	body := blogPage(t, panel, "1").AssertOK().Response().Body
	if !strings.Contains(body, "Wrapped") || strings.Index(body, "tiles") > strings.Index(body, "main of 1") {
		t.Fatalf("prepend/wrap: %s", body)
	}
}

func TestModifyAfterNewPanics(t *testing.T) {
	panel := blogPanel()
	panelpkg.New(panel)
	defer func() {
		if recover() == nil {
			t.Fatal("Modify after panelpkg.New did not panic")
		}
	}()
	panel.Modify("blog.posts.edit", func(*pagebuilder.Page) {})
}

type blogInput struct {
	Title string `json:"title"`
	Slug  string `json:"slug"`
}

func typedBlogPanel(saved *blogInput) *panelpkg.Panel {
	return &panelpkg.Panel{Prefix: "/panel", AllowGuests: true, Pages: []*pagebuilder.Page{{
		Path: "post", Name: "post",
		View: func(s *pagebuilder.PageBuilder, _ *pagebuilder.PageCtx) (wire.Node, error) {
			return s.FormFor[blogInput]("post", s.Text("title"), s.Text("slug")).
				Record(map[string]any{"title": "Hi", "slug": "hi"}).
				OnSubmit(func(_ *actionview.ActionCtx, in blogInput) (actionspkg.Outcome, error) {
					*saved = in

					return actionspkg.NewEffects().Notify("saved"), nil
				}), nil
		},
	}}}
}

func TestAHostSavesItsFieldBesideATypedForm(t *testing.T) {
	var saved blogInput
	var hosted map[string]any
	panel := typedBlogPanel(&saved)
	panel.Modify("post", func(p *pagebuilder.Page) {
		p.EditView(func(s *pagebuilder.PageBuilder, _ *pagebuilder.PageCtx, v *pagebuilder.View) error {
			v.Field("slug").After(s.Text("telegram").Required())
			v.Form("post").Fill(map[string]any{"telegram": "t.me/old", "title": "host loses"})
			v.Form("post").AfterSubmit(func(_ *actionview.ActionCtx, in map[string]any) error {
				hosted = in

				return nil
			})

			return nil
		})
	})
	page := testkit.New(t, install(t, panel).Client, "/panel").Page("post").AssertOK().
		AssertFieldValue("telegram", "t.me/old").AssertFieldValue("title", "Hi")

	page.Form("post").Fill(testkit.Bag{"telegram": "t.me/new"}).Submit().AssertNotified("saved")
	if saved.Title != "Hi" || hosted["telegram"] != "t.me/new" {
		t.Fatalf("package saved %+v, host got %v", saved, hosted)
	}
}

func TestABeforeSubmitRefusalStopsTheSave(t *testing.T) {
	var saved blogInput
	panel := typedBlogPanel(&saved)
	panel.Modify("post", func(p *pagebuilder.Page) {
		p.EditView(func(_ *pagebuilder.PageBuilder, _ *pagebuilder.PageCtx, v *pagebuilder.View) error {
			v.Form("post").BeforeSubmit(func(_ *actionview.ActionCtx, in map[string]any) error {
				if in["slug"] == "taken" {
					return request.Invalid(formspkg.ValidationErrors{"slug": {"The slug is taken."}})
				}

				return nil
			})

			return nil
		})
	})
	page := testkit.New(t, install(t, panel).Client, "/panel").Page("post")

	page.Form("post").Fill(testkit.Bag{"slug": "taken"}).Submit().AssertError("slug", "The slug is taken.")
	if saved.Slug != "" {
		t.Fatalf("the package saved %+v after a refusal", saved)
	}
}

func TestCheckPagesReportsAnEditOnAMissingKey(t *testing.T) {
	panel := blogPanel()
	edit(panel, func(s *pagebuilder.PageBuilder, _ *pagebuilder.PageCtx, v *pagebuilder.View) error {
		v.Section("totals").After(s.DisplayText("never"))

		return nil
	})
	spy := &failures{TB: t}
	testkit.New(spy, install(t, panel).Client, "/panel").
		CheckPages(panel, map[string]testkit.Params{"blog/posts/{post}/edit": {"post": "1"}})

	if !strings.Contains(spy.errors, `no section "totals"; sections here: main, seo`) {
		t.Fatalf("CheckPages reported %q", spy.errors)
	}
}

// failures records Errorf instead of failing the test.
type failures struct {
	testing.TB
	errors string
}

func (f *failures) Errorf(format string, args ...any) { f.errors += fmt.Sprintf(format, args...) }
func (f *failures) Helper()                           {}

// A host that takes a field out of a typed form would have the package save
// its zero value: the edit fails, naming the field and the input type.
func TestTakingATypedFormsFieldOutFailsTheEdit(t *testing.T) {
	var saved blogInput
	panel := typedBlogPanel(&saved)
	panel.Modify("post", func(p *pagebuilder.Page) {
		p.EditView(func(_ *pagebuilder.PageBuilder, _ *pagebuilder.PageCtx, v *pagebuilder.View) error {
			v.Field("slug").Remove()

			return nil
		})
	})
	spy := &failures{TB: t}
	testkit.New(spy, install(t, panel).Client, "/panel").CheckPages(panel, nil)

	if !strings.Contains(spy.errors, `field "slug" is part of form "post"'s input`) {
		t.Fatalf("CheckPages reported %q", spy.errors)
	}
}
