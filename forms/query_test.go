package forms

import (
	"net/url"
	"reflect"
	"testing"
)

func TestParseQueryBracketedValuesAndUnsafeKeys(t *testing.T) {
	got := ParseQuery(url.Values{
		"filters[status][]":   {"open", "closed"},
		"rows[][title]":       {"first", "second"},
		"__proto__[polluted]": {"no"},
		"safe[constructor]":   {"no"},
	})
	want := map[string]any{
		"filters": map[string]any{"status": []any{"open", "closed"}},
		"rows":    []any{map[string]any{"title": "first"}, map[string]any{"title": "second"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseQuery() = %#v, want %#v", got, want)
	}
}
