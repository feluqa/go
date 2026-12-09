package admin_test

import (
	"testing"

	"go.feluqa.numerimondes.com/panels/admin"
	"go.feluqa.numerimondes.com/panels/admin/admintest"
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

// A handler that refuses with admin.Invalid puts each message under its
// field, on a form submit and on an action alike.
func TestAHandlerRefusesFieldByField(t *testing.T) {
	refuse := func(*admin.ActionCtx) (admin.Outcome, error) {
		return nil, admin.Invalid(admin.ValidationErrors{"slug": {"This slug is taken."}})
	}
	panel := &admin.Panel{Prefix: "/admin", AllowGuests: true, Pages: []*admin.Page{{
		Path: "post", Title: "Post",
		View: func(s *admin.S, _ *admin.PageCtx) (admin.Node, error) {
			return s.Form("post", s.Text("slug"), s.Action("check").Handle(refuse, admin.NeedForm)).OnSubmit(
				func(actx *admin.ActionCtx, _ map[string]any) (admin.Outcome, error) { return refuse(actx) },
			), nil
		},
	}}}
	page := admintest.New(t, install(t, panel).Client, "/admin").Page("post")

	page.Form("post").Fill(admintest.Bag{"slug": "about"}).Submit().AssertHasErrors("slug")
	page.Form("post").Fill(admintest.Bag{"slug": "about"}).CallAction("check").AssertHasErrors("slug")
}

// Panel.Home sends the bare prefix to that page instead of the first nav link.
func TestTheBarePrefixOpensPanelHome(t *testing.T) {
	view := func(*admin.S, *admin.PageCtx) (admin.Node, error) { return nil, nil }
	panel := &admin.Panel{Prefix: "/admin", AllowGuests: true, Home: "dashboard", Pages: []*admin.Page{
		{Path: "posts", Title: "Posts", Nav: &admin.NavEntry{Label: "Posts"}, View: view},
		{Path: "dashboard", Title: "Dashboard", View: view},
	}}
	install(t, panel).WithoutRedirects().Get("/admin").AssertRedirect("/admin/dashboard")
}

// A framework *web.InputError (what auth.Attempt answers for wrong credentials)
// is a field refusal like admin.Invalid, as PHP's ValidationException, and the
// handler gets the framework request (session, auth, client IP).
func TestAHandlerRefusesWithTheFrameworksInputError(t *testing.T) {
	var sawRequest bool
	refuse := func(actx *admin.ActionCtx) (admin.Outcome, error) {
		sawRequest = actx.Request != nil && actx.Request.Request != nil
		return nil, &web.InputError{Fields: validation.Errors{{Field: "email", Messages: []string{"These credentials do not match our records."}}}}
	}
	panel := &admin.Panel{Prefix: "/admin", AllowGuests: true, Pages: []*admin.Page{{
		Path: "login", Title: "Sign in", Public: true, Layout: "center",
		View: func(s *admin.S, _ *admin.PageCtx) (admin.Node, error) {
			return s.Form("login", s.Text("email"), s.Action("check").Handle(refuse, admin.NeedForm)).OnSubmit(
				func(actx *admin.ActionCtx, _ map[string]any) (admin.Outcome, error) { return refuse(actx) },
			), nil
		},
	}}}
	page := admintest.New(t, install(t, panel).Client, "/admin").Page("login")

	page.Form("login").Fill(admintest.Bag{"email": "a@b.c"}).Submit().AssertHasErrors("email")
	page.Form("login").Fill(admintest.Bag{"email": "a@b.c"}).CallAction("check").AssertHasErrors("email")
	if !sawRequest {
		t.Fatal("ActionCtx.Request is not the framework request")
	}
}
