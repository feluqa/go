package panel_test

import formsview "go.feluqa.numerimondes.com/panel/dsl/forms"
import actionview "go.feluqa.numerimondes.com/panel/dsl/actions"
import pagebuilder "go.feluqa.numerimondes.com/panel/page"
import "go.feluqa.numerimondes.com/panel/dsl/wire"
import "go.feluqa.numerimondes.com/panel/request"
import (
	"context"
	"encoding/json"
	"fmt"
	actionspkg "go.feluqa.numerimondes.com/actions"
	authpkg "go.feluqa.numerimondes.com/auth"

	panelpkg "go.feluqa.numerimondes.com/panel"
	"go.feluqa.numerimondes.com/schemas"
)

// A panel lists its pages; a page builds its tree on every request. The
// host installs the panel with panelpkg.New(panel) in bootstrap/app.go.
func Example() {
	panel := &panelpkg.Panel{
		ID:     "panel",
		Prefix: "/panel",
		Brand:  "My Host",
		Pages: []*pagebuilder.Page{{
			Path:  "contact",
			Title: "Contact",
			Nav:   &pagebuilder.NavEntry{Label: "Contact", Icon: "mail"},
			View: func(s *pagebuilder.PageBuilder, page *pagebuilder.PageCtx) (wire.Node, error) {
				return s.Form("contact",
					s.Text("email").Label("Email").Required().Rules("email"),
					s.Textarea("message").Label("Message").Required().Rules("max:2000"),
				).OnSubmit(func(ctx *actionview.ActionCtx, in map[string]any) (actionspkg.Outcome, error) {
					return actionspkg.NewEffects().Notify("Sent."), nil
				}), nil
			},
		}},
	}
	panel.Auth(authpkg.New())

	fmt.Println(len(panel.Pages), panel.Pages[0].Path)
	// Output: 1 contact
}

// PostInput is what the post form submits: FormFor checks the form's fields
// against its JSON names when the page is built.
type PostInput struct {
	Title     string `json:"title"`
	Published bool   `json:"published"`
}

func ExamplePageBuilder_FormFor() {
	s := pagebuilder.NewPageBuilder(request.NewCtx(context.Background()))

	form := s.FormFor[PostInput]("post",
		s.Text("title").Label("Title").Required().Rules("max:120"),
		s.Boolean("published").Label("Published"),
	).OnSubmit(func(ctx *actionview.ActionCtx, in PostInput) (actionspkg.Outcome, error) {
		// in is validated: save it, then tell the client what to do.
		return actionspkg.NewEffects().Notify("Saved.").Redirect("/panel/posts"), nil
	})

	fmt.Println(form != nil)
	// Output: true
}

// If is the shorthand every *If method takes; the client evaluates the
// condition against the form's current values.
func ExampleIf() {
	s := pagebuilder.NewPageBuilder(request.NewCtx(context.Background()))
	field := s.Text("company").Label("Company").
		HiddenIf(schemas.If("kind", "=", "person")).
		RequiredIf(schemas.If("kind", "=", "business"))

	ctx := request.NewCtx(context.Background())
	wired, _ := wire.Materialize(ctx, field)
	meta, _ := json.Marshal(wired.(map[string]any)["meta"])
	fmt.Println(string(meta))
	// RequiredIf also adds the server rule; HiddenIf does not.
	fmt.Println(formsview.CollectRules(ctx, []any{field})["company"])
	// Output:
	// {"hiddenIf":{"field":"kind","op":"eq","value":"person"},"requiredIf":{"field":"kind","op":"eq","value":"business"}}
	// [required_if:kind,business]
}

// actionspkg.Effects run on the client in call order after a handler returns them.
func ExampleNewEffects() {
	effects := actionspkg.NewEffects().Notify("Post deleted.").RefreshTable()

	out, _ := json.Marshal(effects.List())
	fmt.Println(string(out))
	// Output: [{"kind":"notify","level":"success","message":"Post deleted."},{"kind":"refreshTable"}]
}
