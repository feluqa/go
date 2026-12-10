package forms

import (
	"reflect"
	"testing"
)

func TestWithOptionsRuleAndUploadRules(t *testing.T) {
	got := WithOptionsRule("select", []any{map[string]any{"value": "a,b"}, map[string]any{"value": `a"b`}}, nil, true, false, false)
	want := []string{"nullable", `in:"a,b","a""b"`}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("WithOptionsRule() = %#v, want %#v", got, want)
	}
	if got := WithOptionsRule("select", nil, []string{"nullable"}, false, false, false); !reflect.DeepEqual(got, []string{"nullable"}) {
		t.Fatalf("dynamic choice rules = %#v", got)
	}
	gotRules := UploadRules("files", nil, true, 4)
	if !reflect.DeepEqual(gotRules["files"], []string{"array", "max:4"}) || !reflect.DeepEqual(gotRules["files.*"], []string{"string"}) {
		t.Fatalf("UploadRules() = %#v", gotRules)
	}
}
