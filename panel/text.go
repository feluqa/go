package panel

/* Host texts (Panel.Strings) are translated as a node is serialized, so a
builder made without a request (NewS(nil)) still shows the request's
language. Only the display texts of the node itself are looked at, never its
data: a form value or a record that equals a key stays as stored. */

// textKeys are the node options that contain display text.
var textKeys = []string{"label", "helperText", "placeholder", "searchPlaceholder", "tooltip", "title", "heading", "description"}

// textMaps are the options whose own text keys are display text too: an
// action's confirm dialog and modal, a table's empty state.
var textMaps = []string{"confirm", "spec", "emptyState"}

func translateTexts(ctx *Ctx, options map[string]any) {
	if ctx == nil || len(ctx.Strings) == 0 {
		return
	}
	translateKeys(ctx, options)
	for _, key := range textMaps {
		if nested, ok := options[key].(map[string]any); ok {
			translateKeys(ctx, nested)
		}
	}
	// A static option list: its labels are code, as written by the host.
	if list, ok := options["options"].([]any); ok {
		for _, item := range list {
			if choice, ok := item.(map[string]any); ok {
				translateKeys(ctx, choice)
			}
		}
	}
}

func translateKeys(ctx *Ctx, in map[string]any) {
	for _, key := range textKeys {
		if text, ok := in[key].(string); ok {
			in[key] = ctx.Text(text)
		}
	}
}
