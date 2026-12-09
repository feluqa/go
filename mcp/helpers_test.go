package mcp

import (
	"errors"
	"strings"
	"testing"

	"go.feluqa.numerimondes.com/actions"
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

func TestValidateNeeds(t *testing.T) {
	err := ValidateNeeds("posts:update", []actions.Need{actions.NeedForm, actions.NeedRow}, map[string]any{"row": map[string]any{"_key": "7"}})
	if err == nil || !strings.Contains(err.Error(), "needs form") {
		t.Fatalf("missing form error = %v", err)
	}
	if err := ValidateNeeds("posts:update", []actions.Need{actions.NeedRow}, map[string]any{"row": map[string]any{"_key": 7.0}}); err != nil {
		t.Fatalf("valid row key refused: %v", err)
	}
	if !IsRowKey(float64(7)) || IsRowKey(float64(7.5)) || IsRowKey(true) {
		t.Fatal("IsRowKey accepted an invalid row key")
	}
	keys := SelectionKeys([]any{"7", "01", "-2", "x"})
	if keys[0] != float64(7) || keys[1] != "01" || keys[2] != float64(-2) || keys[3] != "x" {
		t.Fatalf("SelectionKeys() = %#v", keys)
	}
}
