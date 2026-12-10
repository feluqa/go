package layout_test

import (
	"slices"
	"testing"

	"go.feluqa.numerimondes.com/panel/dsl/layout"
)

func TestSectionUsesHostVisibilityAndRequestMetadata(t *testing.T) {
	renderer := layout.Renderer[string]{
		Include: func(ctx string, child any) bool { return child == ctx },
		Render: func(_ string, kind string, options map[string]any, _ string, meta map[string]any) (any, error) {
			if kind != "section" || meta["disabled"] != true {
				t.Fatalf("kind = %q, meta = %v", kind, meta)
			}
			return options, nil
		},
	}
	section := layout.NewSection[string, string](renderer, []any{"body"}).
		Actions("viewer", "editor").
		DisabledUsing(func(role string) bool { return role == "viewer" })
	wired, err := section.Wire("viewer")
	if err != nil {
		t.Fatal(err)
	}
	options := wired.(map[string]any)
	if got := options["actions"].([]any); !slices.Equal(got, []any{"viewer"}) {
		t.Errorf("actions = %v, want only the viewer action", got)
	}
	if got := options["children"].([]any); !slices.Equal(got, []any{"body"}) {
		t.Errorf("children = %v, want the section body", got)
	}
}
