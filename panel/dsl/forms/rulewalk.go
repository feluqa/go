package forms

import (
	formspkg "feluqa.com/forms"
	"feluqa.com/panel/request"
	"maps"
)

// CollectRules is the validation rules a form's fields declare: repeater rows as
// parent.*.child, translatable fields as field.locale.
func CollectRules(ctx *request.Ctx, nodes []any) map[string][]string {
	rules := map[string][]string{}
	for key, field := range FieldsByKey(nodes, "") {
		maps.Copy(rules, formspkg.FieldRules(ctx, field.CoreState(), key))
	}

	return rules
}

// CollectInputConditions returns the field conditions keyed by validation path.
func CollectInputConditions(nodes []any) map[string]formspkg.InputConditions {
	conditions := map[string]formspkg.InputConditions{}
	for key, field := range FieldsByKey(nodes, "") {
		condition := field.CoreState().InputConditions()
		if condition.Required.Operator() != "" || condition.Omit.Operator() != "" {
			conditions[key] = condition
		}
	}
	return conditions
}

// CollectAttributes is key → label for every labelled field, keyed as CollectRules keys it.
func CollectAttributes(ctx *request.Ctx, nodes []any) map[string]string {
	return attributesUnder(ctx, nodes, "")
}

func attributesUnder(ctx *request.Ctx, nodes []any, prefix string) map[string]string {
	out := map[string]string{}
	for _, field := range SubmittedFields(nodes) {
		maps.Copy(out, attributesOf(ctx, field, prefix+field.FieldName()))
	}

	return out
}

func attributesOf(ctx *request.Ctx, field Field, key string) map[string]string {
	out := map[string]string{}
	if rows := field.CoreState().ChildFields(); len(rows) > 0 {
		maps.Copy(out, attributesUnder(ctx, rows, key+".*."))
	}
	maps.Copy(out, formspkg.FieldAttributes(ctx, field.CoreState(), key))

	return out
}

// FieldsByKey is every field a form submits, keyed by its rule key (rows as key.*.child).
func FieldsByKey(nodes []any, prefix string) map[string]Field {
	out := map[string]Field{}
	for _, field := range SubmittedFields(nodes) {
		key := prefix + field.FieldName()
		out[key] = field
		if !field.CoreState().IsTranslatable() {
			maps.Copy(out, FieldsByKey(field.CoreState().ChildFields(), key+".*."))
		}
	}

	return out
}

// SubmittedFields are the fields a form submits, in order: layout walked through,
// a container field as one entry.
func SubmittedFields(nodes []any) []Field {
	return TopLevelFields(nodes)
}

// WithOptionsRule adds validation for the field choices unless its rules allow other values.
func WithOptionsRule(core *FieldCore, rules []string) []string {
	options, fixed := core.Opts["options"].([]any)
	return formspkg.WithOptionsRule(core.Kind, options, rules, fixed, core.Core.AnyValue, core.Opts["async"] == true)
}
