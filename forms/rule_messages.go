package forms

import "strings"

// RuleMessages is every message a rule ("required", "max:200") can render for a
// field: each size variant of a sized rule, under label or the field's default
// attribute name. Test helpers match a validation error against it.
func RuleMessages(field, rule, label string) []string {
	name, raw, has := strings.Cut(rule, ":")
	params := ruleParams(name, raw, has)
	attribute := label
	if attribute == "" {
		attribute = humanizeKey(field)
	}
	first, second := "", ""
	if len(params) > 0 {
		first = params[0]
	}
	if len(params) > 1 {
		second = params[1]
	}
	maxValue := second
	if name == "max" {
		maxValue = first
	}
	replacements := map[string]string{
		"attribute": attribute, "other": humanizeKey(first), "value": first,
		"values": valuesReplacement(name, params, humanizeKey),
		"min":    first, "max": maxValue, "size": first, "digits": first,
		"date": dateReplacement(nil, first, humanizeKey), "format": first,
	}
	out := []string{}
	for _, key := range []string{name, name + ".string", name + ".numeric", name + ".array", name + ".file"} {
		if template, ok := validationMessages[key]; ok {
			out = append(out, formatMessage(template, replacements))
		}
	}

	return out
}
