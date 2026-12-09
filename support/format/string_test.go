package format

import "testing"

func TestToStringUsesWireValueConventions(t *testing.T) {
	for value, want := range map[any]string{nil: "", true: "1", false: "", float64(2): "2", "word": "word"} {
		if got := ToString(value); got != want {
			t.Errorf("ToString(%#v) = %q, want %q", value, got, want)
		}
	}
}
