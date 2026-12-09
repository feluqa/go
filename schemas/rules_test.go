package schemas

import (
	"reflect"
	"testing"
)

func TestRuleHelpersKeepTheSerializedContract(t *testing.T) {
	rules := AppendRules("title", nil, []string{"required|max:12", "regex:/^[a-z]+$/i"})
	if got, want := rules, []string{"required", "max:12", "regex:/^[a-z]+$/i"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("AppendRules() = %#v, want %#v", got, want)
	}
	if got := ToConstraints(rules); !reflect.DeepEqual(got, map[string]any{"required": true, "max": int64(12), "regex": "^[a-z]+$"}) {
		t.Fatalf("ToConstraints() = %#v", got)
	}
	if got := RequiredRule(If("kind", "=", "business")); got != "required_if:kind,business" {
		t.Fatalf("RequiredRule() = %q", got)
	}
	if got := ParseCSV(`red,"green,blue","said ""yes"""`); !reflect.DeepEqual(got, []string{"red", "green,blue", `said "yes"`}) {
		t.Fatalf("ParseCSV() = %#v", got)
	}
}
