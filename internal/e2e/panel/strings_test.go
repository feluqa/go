package panel_test

import actionview "go.feluqa.numerimondes.com/panel/dsl/actions"
import pagebuilder "go.feluqa.numerimondes.com/panel/page"
import "go.feluqa.numerimondes.com/panel/dsl/wire"
import (
	actionspkg "go.feluqa.numerimondes.com/actions"
	formspkg "go.feluqa.numerimondes.com/forms"
	"strings"
	"testing"

	"go.laravel.com/web"

	panelpkg "go.feluqa.numerimondes.com/panel"
	testkit "go.feluqa.numerimondes.com/testkit"
)

// stringsPanel serves one page at labels/{lang}: the path picks the user's UI
// locale, so requests in two languages hit the same panel side by side.
func stringsPanel() *panelpkg.Panel {
	return &panelpkg.Panel{
		Prefix: "/panel", Locales: []string{"uk", "en"}, Locale: "en",
		NavigationGroups: []pagebuilder.NavGroup{{Key: "content", Label: "post.group", Description: "post.group_help", Sections: [][2]string{{"posts", "post.section"}}}},
		User: func(r *web.Request) any {
			for _, part := range strings.Split(r.URL.Path, "/") {
				if part == "uk" || part == "en" || part == "de" {
					return part
				}
			}

			return nil
		},
		UserLocale:     func(user any) string { return user.(string) },
		OnLocaleChange: func(*web.Request, any, string) error { return nil },
		Abilities:      panelpkg.Abilities{},
		Strings: map[string]map[string]string{
			"en": {"post.title": "Title", "post.help": "Shown in the menu", "post.main": "Main", "post.draft": "Draft", "post.status": "Status", "post.page": "Post", "post.group": "Content", "post.group_help": "What visitors read", "post.section": "Posts", "post.tab": "Writing", "post.publish": "Publish", "post.confirm": "Publish now?", "post.placeholder": "Say it short"},
			"uk": {"post.title": "Заголовок", "post.help": "Видно в меню", "post.main": "Основне", "post.draft": "Чернетка", "post.status": "Статус", "post.page": "Допис", "post.group": "Вміст", "post.group_help": "Що читають відвідувачі", "post.section": "Дописи", "post.tab": "Текст", "post.publish": "Опублікувати", "post.confirm": "Опублікувати зараз?", "post.placeholder": "Коротко"},
		},
		Pages: []*pagebuilder.Page{{
			// a page in the sidebar, under a group with a section
			Path: "posts", Title: "post.page", Nav: &pagebuilder.NavEntry{Group: "content", Section: "posts"},
			View: func(s *pagebuilder.PageBuilder, _ *pagebuilder.PageCtx) (wire.Node, error) { return s.Stack(), nil },
		}, {
			Path: "labels/{lang}", Title: "post.page",
			View: func(s *pagebuilder.PageBuilder, _ *pagebuilder.PageCtx) (wire.Node, error) {
				form := s.Form("post",
					s.Section(
						s.Text("title").Label("post.title").HelperText("post.help").Required(),
						s.Select("status").Label("post.status").Options(formspkg.Opt("draft", "post.draft"), formspkg.Opt("live", "Live")),
						s.Text("note").Label("A plain label").Placeholder("post.placeholder"),
					).Title("post.main"),
					s.Tabs(s.Tab("post.tab").Children(s.ActionsRow(
						s.Action("publish").Label("post.publish").Confirm("post.confirm").Handle(func(*actionview.ActionCtx) (actionspkg.Outcome, error) { return nil, nil }),
					))),
				).Record(map[string]any{"title": "post.title", "note": "post.help"}).OnSubmit(func(*actionview.ActionCtx, map[string]any) (actionspkg.Outcome, error) { return nil, nil })

				return form, nil
			},
		}},
	}
}

// node finds the first node of kind (and name) in a wire tree.
func node(tree any, kind, name string) map[string]any {
	switch v := tree.(type) {
	case map[string]any:
		if v["kind"] == kind && (name == "" || v["name"] == name) {
			return v
		}
		for _, child := range v {
			if found := node(child, kind, name); found != nil {
				return found
			}
		}
	case []any:
		for _, child := range v {
			if found := node(child, kind, name); found != nil {
				return found
			}
		}
	}

	return nil
}

func options(n map[string]any) map[string]any { o, _ := n["options"].(map[string]any); return o }

func TestHostStringsShowInTheRequestsLanguage(t *testing.T) {
	client := install(t, stringsPanel())
	for _, tc := range []struct {
		lang, page, title, help, main, draft string
		rest                                 []string
	}{
		{"uk", "Допис", "Заголовок", "Видно в меню", "Основне", "Чернетка", []string{"Коротко", "Текст", "Опублікувати", "Опублікувати зараз?", "Вміст", "Що читають відвідувачі", "Дописи"}},
		{"en", "Post", "Title", "Shown in the menu", "Main", "Draft", []string{"Say it short", "Writing", "Publish", "Publish now?", "Content", "What visitors read", "Posts"}},
		// a UI locale without a dictionary falls back to Panel.Locale's (en),
		// not to the first UI locale (uk)
		{"de", "Post", "Title", "Shown in the menu", "Main", "Draft", []string{"Say it short", "Writing", "Publish now?", "Content", "Posts"}},
	} {
		t.Run(tc.lang, func(t *testing.T) {
			t.Parallel()
			for range 20 {
				page := testkit.New(t, client.Client, "/panel").Page("labels/{lang}", testkit.Params{"lang": tc.lang}).AssertOK().AssertTitle(tc.page)
				tree := page.Response().JSON
				title := options(node(tree, "text", "title"))
				if title["label"] != tc.title || title["helperText"] != tc.help {
					t.Fatalf("%s: title field label %v, helper %v", tc.lang, title["label"], title["helperText"])
				}
				if got := options(node(tree, "section", ""))["title"]; got != tc.main {
					t.Fatalf("%s: section title %v", tc.lang, got)
				}
				opts, _ := options(node(tree, "select", "status"))["options"].([]any)
				if first, _ := opts[0].(map[string]any); first["label"] != tc.draft {
					t.Fatalf("%s: option label %v", tc.lang, first["label"])
				}
				if second, _ := opts[1].(map[string]any); second["label"] != "Live" {
					t.Fatalf("%s: a plain option label changed to %v", tc.lang, second["label"])
				}
				if got := options(node(tree, "text", "note"))["label"]; got != "A plain label" {
					t.Fatalf("%s: a plain label changed to %v", tc.lang, got)
				}
				// every other host text: placeholder, tab, action and its confirm, nav
				body := page.Response().Body
				for _, key := range []string{"post.placeholder", "post.tab", "post.publish", "post.confirm", "post.group", "post.group_help", "post.section", "post.page"} {
					if strings.Contains(body, `"`+key+`"`) {
						t.Fatalf("%s: %s is shown as a key", tc.lang, key)
					}
				}
				for _, text := range tc.rest {
					if !strings.Contains(body, `"`+text+`"`) {
						t.Fatalf("%s: %q is missing", tc.lang, text)
					}
				}
				page.AssertFieldValue("title", "post.title").AssertFieldValue("note", "post.help")
			}
		})
	}
}

// A validation error names the field by its translated label. The errors
// travel through the session, which the test client shares, so one at a time.
func TestAValidationErrorNamesTheFieldInTheRequestsLanguage(t *testing.T) {
	client := install(t, stringsPanel())
	for lang, want := range map[string]string{"uk": "Заголовок", "en": "Title"} {
		page := testkit.New(t, client.Client, "/panel").Page("labels/{lang}", testkit.Params{"lang": lang})
		errs := page.Form("post").Fill(testkit.Bag{"title": ""}).Submit().Errors()
		if len(errs["title"]) == 0 || !strings.Contains(errs["title"][0], want) {
			t.Fatalf("%s: the error is %v, want it to name %q", lang, errs["title"], want)
		}
	}
}
