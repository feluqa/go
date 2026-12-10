package panel_test

import actionview "go.feluqa.numerimondes.com/panel/dsl/actions"
import pagebuilder "go.feluqa.numerimondes.com/panel/page"
import "go.feluqa.numerimondes.com/panel/dsl/wire"
import (
	"errors"
	actionspkg "go.feluqa.numerimondes.com/actions"
	"strings"
	"testing"

	panelpkg "go.feluqa.numerimondes.com/panel"
	testkit "go.feluqa.numerimondes.com/testkit"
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
	panel := &panelpkg.Panel{
		Prefix: "/panel", AllowGuests: true, ContentLocales: []string{"en"},
		ContentLocalesFor: func(*web.Request) ([]string, string, error) { return locales, def, readErr },
		Pages: []*pagebuilder.Page{{
			Path: "post", Title: "Post",
			View: func(s *pagebuilder.PageBuilder, _ *pagebuilder.PageCtx) (wire.Node, error) {
				return s.Form("post",
					s.Text("title").Translatable().Required(),
					s.Action("save").Handle(func(a *actionview.ActionCtx) (actionspkg.Outcome, error) {
						return actionspkg.NewEffects().Notify(strings.Join(a.ContentLocales, ",") + "/" + a.DefaultContentLocale), nil
					}, actionspkg.NeedForm),
				), nil
			},
		}},
	}
	panels := testkit.New(t, install(t, panel).Client, "/panel")
	save := func(title testkit.Bag) *testkit.Result {
		return panels.Page("post").Form("post").Fill(testkit.Bag{"title": title}).CallAction("save")
	}

	locales, def = []string{"uk", "en"}, "uk"
	save(testkit.Bag{"en": "Home"}).AssertHasErrors("title.uk")
	save(testkit.Bag{"uk": "Головна"}).AssertNotified("uk,en/uk")

	def = "en"
	save(testkit.Bag{"uk": "Головна"}).AssertHasErrors("title.en")
	save(testkit.Bag{"en": "Home"}).AssertNotified("uk,en/en")

	// A default that is not one of the locales falls to the first.
	def = "de"
	save(testkit.Bag{"uk": "Головна"}).AssertNotified("uk,en/uk")

	locales, def = nil, ""
	save(testkit.Bag{"en": "Home", "uk": "Головна"}).AssertNotified("en/en")

	// Without an answer the static config stands as it always did, a
	// DefaultContentLocale outside ContentLocales included.
	panel.DefaultContentLocale = "de"
	save(testkit.Bag{"en": "Home"}).AssertNotified("en/de")
	panel.ContentLocales = nil
	save(testkit.Bag{"en": "Home"}).AssertNotified("en/de")

	readErr = errors.New("languages table unreachable")
	panels.Page("post").AssertStatus(500)
	// An error page needs no content locales: its 404 stays a 404.
	panels.Page("missing").AssertStatus(404)
}
