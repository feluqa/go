package names

import "testing"

func TestDuplicateReturnsFirstRepeatedKeyDeterministically(t *testing.T) {
	got, ok := Duplicate([]string{"z", "b", "a", "b", "a"})
	if !ok || got != "a" {
		t.Fatalf("Duplicate() = %q, %v", got, ok)
	}
}
