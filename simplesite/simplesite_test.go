package simplesite

import (
	"testing"
	"testing/fstest"

	"feluqa/content"
)

func TestLocaleDestinationSupportsHomepage(t *testing.T) {
	files := fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte(`<x-page title='{"en":"Home","fr":"Accueil"}'><main>Home</main></x-page>`)},
	}
	index, err := content.Build(files, content.Config{DefaultLocale: "en", Locales: []string{"en", "fr"}})
	if err != nil {
		t.Fatal(err)
	}
	location, err := LocaleDestination(index, LocaleChange{Page: "", Locale: "fr"})
	if err != nil {
		t.Fatal(err)
	}
	if location != "/" {
		t.Fatalf("expected language-neutral home route /, got %q", location)
	}
}
