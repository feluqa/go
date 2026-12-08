package admin_test

import (
	"context"
	"encoding/json"
	"fmt"

	"go.feluqa.numerimondes.com/panels/admin"
)

// A panel lists its pages; a page builds its tree on every request. The
// host installs the panel with admin.New(panel) in bootstrap/app.go.
func Example() {
	panel := &admin.Panel{
		ID:        "admin",
		Prefix:    "/admin",
		Brand:     "My Admin",
		LoginPath: "/login",
		Pages: []*admin.Page{{
			Path:  "contact",
			Title: "Contact",
			Nav:   &admin.NavEntry{Label: "Contact", Icon: "mail"},
			View: func(s *admin.S, page *admin.PageCtx) (admin.Node, error) {
				return s.Form("contact",
					s.Text("email").Label("Email").Required().Rules("email"),
					s.Textarea("message").Label("Message").Required().Rules("max:2000"),
				).OnSubmit(func(ctx *admin.ActionCtx, in map[string]any) (admin.Outcome, error) {
					return admin.NewEffects().Notify("Sent."), nil
				}), nil
			},
		}},
	}

	fmt.Println(len(panel.Pages), panel.Pages[0].Path)
	// Output: 1 contact
}

// PostInput is what the post form submits: FormFor checks the form's fields
// against its JSON names when the page is built.
type PostInput struct {
	Title     string `json:"title"`
	Published bool   `json:"published"`
}

func ExampleS_FormFor() {
	s := admin.NewS(admin.NewCtx(context.Background()))

	form := s.FormFor[PostInput]("post",
		s.Text("title").Label("Title").Required().Rules("max:120"),
		s.Boolean("published").Label("Published"),
	).OnSubmit(func(ctx *admin.ActionCtx, in PostInput) (admin.Outcome, error) {
		// in is validated: save it, then tell the client what to do.
		return admin.NewEffects().Notify("Saved.").Redirect("/admin/posts"), nil
	})

	fmt.Println(form != nil)
	// Output: true
}

// If is the shorthand every *If method takes; the client evaluates the
// condition against the form's current values.
func ExampleIf() {
	s := admin.NewS(admin.NewCtx(context.Background()))
	field := s.Text("company").Label("Company").
		HiddenIf(admin.If("kind", "=", "person")).
		RequiredIf(admin.If("kind", "=", "business"))

	ctx := admin.NewCtx(context.Background())
	wired, _ := admin.Materialize(ctx, field)
	meta, _ := json.Marshal(wired.(map[string]any)["meta"])
	fmt.Println(string(meta))
	// RequiredIf also adds the server rule; HiddenIf does not.
	fmt.Println(admin.CollectRules(ctx, []any{field})["company"])
	// Output:
	// {"hiddenIf":{"field":"kind","op":"eq","value":"person"},"requiredIf":{"field":"kind","op":"eq","value":"business"}}
	// [required_if:kind,business]
}

// Effects run on the client in call order after a handler returns them.
func ExampleNewEffects() {
	effects := admin.NewEffects().Notify("Post deleted.").RefreshTable()

	out, _ := json.Marshal(effects.List())
	fmt.Println(string(out))
	// Output: [{"kind":"notify","level":"success","message":"Post deleted."},{"kind":"refreshTable"}]
}
