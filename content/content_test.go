package content

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestPhysicalPagesAndDisabledPages(t *testing.T) {
	files := fstest.MapFS{
		"index.html":             {Data: []byte(`<x-page title='{"en":"Home"}'><h1>Home</h1></x-page>`)},
		"legal.html":             {Data: []byte(`<x-page title='{"en":"Legal"}'><h1>Legal</h1></x-page>`)},
		"hidden.disabled.html":   {Data: []byte("this must not be parsed")},
		"collection/legal.en.md": {Data: []byte("---\ntitle: Legal record\n---\n\n# Record")},
	}
	index, err := Build(files, Config{DefaultLocale: "en", Locales: []string{"en", "fr"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := index.Page("/legal/"); !ok {
		t.Fatal("physical legal.html page was not discovered")
	}
	if _, ok := index.Page("/hidden/"); ok {
		t.Fatal("disabled physical page was discovered")
	}
	if _, ok := index.Page("/collection/legal/"); ok {
		t.Fatal("Markdown collection record became a page route")
	}
}

func TestJSONTranslationTemplateParses(t *testing.T) {
	files := fstest.MapFS{
		"contact.html": {Data: []byte(`<x-page title='{"en":"Contact","fr":"Contact"}'><p>{{t ` + "`{\"en\":\"Hello\",\"fr\":\"Bonjour\"}`" + `}}</p></x-page>`)},
	}
	if _, err := Build(files, Config{DefaultLocale: "en", Locales: []string{"en", "fr"}}); err != nil {
		t.Fatalf("JSON translation in Go template should parse: %v", err)
	}
}

func TestLocalizedRoutesRemainLanguageNeutral(t *testing.T) {
	files := fstest.MapFS{
		"contact.html": {Data: []byte(`<x-page title='{"en":"Contact","fr":"Contactez-nous"}'><p>{{t ` + "`" + `{"en":"Contact","fr":"Contactez-nous"}` + "`" + `}}</p></x-page>`)},
	}
	index, err := Build(files, Config{DefaultLocale: "en", Locales: []string{"en", "fr"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, locale := range []string{"en", "fr"} {
		route, ok := index.LocalizedRoute("contact", locale)
		if !ok || route != "/contact/" {
			t.Errorf("LocalizedRoute(contact, %s) = %q, %t; want /contact/", locale, route, ok)
		}
	}
	if _, ok := index.Page("/fr/contact/"); ok {
		t.Fatal("locale-prefixed route was registered")
	}
}

func TestLocaleSuffixedPageFilesAreRejected(t *testing.T) {
	files := fstest.MapFS{
		"contact.fr.html": {Data: []byte(`<x-page title='{"en":"Contact","fr":"Contact"}'><p>Contact</p></x-page>`)},
	}
	if _, err := Build(files, Config{DefaultLocale: "en", Locales: []string{"en", "fr"}}); err == nil {
		t.Fatal("locale-suffixed duplicate page files should be rejected")
	}
}

func TestCollectionMarkdownIsNotARoute(t *testing.T) {
	files := fstest.MapFS{
		"legal/privacy.en.md": {Data: []byte("---\ntitle: Privacy notice\n---\n\n## Privacy\n\nA notice.")},
	}
	collections, err := BuildCollections(files, Config{DefaultLocale: "en"})
	if err != nil {
		t.Fatal(err)
	}
	items := collections.For("legal", "en", "en")
	if len(items) != 1 || items[0].Title != "Privacy notice" {
		t.Fatalf("unexpected collection items: %#v", items)
	}
	if got := string(items[0].HTML); got == "" || got[0] != '<' {
		t.Fatalf("collection Markdown was not rendered: %q", got)
	}
}

func TestPageIndexHandlesFallbackDraftsAndDuplicateRoutes(t *testing.T) {
	files := fstest.MapFS{
		"about.html": {Data: []byte(`<x-page title='{"en":"About"}' group="navigation"><main>About</main></x-page>`)},
		"draft.html": {Data: []byte(`<x-page title='{"en":"Draft"}' draft="true"><main>Draft</main></x-page>`)},
	}
	index, err := Build(files, Config{DefaultLocale: "en", Locales: []string{"en", "fr"}})
	if err != nil {
		t.Fatal(err)
	}
	page, ok := index.Page("/about/")
	if !ok || page.Title != "About" {
		t.Fatalf("default page missing from index: %#v", page)
	}
	french, ok := index.LocalizedRoute("about", "fr")
	if !ok || french != "/about/" {
		t.Fatalf("fallback route = %q, %t", french, ok)
	}
	if _, ok := index.Page("/draft/"); ok {
		t.Fatal("draft page was registered")
	}

	duplicates := fstest.MapFS{
		"about.html":       {Data: []byte(`<x-page title="About">About</x-page>`)},
		"about/index.html": {Data: []byte(`<x-page title="About">About</x-page>`)},
	}
	if _, err := Build(duplicates, Config{DefaultLocale: "en"}); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("duplicate physical routes should fail at boot, got %v", err)
	}
}

func TestCollectionRejectsMalformedFrontMatterAndEscapesRawHTML(t *testing.T) {
	for _, source := range []string{
		"title: Missing opening delimiter\n---\nBody",
		"---\ntitle: Missing closing delimiter\nBody",
		"---\ntitle: One\ntitle: Two\n---\nBody",
		"---\ninvalid line\n---\nBody",
	} {
		_, err := BuildCollections(fstest.MapFS{"privacy.en.md": {Data: []byte(source)}}, Config{DefaultLocale: "en"})
		if err == nil {
			t.Errorf("malformed collection front matter was accepted: %q", source)
		}
	}

	collections, err := BuildCollections(fstest.MapFS{
		"privacy.en.md": {Data: []byte("---\ntitle: Privacy\n---\n\n<script>alert(1)</script>\n\nA notice.")},
	}, Config{DefaultLocale: "en"})
	if err != nil {
		t.Fatal(err)
	}
	output := string(collections.For("privacy", "en", "en")[0].HTML)
	if strings.Contains(output, "<script>") {
		t.Fatalf("raw HTML was not disabled: %s", output)
	}
}
