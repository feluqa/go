package admin_test

import (
	"testing"

	"go.feluqa.numerimondes.com/panels/admin"
	"go.feluqa.numerimondes.com/panels/admin/admintest"
)

// An action that needs its enclosing form gets the form validated and cut to
// its declared keys; WithoutValidation stops the rules blocking.
func TestAFormActionValidatesItsEnclosingForm(t *testing.T) {
	var got map[string]any
	handle := func(ctx *admin.ActionCtx) (admin.Outcome, error) {
		got = ctx.Form

		return admin.NewEffects().Notify("done"), nil
	}
	panel := &admin.Panel{Prefix: "/admin", AllowGuests: true, Pages: []*admin.Page{{
		Path: "post", Title: "Post",
		View: func(s *admin.S, _ *admin.PageCtx) (admin.Node, error) {
			return s.Form("post",
				s.Text("title").Required(),
				s.Tabs(s.Tab("More").Children(
					s.Action("touch").Handle(handle, admin.NeedForm),
					s.Action("draft").WithoutValidation().Handle(handle, admin.NeedForm),
				)),
			), nil
		},
	}}}
	page := admintest.New(t, install(t, panel).Client, "/admin").Page("post")

	page.Form("post").Fill(admintest.Bag{"title": ""}).CallAction("touch").AssertHasErrors("title")
	page.Form("post").Fill(admintest.Bag{"title": ""}).CallAction("draft").AssertHasNoErrors().AssertNotified("done")
	page.Form("post").Fill(admintest.Bag{"title": "Hi"}).CallAction("touch").AssertNotified("done")
	if got["title"] != "Hi" {
		t.Errorf("the handler got %v", got)
	}
}
