package forms

import (
	"reflect"
	"testing"
)

func TestChoiceSerializesAndRecordsDecodeByJSONName(t *testing.T) {
	choice := Opt(7, "Seven")
	choice.Description = "A number"
	choice.Disabled = true
	choice.Display = &ChoiceDisplay{Image: "/seven.png"}
	want := map[string]any{
		"value": "7", "label": "Seven", "description": "A number", "disabled": true,
		"display": map[string]any{"image": "/seven.png"},
	}
	if got := ToWire(choice); !reflect.DeepEqual(got, want) {
		t.Fatalf("ToWire() = %#v, want %#v", got, want)
	}
	record, err := RecordOf(struct {
		UserID int `json:"user_id"`
	}{UserID: 9})
	if err != nil || record["user_id"] != float64(9) {
		t.Fatalf("RecordOf() = %#v, %v", record, err)
	}
}
