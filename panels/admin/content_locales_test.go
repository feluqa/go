package admin_test

import (
	"errors"
	"strings"
	"testing"

	"go.feluqa.numerimondes.com/panels/admin"
	"go.feluqa.numerimondes.com/panels/admin/admintest"
	"go.laravel.com/web"
)

// ContentLocalesFor is read on every request: a locale added (or a default
// changed) reaches the next form without a restart, an empty answer keeps
// the static ContentLocales, and a failed read fails the request.
func TestContentLocalesAreReadPerRequest(t *testing.T) {
	var (
		locales []string
		def     string
		readErr error
	)
	panel := &admin.Panel{
		Prefix: "/admin", AllowGuests: true, ContentLocales: []string{"en"},
		ContentLocalesFor: func(*web.Request) ([]string, string, error) { return locales, def, readErr },
		Pages: []*admin.Page{{
			Path: "post", Title: "Post",
			View: func(s *admin.S, _ *admin.PageCtx) (admin.Node, error) {
				return s.Form("post",
					s.Text("title").Translatable().Required(),
					s.Action("save").Handle(func(a *admin.ActionCtx) (admin.Outcome, error) {
						return admin.NewEffects().Notify(strings.Join(a.ContentLocales, ",") + "/" + a.DefaultContentLocale), nil
					}, admin.NeedForm),
				), nil
			},
		}},
	}
	panels := admintest.New(t, install(t, panel).Client, "/admin")
	save := func(title admintest.Bag) *admintest.Result {
		return panels.Page("post").Form("post").Fill(admintest.Bag{"title": title}).CallAction("save")
	}

	locales, def = []string{"uk", "en"}, "uk"
	save(admintest.Bag{"en": "Home"}).AssertHasErrors("title.uk")
	save(admintest.Bag{"uk": "Головна"}).AssertNotified("uk,en/uk")

	def = "en"
	save(admintest.Bag{"uk": "Головна"}).AssertHasErrors("title.en")
	save(admintest.Bag{"en": "Home"}).AssertNotified("uk,en/en")

	// A default that is not one of the locales falls to the first.
	def = "de"
	save(admintest.Bag{"uk": "Головна"}).AssertNotified("uk,en/uk")

	locales, def = nil, ""
	save(admintest.Bag{"en": "Home", "uk": "Головна"}).AssertNotified("en/en")

	// Without an answer the static config stands as it always did, a
	// DefaultContentLocale outside ContentLocales included.
	panel.DefaultContentLocale = "de"
	save(admintest.Bag{"en": "Home"}).AssertNotified("en/de")
	panel.ContentLocales = nil
	save(admintest.Bag{"en": "Home"}).AssertNotified("en/de")

	readErr = errors.New("languages table unreachable")
	panels.Page("post").AssertStatus(500)
	// An error page needs no content locales: its 404 stays a 404.
	panels.Page("missing").AssertStatus(404)
}
