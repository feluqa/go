package i18n

import (
	"context"
	"html/template"
	"strings"
	"testing"
)

func TestTranslateJSONAllowsGoFormatterLineWrapping(t *testing.T) {
	source := `{"en":"Move with purpose.","fr":"Avancez avec
		intention."}`
	if got := TranslateJSON(source, "fr", nil); got != "Avancez avec intention." {
		t.Fatalf("TranslateJSON() = %q", got)
	}
}

func TestTranslatePluralJSON(t *testing.T) {
	source := `{"en.one":"{count} item","en.other":"{count} items","fr.one":"{count} élément","fr.other":"{count} éléments"}`
	if got := TranslatePluralJSON(source, "fr", 2); got != "2 éléments" {
		t.Fatalf("TranslatePluralJSON() = %q", got)
	}
}

func TestPluralCategoriesForEnglishAndFrench(t *testing.T) {
	cases := []struct {
		locale   string
		count    int64
		category string
	}{
		{"en", 0, "other"},
		{"en", 1, "one"},
		{"en", 2, "other"},
		{"en", 1_000_000, "other"},
		{"fr", 0, "one"},
		{"fr", 1, "one"},
		{"fr", 2, "other"},
		{"fr", 1_000_000, "many"},
	}
	for _, test := range cases {
		if got := PluralCategory(test.locale, test.count); got != test.category {
			t.Errorf("PluralCategory(%q, %d) = %q; want %q", test.locale, test.count, got, test.category)
		}
	}
}

func TestTemplateFunctionsRenderInlineJSONAndPluralMessages(t *testing.T) {
	functions := ViewFuncs(WithLocale(context.Background(), "fr"))
	source := `{{t "{\"en\":\"Hello\",\"fr\":\"Bonjour\"}"}}|{{tn "{\"en.one\":\"{count} item\",\"en.other\":\"{count} items\",\"fr.one\":\"{count} article\",\"fr.other\":\"{count} articles\"}" 2}}`
	parsed, err := template.New("inline-translations").Funcs(functions).Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	var output strings.Builder
	if err := parsed.Execute(&output, nil); err != nil {
		t.Fatal(err)
	}
	if got, want := output.String(), "Bonjour|2 articles"; got != want {
		t.Fatalf("template output = %q; want %q", got, want)
	}
}
