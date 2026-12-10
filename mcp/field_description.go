package mcp

import (
	"strings"

	supportformat "go.feluqa.numerimondes.com/support/format"
)

// FieldDescription is the panel-independent form field data exposed by MCP.
// Panel adapts its field builders into this protocol contract.
type FieldDescription struct {
	Name          string
	Kind          string
	Label         string
	Help          string
	Rules         []string
	NestedRules   map[string][]string
	Mask          string
	HasMask       bool
	DependsOn     []any
	Options       any
	File          bool
	Accept        any
	AcceptIsText  bool
	Multiple      bool
	Translatable  bool
	RichtextNodes []string
	Embeds        []any
}

// DescribeField returns the MCP schema representation for one field.
func DescribeField(field FieldDescription) map[string]any {
	out := map[string]any{"name": field.Name, "kind": field.Kind}
	if field.Label != "" {
		out["label"] = field.Label
	}
	if field.Help != "" {
		out["help"] = field.Help
	}
	if len(field.Rules) > 0 {
		out["rules"] = field.Rules
	}
	if len(field.NestedRules) > 0 {
		out["nestedRules"] = field.NestedRules
	}
	if field.HasMask {
		out["mask"] = field.Mask
	}
	if len(field.DependsOn) > 0 {
		out["dependsOn"] = field.DependsOn
	}
	if field.Options != nil {
		out["options"] = field.Options
	}
	if field.File {
		out["value"] = "{url}"
		if field.AcceptIsText {
			accepted := []string{}
			if text, ok := field.Accept.(string); ok {
				for _, part := range strings.Split(text, ",") {
					if part = strings.TrimSpace(part); part != "" {
						accepted = append(accepted, part)
					}
				}
			}
			out["accept"] = accepted
		} else if field.Accept != nil {
			out["accept"] = field.Accept
		}
		if field.Multiple {
			out["multiple"] = true
		}
	}
	if field.Translatable {
		out["translatable"] = true
	}
	if len(field.RichtextNodes) > 0 {
		out["nodes"] = field.RichtextNodes
	}
	if len(field.Embeds) > 0 {
		out["embeds"] = field.Embeds
	}

	return out
}

// HasRequiredRule reports whether name or a descendant has a required rule
// that is not made conditional by sometimes.
func HasRequiredRule(name string, rules map[string][]string) bool {
	for key, list := range rules {
		if (key == name || strings.HasPrefix(key, name+".")) && hasRule(list, "required") && !hasRule(list, "sometimes") {
			return true
		}
	}

	return false
}

func hasRule(rules []string, want string) bool {
	for _, rule := range rules {
		if rule == want {
			return true
		}
	}
	return false
}

// FieldChoices is the field's choices as {value, label}, "dynamic" when query()
// serves them, nil when free-form.
func FieldChoices(options map[string]any, dynamic bool) any {
	if list, ok := options["options"].([]any); ok {
		out := []any{}
		for _, o := range list {
			option, _ := o.(map[string]any)
			out = append(out, map[string]any{"value": option["value"], "label": supportformat.ToString(option["label"])})
		}

		return out
	}
	if dynamic {
		return "dynamic"
	}

	return nil
}
