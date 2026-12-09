package panel

import (
	"strings"
	"testing"
)

func TestRichtextDocumentsAreCheckedBeforeStoring(t *testing.T) {
	ok := map[string]any{"root": map[string]any{"type": "root", "children": []any{
		map[string]any{"type": "paragraph", "children": []any{
			map[string]any{"type": "text", "text": "Hi", "format": 0, "detail": 0, "mode": "normal", "style": ""},
		}, "format": "", "indent": 0, "direction": nil},
	}, "format": "", "indent": 0, "direction": nil}}
	if err := assertRichtextDocument("body", ok); err != nil {
		t.Fatalf("valid document refused: %v", err)
	}
	if err := assertRichtextDocument("body", nil); err != nil {
		t.Fatalf("an empty editor is fine: %v", err)
	}
	cases := map[string]any{
		"must be a Lexical editor state":                    "plain text",
		`unknown richtext node "table"`:                     map[string]any{"root": map[string]any{"type": "root", "children": []any{map[string]any{"type": "table"}}, "format": "", "indent": 0, "direction": nil}},
		`node "paragraph" at root.children[0] needs format`: map[string]any{"root": map[string]any{"type": "root", "children": []any{map[string]any{"type": "paragraph", "children": []any{}}}, "format": "", "indent": 0, "direction": nil}},
	}
	for want, doc := range cases {
		err := assertRichtextDocument("body", doc)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want %q, got %v", want, err)
		}
	}
}

func TestRemoteReferencesMustMatchTheFieldShape(t *testing.T) {
	ref := map[string]any{"url": "https://example.com/a.png"}
	for _, c := range []struct {
		value                  any
		multiple, translatable bool
		want                   bool
	}{
		{ref, false, false, true},
		{ref, true, false, false},
		{[]any{ref, "kept/path.png"}, true, false, true},
		{map[string]any{"en": ref}, false, true, true},
		{map[string]any{"en": ref}, false, false, false},
		{map[string]any{"url": "x", "size": "1"}, false, false, false},
	} {
		if got := placed(c.value, c.multiple, c.translatable); got != c.want {
			t.Errorf("placed(%v, multiple=%v, translatable=%v) = %v", c.value, c.multiple, c.translatable, got)
		}
	}
	if !isRemote(ref) || isRemote(map[string]any{"url": "x", "size": "1"}) {
		t.Error("isRemote takes only url and name")
	}
}

func TestAFileFieldMayKeepItsStoredEntriesBesideNewURLs(t *testing.T) {
	stored := []any{"a.png", "b.png"}
	ref := map[string]any{"url": "https://example.com/c.png"}
	if !unchangedFile([]any{"a.png", "b.png", ref}, stored, true) {
		t.Error("appending a {url} keeps the stored entries")
	}
	if unchangedFile([]any{"a.png"}, stored, true) {
		t.Error("dropping a stored entry is a change")
	}
	if unchangedFile("c.png", "a.png", true) {
		t.Error("swapping a path is a change")
	}
	if !unchangedFile(12, "12", false) {
		t.Error(`a stored 12 matches "12"`)
	}
}
