package components

import "testing"

func TestIDIsUniqueForRepeatedComponentValues(t *testing.T) {
	first := ID("same")
	second := ID("same")
	if first == second || len(first) != len("cmp_000000000000") {
		t.Fatalf("component IDs should be unique and well-formed: %q, %q", first, second)
	}
}

func TestTrim(t *testing.T) {
	if got := Trim("  value  "); got != "value" {
		t.Fatalf("Trim() = %q", got)
	}
}
