package content

import (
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
		"contact.html": {Data: []byte(`<x-page title='{"en":"Contact","fr":"Contact"}'><p>{{__t ` + "`{\"en\":\"Hello\",\"fr\":\"Bonjour\"}`" + `}}</p></x-page>`)},
	}
	if _, err := Build(files, Config{DefaultLocale: "en", Locales: []string{"en", "fr"}}); err != nil {
		t.Fatalf("JSON translation in Go template should parse: %v", err)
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
