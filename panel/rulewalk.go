package panel

import (
	"maps"

	formspkg "go.feluqa.numerimondes.com/forms"
)

// FormDefaultLocale and FormText expose the request's default locale and
// localized text to forms' rule collection.
func (c *Ctx) FormDefaultLocale() string { return c.DefaultLocale() }

// FormText translates a static string for forms' rule collection.
func (c *Ctx) FormText(text string) string { return c.Text(text) }

// IsMultiple and AnyValue expose what forms' rule collection reads.
func (c *fieldCore) IsMultiple() bool { return c.Opts["multiple"] == true }
func (c *fieldCore) AnyValue() bool   { return c.anyValue }

// CollectRules is the validation rules a form's fields declare: repeater rows as
// parent.*.child, translatable fields as field.locale.
func CollectRules(ctx *Ctx, nodes []any) map[string][]string {
	rules := map[string][]string{}
	for key, field := range FieldsByKey(nodes, "") {
		maps.Copy(rules, formspkg.FieldRules(ctx, field.core(), key))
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
	out := map[string]string{}
	if rows := field.core().childFields(); len(rows) > 0 {
		maps.Copy(out, attributesUnder(ctx, rows, key+".*."))
	}
	maps.Copy(out, formspkg.FieldAttributes(ctx, field.core(), key))

	return out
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

func withOptionsRule(core *fieldCore, rules []string) []string {
	options, fixed := core.opts["options"].([]any)
	return formspkg.WithOptionsRule(core.kind, options, rules, fixed, core.anyValue, core.opts["async"] == true)
}
