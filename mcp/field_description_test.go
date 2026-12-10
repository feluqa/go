package mcp

import (
	"reflect"
	"testing"
)

func TestDescribeFieldBuildsProtocolShape(t *testing.T) {
	field := FieldDescription{
		Name:          "avatar",
		Kind:          "upload",
		Label:         "Avatar",
		Rules:         []string{"required"},
		NestedRules:   map[string][]string{"avatar.caption": {"max:120"}},
		Mask:          "99-99",
		HasMask:       true,
		DependsOn:     []any{"account_id"},
		File:          true,
		Accept:        "image/png, image/jpeg",
		AcceptIsText:  true,
		Multiple:      true,
		Translatable:  true,
		RichtextNodes: []string{"paragraph", "text"},
		Embeds:        []any{map[string]any{"kind": "address"}},
	}

	want := map[string]any{
		"name": "avatar", "kind": "upload", "label": "Avatar", "rules": []string{"required"},
		"nestedRules": map[string][]string{"avatar.caption": {"max:120"}}, "mask": "99-99",
		"dependsOn": []any{"account_id"}, "value": "{url}", "accept": []string{"image/png", "image/jpeg"},
		"multiple": true, "translatable": true, "nodes": []string{"paragraph", "text"},
		"embeds": []any{map[string]any{"kind": "address"}},
	}
	if got := DescribeField(field); !reflect.DeepEqual(got, want) {
		t.Fatalf("DescribeField() = %#v, want %#v", got, want)
	}
}

func TestHasRequiredRuleIgnoresConditionalRules(t *testing.T) {
	rules := map[string][]string{
		"profile.name":         {"required"},
		"profile.nickname":     {"required", "sometimes"},
		"unrelated":            {"required"},
		"profile.address.city": {"required"},
	}
	if !HasRequiredRule("profile.name", rules) {
		t.Error("expected direct required rule")
	}
	if HasRequiredRule("profile.nickname", rules) {
		t.Error("sometimes rule must not be treated as unconditionally required")
	}
	if !HasRequiredRule("profile.address", rules) {
		t.Error("expected a required descendant rule")
	}
	if HasRequiredRule("profile.missing", rules) {
		t.Error("unrelated required rule matched")
	}
}
