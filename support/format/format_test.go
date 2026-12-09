package format

import "testing"

func TestNumberFormatting(t *testing.T) {
	if got := NumberFormat(-1234567.895, 2); got != "-1,234,567.90" {
		t.Fatalf("NumberFormat() = %q", got)
	}
	if got, ok := ToFloat(" 12.5 "); !ok || got != 12.5 {
		t.Fatalf("ToFloat() = %v, %v", got, ok)
	}
}
