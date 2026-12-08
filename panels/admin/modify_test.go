package admin_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"go.feluqa.numerimondes.com/panels/admin"
	"go.feluqa.numerimondes.com/panels/admin/admintest"
)

// blog is a package with a post page whose sections carry keys.
type blog struct{}

func (blog) ExtendPanel(p *admin.Panel) error {
	p.Pages = append(p.Pages, &admin.Page{
		Path: "blog/posts/{post}/edit", Name: "blog.posts.edit", Title: "Post",
		View: func(s *admin.S, ctx *admin.PageCtx) (admin.Node, error) {
			sections := []admin.Node{
				s.Section(s.DisplayText("main of " + ctx.Params["post"])).Title("Main").Key("main"),
				s.Section(s.DisplayText("seo")).Title("SEO").Key("seo"),
			}
			if ctx.Params["post"] == "noted" {
				sections = append(sections, s.Section(s.DisplayText("note")).Key("note"))
			}

			return s.Stack(append(sections,
				s.Form("post", s.Text("title"), s.Text("slug")).OnSubmit(func(*admin.ActionCtx, map[string]any) (admin.Outcome, error) {
					return admin.NewEffects().Notify("saved"), nil
				}),
				s.Tabs(s.Tab("Body").Name("body").Children(s.DisplayText("body text"))).Name("tabs"),
			)...), nil
		},
		HeaderActions: func(s *admin.S, _ *admin.PageCtx) []admin.Node {
			return []admin.Node{s.Action("archive").Label("Archive").Handle(func(*admin.ActionCtx) (admin.Outcome, error) {
				return admin.NewEffects().Notify("archived"), nil
			})}
		},
	})

	return nil
}

// stats is a package that adds to the blog's page, listed before the blog.
type stats struct{}

func (stats) ExtendPanel(p *admin.Panel) error {
	p.Modify("blog.posts.edit", func(page *admin.Page) {
		page.EditView(func(s *admin.S, _ *admin.PageCtx, v *admin.View) error {
			v.Section("seo").After(s.Section(s.DisplayText("views: 42")).Key("stats"))

			return nil
		})
	})

	return nil
}

func blogPanel(packages ...admin.Package) *admin.Panel {
	return &admin.Panel{Prefix: "/admin", AllowGuests: true, Packages: append(packages, blog{})}
}

func blogPage(t *testing.T, panel *admin.Panel, post string) *admintest.Page {
	t.Helper()

	return admintest.New(t, install(t, panel).Client, "/admin").Page("blog/posts/{post}/edit", admintest.Params{"post": post})
}

func edit(panel *admin.Panel, fn admin.ViewEdit) {
	panel.Modify("blog.posts.edit", func(p *admin.Page) { p.EditView(fn) })
}

func TestAHostInsertsBesideAKeyedSection(t *testing.T) {
	panel := blogPanel()
	edit(panel, func(s *admin.S, ctx *admin.PageCtx, v *admin.View) error {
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
	edit(panel, func(s *admin.S, _ *admin.PageCtx, v *admin.View) error {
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
	panel.Modify("blog.post.edit", func(*admin.Page) {})

	err := startErr(panel)
	if err == nil || !strings.Contains(err.Error(), `Modify("blog.post.edit"): no page has that name; pages: blog.posts.edit`) {
		t.Fatalf("start error = %v", err)
	}
}

func TestModifyChangesThePagesFields(t *testing.T) {
	panel := blogPanel()
	panel.Modify("blog.posts.edit", func(p *admin.Page) { p.Title = "Article" })

	blogPage(t, panel, "1").AssertOK().AssertTitle("Article")
}

func TestAMissingKeyFailsTheRequest(t *testing.T) {
	panel := blogPanel()
	edit(panel, func(s *admin.S, _ *admin.PageCtx, v *admin.View) error {
		v.Section("totals").After(s.DisplayText("never"))

		return nil
	})

	if res := inertiaGet(install(t, panel), "/admin/blog/posts/1/edit"); res.Status != http.StatusInternalServerError {
		t.Fatalf("visit status %d, want 500", res.Status)
	}
}

func TestOptionalSkipsANodeThePageLacks(t *testing.T) {
	panel := blogPanel()
	edit(panel, func(s *admin.S, _ *admin.PageCtx, v *admin.View) error {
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
	edit(panel, func(s *admin.S, _ *admin.PageCtx, v *admin.View) error {
		v.Header().After("archive", s.Action("resend").Label("Resend").Handle(func(*admin.ActionCtx) (admin.Outcome, error) {
			return admin.NewEffects().Notify("resent"), nil
		}))

		return nil
	})

	blogPage(t, panel, "1").AssertOK().CallAction("resend").AssertNotified("resent")
}

func TestARemovedActionCannotBeCalled(t *testing.T) {
	panel := blogPanel()
	edit(panel, func(_ *admin.S, _ *admin.PageCtx, v *admin.View) error {
		v.Header().Remove("archive")

		return nil
	})
	client := install(t, panel)
	page := admintest.New(t, client.Client, "/admin").Page("blog/posts/{post}/edit", admintest.Params{"post": "1"})

	page.AssertOK().AssertActionHidden("archive")
	if res := client.PostJSON(page.URL("action", "archive"), map[string]any{}); res.Status != http.StatusNotFound {
		t.Fatalf("calling the removed action answered %d, want 404", res.Status)
	}
}

func TestAFieldTheHostAddsIsSubmitted(t *testing.T) {
	panel := blogPanel()
	edit(panel, func(s *admin.S, _ *admin.PageCtx, v *admin.View) error {
		v.Field("slug").After(s.Text("telegram").Required())

		return nil
	})

	page := blogPage(t, panel, "1").AssertOK().AssertFieldVisible("telegram")
	page.Form("post").Fill(admintest.Bag{"title": "Hi", "slug": "hi"}).Submit().AssertHasErrors("telegram")
	page.Form("post").Fill(admintest.Bag{"title": "Hi", "slug": "hi", "telegram": "t.me/x"}).Submit().AssertNotified("saved")
}

func TestATabTakesContentAndNeighbours(t *testing.T) {
	panel := blogPanel()
	edit(panel, func(s *admin.S, _ *admin.PageCtx, v *admin.View) error {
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
	edit(panel, func(s *admin.S, _ *admin.PageCtx, v *admin.View) error {
		v.Prepend(s.DisplayText("tiles"))
		v.Wrap(func(content admin.Node) admin.Node { return s.Section(content).Title("Wrapped") })

		return nil
	})

	body := blogPage(t, panel, "1").AssertOK().Response().Body
	if !strings.Contains(body, "Wrapped") || strings.Index(body, "tiles") > strings.Index(body, "main of 1") {
		t.Fatalf("prepend/wrap: %s", body)
	}
}

func TestModifyAfterNewPanics(t *testing.T) {
	panel := blogPanel()
	admin.New(panel)
	defer func() {
		if recover() == nil {
			t.Fatal("Modify after admin.New did not panic")
		}
	}()
	panel.Modify("blog.posts.edit", func(*admin.Page) {})
}

type blogInput struct {
	Title string `json:"title"`
	Slug  string `json:"slug"`
}

func typedBlogPanel(saved *blogInput) *admin.Panel {
	return &admin.Panel{Prefix: "/admin", AllowGuests: true, Pages: []*admin.Page{{
		Path: "post", Name: "post",
		View: func(s *admin.S, _ *admin.PageCtx) (admin.Node, error) {
			return s.FormFor[blogInput]("post", s.Text("title"), s.Text("slug")).
				Record(map[string]any{"title": "Hi", "slug": "hi"}).
				OnSubmit(func(_ *admin.ActionCtx, in blogInput) (admin.Outcome, error) {
					*saved = in

					return admin.NewEffects().Notify("saved"), nil
				}), nil
		},
	}}}
}

func TestAHostSavesItsFieldBesideATypedForm(t *testing.T) {
	var saved blogInput
	var hosted map[string]any
	panel := typedBlogPanel(&saved)
	panel.Modify("post", func(p *admin.Page) {
		p.EditView(func(s *admin.S, _ *admin.PageCtx, v *admin.View) error {
			v.Field("slug").After(s.Text("telegram").Required())
			v.Form("post").Fill(map[string]any{"telegram": "t.me/old", "title": "host loses"})
			v.Form("post").AfterSubmit(func(_ *admin.ActionCtx, in map[string]any) error {
				hosted = in

				return nil
			})

			return nil
		})
	})
	page := admintest.New(t, install(t, panel).Client, "/admin").Page("post").AssertOK().
		AssertFieldValue("telegram", "t.me/old").AssertFieldValue("title", "Hi")

	page.Form("post").Fill(admintest.Bag{"telegram": "t.me/new"}).Submit().AssertNotified("saved")
	if saved.Title != "Hi" || hosted["telegram"] != "t.me/new" {
		t.Fatalf("package saved %+v, host got %v", saved, hosted)
	}
}

func TestABeforeSubmitRefusalStopsTheSave(t *testing.T) {
	var saved blogInput
	panel := typedBlogPanel(&saved)
	panel.Modify("post", func(p *admin.Page) {
		p.EditView(func(_ *admin.S, _ *admin.PageCtx, v *admin.View) error {
			v.Form("post").BeforeSubmit(func(_ *admin.ActionCtx, in map[string]any) error {
				if in["slug"] == "taken" {
					return admin.Invalid(admin.ValidationErrors{"slug": {"The slug is taken."}})
				}

				return nil
			})

			return nil
		})
	})
	page := admintest.New(t, install(t, panel).Client, "/admin").Page("post")

	page.Form("post").Fill(admintest.Bag{"slug": "taken"}).Submit().AssertError("slug", "The slug is taken.")
	if saved.Slug != "" {
		t.Fatalf("the package saved %+v after a refusal", saved)
	}
}

func TestCheckPagesReportsAnEditOnAMissingKey(t *testing.T) {
	panel := blogPanel()
	edit(panel, func(s *admin.S, _ *admin.PageCtx, v *admin.View) error {
		v.Section("totals").After(s.DisplayText("never"))

		return nil
	})
	spy := &failures{TB: t}
	admintest.New(spy, install(t, panel).Client, "/admin").
		CheckPages(panel, map[string]admintest.Params{"blog/posts/{post}/edit": {"post": "1"}})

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
	panel.Modify("post", func(p *admin.Page) {
		p.EditView(func(_ *admin.S, _ *admin.PageCtx, v *admin.View) error {
			v.Field("slug").Remove()

			return nil
		})
	})
	spy := &failures{TB: t}
	admintest.New(spy, install(t, panel).Client, "/admin").CheckPages(panel, nil)

	if !strings.Contains(spy.errors, `field "slug" is part of form "post"'s input`) {
		t.Fatalf("CheckPages reported %q", spy.errors)
	}
}
