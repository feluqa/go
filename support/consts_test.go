package support

import (
	"reflect"
	"testing"
)

func TestStrings(t *testing.T) {
	if got, want := Strings([]Color{ColorPrimary, ColorDanger}), []string{"primary", "danger"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Strings() = %#v, want %#v", got, want)
	}
}
