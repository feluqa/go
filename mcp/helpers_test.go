package mcp

import (
	"errors"
	"strings"
	"testing"
)

func TestPanelToolSchemas(t *testing.T) {
	tools := PanelTools()
	if len(tools) != 3 {
		t.Fatalf("PanelTools() has %d tools, want 3", len(tools))
	}
	for index, name := range []string{"search", "query", "execute"} {
		tool, ok := tools[index].(map[string]any)
		if !ok || tool["name"] != name || tool["inputSchema"] == nil {
			t.Fatalf("PanelTools()[%d] = %#v, want %q schema", index, tools[index], name)
		}
	}
}

func TestRouteParamsAndFillPath(t *testing.T) {
	params, err := RouteParams("posts/{post}/comments/{comment}", map[string]any{"post": 12, "comment": "a/b"})
	if err != nil {
		t.Fatal(err)
	}
	if got := FillPath("posts/{post}/comments/{comment}", params); got != "posts/12/comments/a%2Fb" {
		t.Fatalf("FillPath() = %q", got)
	}
	if _, err := RouteParams("posts/{post}", nil); err == nil {
		t.Fatal("RouteParams accepted a missing required value")
	} else {
		var message Message
		if !strings.Contains(err.Error(), "needs params") || !errors.As(err, &message) {
			t.Fatalf("missing parameter error = %v", err)
		}
	}
}

func TestValuesAtExpandsRepeatedFields(t *testing.T) {
	input := map[string]any{"items": []any{map[string]any{"file": "a"}, map[string]any{"file": "b"}}}
	got := ValuesAt("items.*.file", input)
	if len(got) != 2 || got[0].Path != "items.0.file" || got[0].Value != "a" || got[1].Path != "items.1.file" || got[1].Value != "b" {
		t.Fatalf("ValuesAt() = %#v", got)
	}
}
