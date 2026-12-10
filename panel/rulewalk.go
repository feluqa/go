package panel

import (
	formspkg "go.feluqa.numerimondes.com/forms"
	supportformat "go.feluqa.numerimondes.com/support/format"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// fieldLevelRules apply to the whole list on `field`; the rest go to each `field.*` element.
var (
	fieldLevelRules    = []string{"nullable", "array", "min", "max", "size", "between", "present", "filled"}
	fieldLevelPrefixes = []string{"required", "missing", "prohibited"}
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
			return splitRules(key, entries, nil)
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
	if !field.IsMultiple() {
		if len(entries) == 0 {
			return map[string][]string{key: {"nullable", "string"}}
		}
		if formspkg.Contains(entries, "string") {
			return map[string][]string{key: entries}
		}

		return map[string][]string{key: append(append([]string{}, entries...), "string")}
	}
	hasMax := false
	for _, entry := range entries {
		if ruleName(entry) == "max" {
			hasMax = true
		}
	}
	all := append([]string{}, entries...)
	if maxFiles, ok := field.opts["maxFiles"].(int); ok && !hasMax {
		all = append(all, "max:"+strconv.Itoa(maxFiles))
	}
	rules := splitRules(key, all, []string{"string"})
	if _, ok := rules[key+".*"]; !ok {
		rules[key+".*"] = []string{"string"}
	}

	return rules
}

func splitRules(key string, entries, element []string) map[string][]string {
	fieldList := []string{"array"}
	elementList := append([]string{}, element...)
	for _, entry := range entries {
		switch {
		case !isFieldLevel(ruleName(entry)):
			elementList = append(elementList, entry)
		case entry != "array":
			fieldList = append(fieldList, entry)
		}
	}
	out := map[string][]string{key: fieldList}
	if len(elementList) > 0 {
		out[key+".*"] = elementList
	}

	return out
}

func ruleName(entry string) string {
	name, _, _ := strings.Cut(entry, ":")

	return name
}

func isFieldLevel(name string) bool {
	if formspkg.Contains(fieldLevelRules, name) {
		return true
	}
	for _, prefix := range fieldLevelPrefixes {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}

	return false
}

// choiceKinds are the kinds whose fixed options bound the value.
var choiceKinds = []string{"select", "radio", "checkboxlist", "togglebuttons", "in"}

// withOptionsRule adds `in` over a choice field's fixed options, server-side only
// (the wire keeps the rules as declared): nullable too when nothing requires a value.
// AllowAnyValue, Creatable, an async source and a declared in: rule opt out.
// Values are quoted like Laravel's Rule::in, so a comma or quote survives.
func withOptionsRule(core *fieldCore, rules []string) []string {
	options, fixed := core.opts["options"].([]any)
	if !fixed || core.anyValue || core.opts["async"] == true || !slices.Contains(choiceKinds, core.kind) {
		return rules
	}
	if slices.ContainsFunc(rules, func(rule string) bool { return ruleName(rule) == "in" }) {
		return rules
	}
	values := make([]any, 0, len(options))
	for _, option := range options {
		if m, ok := option.(map[string]any); ok {
			values = append(values, m["value"])
		}
	}
	out := slices.Clone(rules)
	if !slices.ContainsFunc(out, demandsValue) {
		out = append(out, "nullable")
	}

	return append(out, "in:"+quotedValues(values))
}

// quotedValues is Rule::in's parameter list: each value in double quotes, a
// quote doubled, duplicates dropped.
func quotedValues(values []any) string {
	parts := make([]string, 0, len(values))
	for _, value := range values {
		part := `"` + strings.ReplaceAll(supportformat.ToString(value), `"`, `""`) + `"`
		if !slices.Contains(parts, part) {
			parts = append(parts, part)
		}
	}

	return strings.Join(parts, ",")
}

func demandsValue(rule string) bool {
	name := ruleName(rule)

	// A conditional required_* leaves the field empty when its condition is
	// off (a hidden subtype's select sends null), so it does not count.
	return name == "nullable" || name == "filled" || name == "present" || name == "accepted" || name == "required"
}
