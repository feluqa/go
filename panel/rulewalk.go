package panel

import (
	formspkg "go.feluqa.numerimondes.com/forms"
	"maps"
)

// CollectRules is the validation rules a form's fields declare: repeater rows as
// parent.*.child, translatable fields as field.locale.
func CollectRules(ctx *Ctx, nodes []any) map[string][]string {
	rules := map[string][]string{}
	for key, field := range FieldsByKey(nodes, "") {
		maps.Copy(rules, fieldRules(ctx, field, key))
	}

	return rules
}

// CollectAttributes is key → label for every labelled field, keyed as CollectRules keys it.
func CollectAttributes(ctx *Ctx, nodes []any) map[string]string {
	return attributesUnder(ctx, nodes, "")
}

func attributesUnder(ctx *Ctx, nodes []any, prefix string) map[string]string {
	out := map[string]string{}
	for _, field := range SubmittedFields(nodes) {
		maps.Copy(out, attributesOf(ctx, field, prefix+field.FieldName()))
	}

	return out
}

func attributesOf(ctx *Ctx, field Field, key string) map[string]string {
	core := field.core()
	label := ctx.Text(core.LabelText())
	own := map[string]string{}
	if label != "" {
		if core.IsTranslatable() {
			// the locale map's own key: "must be an array" names the field too.
			own[key] = label
			for _, locale := range ctx.ContentLocales {
				own[key+"."+locale] = label + " (" + locale + ")"
			}
		} else {
			own[key] = label
		}
	}
	out := map[string]string{}
	if rows := core.childFields(); len(rows) > 0 {
		maps.Copy(out, attributesUnder(ctx, rows, key+".*."))
	}
	if isMultipleField(field) || isListField(field) {
		for k, v := range own {
			out[k+".*"] = v
		}
	}
	maps.Copy(out, own)

	return out
}

func isMultipleField(field Field) bool {
	switch field.(type) {
	case *SelectField, *UploadField:
		return field.core().opts["multiple"] == true
	}

	return false
}

// isListField is a value checked per element under key.*: a checkbox list, or
// a multiple select / toggle buttons.
func isListField(field Field) bool {
	switch field.(type) {
	case *CheckboxListField:
		return true
	case *SelectField, *ToggleButtonsField:
		return field.core().opts["multiple"] == true
	}

	return false
}

// FieldsByKey is every field a form submits, keyed by its rule key (rows as key.*.child).
func FieldsByKey(nodes []any, prefix string) map[string]Field {
	out := map[string]Field{}
	for _, field := range SubmittedFields(nodes) {
		key := prefix + field.FieldName()
		out[key] = field
		if !field.core().IsTranslatable() {
			maps.Copy(out, FieldsByKey(field.core().childFields(), key+".*."))
		}
	}

	return out
}

// SubmittedFields are the fields a form submits, in order: layout walked through,
// a container field as one entry.
func SubmittedFields(nodes []any) []Field {
	return topLevelFields(nodes)
}

func fieldRules(ctx *Ctx, field Field, key string) map[string][]string {
	core := field.core()
	if core.IsTranslatable() {
		return translatableRules(ctx, field, key)
	}
	if up, ok := field.(*UploadField); ok {
		return uploadRules(up, key, core.RuleList())
	}
	entries := withOptionsRule(core, core.RuleList())
	if isListField(field) {
		// A checkbox list / toggle buttons splits only when its options imply `in`:
		// its declared rules otherwise keep applying to the whole value.
		if _, isSelect := field.(*SelectField); isSelect || len(entries) > len(core.RuleList()) {
			return formspkg.SplitRules(key, entries, nil)
		}
	}
	if len(entries) == 0 {
		entries = []string{"nullable"}
	}

	return map[string][]string{key: entries}
}

func translatableRules(ctx *Ctx, field Field, key string) map[string][]string {
	core := field.core()
	rules := map[string][]string{key: {"nullable", "array"}}
	fallback := ctx.DefaultLocale()
	for _, locale := range ctx.ContentLocales {
		entries, ok := core.localeRules[locale]
		if !ok {
			entries = nil
			if locale == fallback {
				entries = core.RuleList()
			}
			if len(entries) == 0 {
				entries = []string{"nullable"}
			}
		}
		if up, isUpload := field.(*UploadField); isUpload {
			maps.Copy(rules, uploadRules(up, key+"."+locale, entries))
		} else {
			rules[key+"."+locale] = entries
		}
	}

	return rules
}

func uploadRules(field *UploadField, key string, entries []string) map[string][]string {
	maxFiles, _ := field.opts["maxFiles"].(int)
	return formspkg.UploadRules(key, entries, field.IsMultiple(), maxFiles)
}

func withOptionsRule(core *fieldCore, rules []string) []string {
	options, fixed := core.opts["options"].([]any)
	return formspkg.WithOptionsRule(core.kind, options, rules, fixed, core.anyValue, core.opts["async"] == true)
}
