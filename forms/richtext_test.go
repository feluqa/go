package forms

import (
	"strings"
	"testing"
)

func TestRichtextSchemaRejectsUnknownNodes(t *testing.T) {
	doc := map[string]any{"root": map[string]any{
		"type": "root", "children": []any{map[string]any{"type": "table"}},
		"format": "", "indent": 0, "direction": nil,
	}}
	if err := AssertRichtextDocument("body", doc); err == nil || !strings.Contains(err.Error(), `unknown richtext node "table"`) {
		t.Fatalf("AssertRichtextDocument() = %v", err)
	}
	if len(RichtextNodeTypes()) == 0 {
		t.Fatal("RichtextNodeTypes() must expose the registered kinds")
	}
}
