package forms

import (
	"maps"
	"strconv"
)

// RuleField is the part of a field builder rule collection reads: its kind,
// label, declared rules and choice options. Field builders stay in the
// assembling package; this interface keeps rule derivation beside the rule
// helpers it composes.
type RuleField interface {
	FieldKind() string
	LabelText() string
	IsTranslatable() bool
	InputMultiple() bool
	AllowsAnyValue() bool
	RuleList() []string
	RulesByLocale() map[string][]string
	Option(key string) any
}

// RuleContext is the request view rule collection needs: Context plus the
// host's default locale and localized text.
type RuleContext interface {
	Context
	FormDefaultLocale() string
	FormText(text string) string
}

// FieldRules derives a field's validation rules under its rule key: upload
// fields take string and maxFiles rules, fixed-choice fields the `in`
// allowlist their options imply, list fields split per element, and a
// translatable field rules per locale.
func FieldRules(ctx RuleContext, field RuleField, key string) map[string][]string {
	if field.IsTranslatable() {
		return translatableRules(ctx, field, key)
	}
	if field.FieldKind() == "upload" {
		return uploadRules(field, key, field.RuleList())
	}
	entries := withOptionsRule(field, field.RuleList())
	if isListField(field) {
		// A checkbox list / toggle buttons splits only when its options imply `in`:
		// its declared rules otherwise keep applying to the whole value.
		if field.FieldKind() == "select" || len(entries) > len(field.RuleList()) {
			return SplitRules(key, entries, nil)
		}
	}
	if field.FieldKind() == "repeater" {
		if len(entries) == 0 {
			entries = []string{"nullable"}
		}
		entries = append(entries, "array")
		for _, limit := range []struct{ option, rule string }{{"minItems", "min"}, {"maxItems", "max"}} {
			if n, ok := field.Option(limit.option).(int); ok {
				entries = append(entries, limit.rule+":"+strconv.Itoa(n))
			}
		}
	}
	if len(entries) == 0 {
		entries = []string{"nullable"}
	}

	return map[string][]string{key: entries}
}

func translatableRules(ctx RuleContext, field RuleField, key string) map[string][]string {
	rules := map[string][]string{key: {"nullable", "array"}}
	fallback := ctx.FormDefaultLocale()
	for _, locale := range ctx.FormContentLocales() {
		entries, ok := field.RulesByLocale()[locale]
		if !ok {
			entries = nil
			if locale == fallback {
				entries = field.RuleList()
			}
			if len(entries) == 0 {
				entries = []string{"nullable"}
			}
		}
		if field.FieldKind() == "upload" {
			maps.Copy(rules, uploadRules(field, key+"."+locale, entries))
		} else {
			rules[key+"."+locale] = entries
		}
	}

	return rules
}

func uploadRules(field RuleField, key string, entries []string) map[string][]string {
	maxFiles, _ := field.Option("maxFiles").(int)
	return UploadRules(key, entries, field.InputMultiple(), maxFiles)
}

func withOptionsRule(field RuleField, rules []string) []string {
	options, fixed := field.Option("options").([]any)
	return WithOptionsRule(field.FieldKind(), options, rules, fixed, field.AllowsAnyValue(), field.Option("async") == true)
}

// isListField is a value checked per element under key.*: a checkbox list, or
// a multiple select / toggle buttons.
func isListField(field RuleField) bool {
	switch field.FieldKind() {
	case "checkboxlist":
		return true
	case "select", "togglebuttons":
		return field.InputMultiple()
	}

	return false
}

// isMultipleField is a value checked as one list under key.*: a multiple
// select or upload.
func isMultipleField(field RuleField) bool {
	switch field.FieldKind() {
	case "select", "upload":
		return field.InputMultiple()
	}

	return false
}

// FieldAttributes is key → label for one field under its rule key, keyed as
// FieldRules keys its rules: a translatable field once per locale, a list
// field also under the per-element key.* form.
func FieldAttributes(ctx RuleContext, field RuleField, key string) map[string]string {
	own := map[string]string{}
	label := ctx.FormText(field.LabelText())
	if label != "" {
		if field.IsTranslatable() {
			// the locale map's own key: "must be an array" names the field too.
			own[key] = label
			for _, locale := range ctx.FormContentLocales() {
				own[key+"."+locale] = label + " (" + locale + ")"
			}
		} else {
			own[key] = label
		}
	}
	out := map[string]string{}
	if isMultipleField(field) || isListField(field) {
		for k, v := range own {
			out[k+".*"] = v
		}
	}
	maps.Copy(out, own)

	return out
}
