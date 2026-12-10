package panel_test

import actionview "go.feluqa.numerimondes.com/panel/dsl/actions"
import "go.feluqa.numerimondes.com/panel/request"
import pagebuilder "go.feluqa.numerimondes.com/panel/page"
import "go.feluqa.numerimondes.com/panel/dsl/wire"
import (
	actionspkg "go.feluqa.numerimondes.com/actions"
	formspkg "go.feluqa.numerimondes.com/forms"
	"testing"

	panelpkg "go.feluqa.numerimondes.com/panel"
	testkit "go.feluqa.numerimondes.com/testkit"
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

// A handler that refuses with request.Invalid puts each message under its
// field, on a form submit and on an action alike.
func TestAHandlerRefusesFieldByField(t *testing.T) {
	refuse := func(*actionview.ActionCtx) (actionspkg.Outcome, error) {
		return nil, request.Invalid(formspkg.ValidationErrors{"slug": {"This slug is taken."}})
	}
	panel := &panelpkg.Panel{Prefix: "/panel", AllowGuests: true, Pages: []*pagebuilder.Page{{
		Path: "post", Title: "Post",
		View: func(s *pagebuilder.PageBuilder, _ *pagebuilder.PageCtx) (wire.Node, error) {
			return s.Form("post", s.Text("slug"), s.Action("check").Handle(refuse, actionspkg.NeedForm)).OnSubmit(
				func(actx *actionview.ActionCtx, _ map[string]any) (actionspkg.Outcome, error) { return refuse(actx) },
			), nil
		},
	}}}
	page := testkit.New(t, install(t, panel).Client, "/panel").Page("post")

	page.Form("post").Fill(testkit.Bag{"slug": "about"}).Submit().AssertHasErrors("slug")
	page.Form("post").Fill(testkit.Bag{"slug": "about"}).CallAction("check").AssertHasErrors("slug")
}

// Panel.Home sends the bare prefix to that page instead of the first nav link.
func TestTheBarePrefixOpensPanelHome(t *testing.T) {
	view := func(*pagebuilder.PageBuilder, *pagebuilder.PageCtx) (wire.Node, error) { return nil, nil }
	panel := &panelpkg.Panel{Prefix: "/panel", AllowGuests: true, Home: "dashboard", Pages: []*pagebuilder.Page{
		{Path: "posts", Title: "Posts", Nav: &pagebuilder.NavEntry{Label: "Posts"}, View: view},
		{Path: "dashboard", Title: "Dashboard", View: view},
	}}
	install(t, panel).WithoutRedirects().Get("/panel").AssertRedirect("/panel/dashboard")
}

// A framework *web.InputError (what auth.Attempt answers for wrong credentials)
// is a field refusal like request.Invalid, as PHP's ValidationException, and the
// handler gets the framework request (session, auth, client IP).
func TestAHandlerRefusesWithTheFrameworksInputError(t *testing.T) {
	var sawRequest bool
	refuse := func(actx *actionview.ActionCtx) (actionspkg.Outcome, error) {
		sawRequest = actx.Request != nil && actx.Request.Request != nil
		return nil, &web.InputError{Fields: validation.Errors{{Field: "email", Messages: []string{"These credentials do not match our records."}}}}
	}
	panel := &panelpkg.Panel{Prefix: "/panel", AllowGuests: true, Pages: []*pagebuilder.Page{{
		Path: "login", Title: "Sign in", Public: true, Layout: "center",
		View: func(s *pagebuilder.PageBuilder, _ *pagebuilder.PageCtx) (wire.Node, error) {
			return s.Form("login", s.Text("email"), s.Action("check").Handle(refuse, actionspkg.NeedForm)).OnSubmit(
				func(actx *actionview.ActionCtx, _ map[string]any) (actionspkg.Outcome, error) { return refuse(actx) },
			), nil
		},
	}}}
	page := testkit.New(t, install(t, panel).Client, "/panel").Page("login")

	page.Form("login").Fill(testkit.Bag{"email": "a@b.c"}).Submit().AssertHasErrors("email")
	page.Form("login").Fill(testkit.Bag{"email": "a@b.c"}).CallAction("check").AssertHasErrors("email")
	if !sawRequest {
		t.Fatal("ActionCtx.Request is not the framework request")
	}
}
