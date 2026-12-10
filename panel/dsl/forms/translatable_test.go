package forms

import "go.feluqa.numerimondes.com/panel/request"
import (
	"encoding/json"
	formspkg "go.feluqa.numerimondes.com/forms"
	"reflect"
	"testing"
)

type titles map[string]string

type jsonColumn[T any] struct{ V T }

func (j jsonColumn[T]) MarshalJSON() ([]byte, error) { return json.Marshal(j.V) }

func TestTranslatableRecordsOpenFromAnyStringKeyedMap(t *testing.T) {
	ctx := request.NewCtx(nil)
	ctx.ContentLocales = []string{"en", "uk"}

	children := []any{NewText("title").Translatable()}
	want := map[string]any{"en": "Hello", "uk": "Привіт"}
	var missing *jsonColumn[titles]
	for name, value := range map[string]any{
		"map[string]any":    map[string]any{"en": "Hello", "uk": "Привіт"},
		"map[string]string": map[string]string{"en": "Hello", "uk": "Привіт"},
		"named map":         titles{"en": "Hello", "uk": "Привіт"},
		"JSON wrapper":      jsonColumn[titles]{V: titles{"en": "Hello", "uk": "Привіт"}},
		"JSON pointer":      &jsonColumn[titles]{V: titles{"en": "Hello", "uk": "Привіт"}},
	} {
		got := normalizeTranslatable(ctx, map[string]any{"title": value}, children)["title"]
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %#v", name, got)
		}
	}
	scalar := normalizeTranslatable(ctx, map[string]any{"title": "SingleLanguage"}, children)["title"]
	if !reflect.DeepEqual(scalar, map[string]any{"en": "SingleLanguage", "uk": nil}) {
		t.Errorf("a single-locale scalar lands in the default locale, got %#v", scalar)
	}
	if got := normalizeTranslatable(ctx, map[string]any{"title": missing}, children)["title"]; got != missing {
		t.Errorf("a typed nil stays empty, got %#v", got)
	}
}

// A key for a locale the site does not edit passes and is handed on, so
// the save keeps that translation; a key that is no locale code is dropped.
func TestAnInactiveLocaleIsAcceptedAndKept(t *testing.T) {
	ctx := request.NewCtx(nil)
	ctx.ContentLocales = []string{"uk"}

	rules := CollectRules(ctx, []any{
		NewText("title").Translatable().Required(),
		NewRepeater("rows").Set("fields", []any{NewText("h").Translatable()}),
		NewKeyvalue("meta"),
	})
	out, errs, err := formspkg.Validate(ctx, map[string]any{
		"title": map[string]any{"en": "Home", "uk": "Головна", "<b>": "junk", "fr": map[string]any{"x": "an object"}},
		"rows":  []any{map[string]any{"h": map[string]any{"en": "Hi", "uk": "Привіт"}}},
		"meta":  map[string]any{"a": "1"},
	}, rules, formspkg.ValidateOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(errs) != 0 {
		t.Fatalf("a stored locale the site does not have refused the field: %v", errs)
	}
	if want := map[string]any{"en": "Home", "uk": "Головна"}; !reflect.DeepEqual(out["title"], want) {
		t.Errorf("validated title = %#v, want %#v", out["title"], want)
	}
	if want := []any{map[string]any{"h": map[string]any{"en": "Hi", "uk": "Привіт"}}}; !reflect.DeepEqual(out["rows"], want) {
		t.Errorf("validated rows = %#v, want %#v", out["rows"], want)
	}
	if want := map[string]any{"a": "1"}; !reflect.DeepEqual(out["meta"], want) {
		t.Errorf("validated meta = %#v", out["meta"])
	}
}

func TestASelectRequiredOnlyUnderAConditionAcceptsNull(t *testing.T) {
	ctx := request.NewCtx(nil)

	rules := CollectRules(ctx, []any{
		NewSelect("subtype").Options(formspkg.Opt("case", "Case"), formspkg.Opt("publication", "Publication")),
		NewSelect("kind").Options(formspkg.Opt("article", "Article"), formspkg.Opt("news", "News")).Rules("required_if:subtype,publication"),
	})
	for name, tc := range map[string]struct {
		data map[string]any
		fail bool
	}{
		"other subtype, null":    {map[string]any{"subtype": "case", "kind": nil}, false},
		"its subtype, null":      {map[string]any{"subtype": "publication", "kind": nil}, true},
		"its subtype, a stray":   {map[string]any{"subtype": "publication", "kind": "blog"}, true},
		"its subtype, an option": {map[string]any{"subtype": "publication", "kind": "news"}, false},
	} {
		_, errs, err := formspkg.Validate(ctx, tc.data, rules, formspkg.ValidateOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if (len(errs["kind"]) > 0) != tc.fail {
			t.Errorf("%s: errors %v", name, errs)
		}
	}
}
