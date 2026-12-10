package forms

import (
	"slices"
	"strconv"
	"strings"

	"go.feluqa.numerimondes.com/support/format"
)

var choiceKinds = []string{"select", "radio", "checkboxlist", "togglebuttons", "in"}

// WithOptionsRule adds the server-side allowlist implied by fixed choices.
func WithOptionsRule(kind string, options []any, rules []string, fixed, anyValue, async bool) []string {
	if !fixed || anyValue || async || !slices.Contains(choiceKinds, kind) {
		return rules
	}
	if slices.ContainsFunc(rules, func(rule string) bool { return RuleName(rule) == "in" }) {
		return rules
	}
	values := make([]any, 0, len(options))
	for _, option := range options {
		if entry, ok := option.(map[string]any); ok {
			values = append(values, entry["value"])
		}
	}
	out := slices.Clone(rules)
	if !slices.ContainsFunc(out, demandsValue) {
		out = append(out, "nullable")
	}
	return append(out, "in:"+quotedValues(values))
}

// UploadRules adds string-value and maxFiles rules to upload field rules.
func UploadRules(key string, rules []string, multiple bool, maxFiles int) map[string][]string {
	if !multiple {
		if len(rules) == 0 {
			return map[string][]string{key: {"nullable", "string"}}
		}
		if Contains(rules, "string") {
			return map[string][]string{key: rules}
		}
		return map[string][]string{key: append(append([]string{}, rules...), "string")}
	}
	hasMax := false
	for _, entry := range rules {
		if RuleName(entry) == "max" {
			hasMax = true
		}
	}
	all := slices.Clone(rules)
	if maxFiles > 0 && !hasMax {
		all = append(all, "max:"+strconv.Itoa(maxFiles))
	}
	out := SplitRules(key, all, []string{"string"})
	if _, ok := out[key+".*"]; !ok {
		out[key+".*"] = []string{"string"}
	}
	return out
}

func quotedValues(values []any) string {
	parts := make([]string, 0, len(values))
	for _, value := range values {
		part := `"` + strings.ReplaceAll(format.ToString(value), `"`, `""`) + `"`
		if !slices.Contains(parts, part) {
			parts = append(parts, part)
		}
	}
	return strings.Join(parts, ",")
}

func demandsValue(rule string) bool {
	switch RuleName(rule) {
	case "nullable", "filled", "present", "accepted", "required":
		return true
	}
	return false
}
