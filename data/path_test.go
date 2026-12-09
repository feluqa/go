package data

import (
	"reflect"
	"testing"
)

func TestNestedPathGetAndSet(t *testing.T) {
	value := map[string]any{}
	Set(value, "user.name", "Ada")
	Set(value, "items.0", "first")
	if got := Get(value, "user.name"); got != "Ada" {
		t.Fatalf("Get(user.name) = %#v", got)
	}
	if got, want := value, map[string]any{"user": map[string]any{"name": "Ada"}, "items": map[string]any{"0": "first"}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Set() = %#v, want %#v", got, want)
	}
}
