package panel_test

import actionview "feluqa.com/panel/dsl/actions"
import pagebuilder "feluqa.com/panel/page"
import "feluqa.com/panel/dsl/wire"
import (
	actionspkg "feluqa.com/actions"
	"testing"

	panelpkg "feluqa.com/panel"
	testkit "feluqa.com/testkit"
)

// An action that needs its enclosing form gets the form validated and cut to
// its declared keys; WithoutValidation stops the rules blocking.
func TestAFormActionValidatesItsEnclosingForm(t *testing.T) {
	var got map[string]any
	handle := func(ctx *actionview.ActionCtx) (actionspkg.Outcome, error) {
		got = ctx.Form

		return actionspkg.NewEffects().Notify("done"), nil
	}
	panel := &panelpkg.Panel{Prefix: "/panel", AllowGuests: true, Pages: []*pagebuilder.Page{{
		Path: "post", Title: "Post",
		View: func(s *pagebuilder.PageBuilder, _ *pagebuilder.PageCtx) (wire.Node, error) {
			return s.Form("post",
				s.Text("title").Required(),
				s.Tabs(s.Tab("More").Children(
					s.Action("touch").Handle(handle, actionspkg.NeedForm),
					s.Action("draft").WithoutValidation().Handle(handle, actionspkg.NeedForm),
				)),
			), nil
		},
	}}}
	page := testkit.New(t, install(t, panel).Client, "/panel").Page("post")

	page.Form("post").Fill(testkit.Bag{"title": ""}).CallAction("touch").AssertHasErrors("title")
	page.Form("post").Fill(testkit.Bag{"title": ""}).CallAction("draft").AssertHasNoErrors().AssertNotified("done")
	page.Form("post").Fill(testkit.Bag{"title": "Hi"}).CallAction("touch").AssertNotified("done")
	if got["title"] != "Hi" {
		t.Errorf("the handler got %v", got)
	}
}
