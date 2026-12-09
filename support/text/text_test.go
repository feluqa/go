package text

import "testing"

func TestTranslateOptionsOnlyChangesDisplayText(t *testing.T) {
	options := map[string]any{
		"label":   "Name",
		"value":   "Name",
		"confirm": map[string]any{"title": "Delete?"},
		"options": []any{map[string]any{"label": "One", "value": "One"}},
	}
	TranslateOptions(options, func(value string) string { return "translated:" + value })
	if options["label"] != "translated:Name" || options["value"] != "Name" {
		t.Fatalf("root values: %#v", options)
	}
	if got := options["confirm"].(map[string]any)["title"]; got != "translated:Delete?" {
		t.Fatalf("nested title: %#v", got)
	}
	choice := options["options"].([]any)[0].(map[string]any)
	if choice["label"] != "translated:One" || choice["value"] != "One" {
		t.Fatalf("choice values: %#v", choice)
	}
}
