package text

// TranslateOptions replaces display text in a serialized option map while
// leaving form values and record data untouched.
func TranslateOptions(options map[string]any, translate func(string) string) {
	if translate == nil {
		return
	}
	translateKeys(translate, options)
	for _, key := range textMaps {
		if nested, ok := options[key].(map[string]any); ok {
			translateKeys(translate, nested)
		}
	}
	if list, ok := options["options"].([]any); ok {
		for _, item := range list {
			if choice, ok := item.(map[string]any); ok {
				translateKeys(translate, choice)
			}
		}
	}
}

var textKeys = []string{"label", "helperText", "placeholder", "searchPlaceholder", "tooltip", "title", "heading", "description"}
var textMaps = []string{"confirm", "spec", "emptyState"}

func translateKeys(translate func(string) string, in map[string]any) {
	for _, key := range textKeys {
		if value, ok := in[key].(string); ok {
			in[key] = translate(value)
		}
	}
}
