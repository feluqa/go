package components

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestDiscoverAndCompileComponentTags(t *testing.T) {
	library, err := Discover(Source{
		Namespace: "site",
		Files: fstest.MapFS{
			"label.go.html": {Data: []byte(`{{$text := .Something | default ""}}<div {{merge .Attrs (dict)}}>{{$text}}{{.Slot}}</div>`)},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	compiled, err := library.Compile(`<x-site:label something="hello" class="wide"><strong>slot</strong></x-site:label>`)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`component "site::label.go"`, `componentBag "Something" "hello"`, `componentBag "class" "wide"`, `<strong>slot</strong>`} {
		if !strings.Contains(compiled, want) {
			t.Errorf("compiled component is missing %q: %s", want, compiled)
		}
	}
}

func TestCompileRejectsUnknownComponentsAndMalformedExpressions(t *testing.T) {
	library, err := Discover(Source{
		Namespace: "site",
		Files:     fstest.MapFS{"item.go.html": {Data: []byte(`{{.Name}}`)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, source := range []string{
		`<x-site:missing></x-site:missing>`,
		`<x-site:item name="before {{.Name}} after"></x-site:item>`,
		`<x-site:item name="open">`,
	} {
		if _, err := library.Compile(source); err == nil {
			t.Errorf("invalid component source was accepted: %s", source)
		}
	}
}
