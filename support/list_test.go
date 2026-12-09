package support

import (
	"reflect"
	"testing"
)

func TestAnyListConvertsTypedValues(t *testing.T) {
	if got, want := AnyList([]string{"a", "b"}), []any{"a", "b"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("AnyList() = %#v, want %#v", got, want)
	}
}
