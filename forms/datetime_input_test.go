package forms

import (
	"testing"
	"time"
)

func TestNormalizeDatetimeInputHandlesRepeatedFieldPaths(t *testing.T) {
	location, err := time.LoadLocation("Europe/Kyiv")
	if err != nil {
		t.Skip(err)
	}
	input := map[string]any{
		"rows": []any{
			map[string]any{"at": "2026-12-03T08:12:00Z", "date": "2026-12-03T08:12:00Z"},
			map[string]any{"at": "2026-12-03T09:12:00Z"},
		},
	}
	got := NormalizeDatetimeInput(input, []string{"rows.*.at"}, location)
	rows := got["rows"].([]any)
	first := rows[0].(map[string]any)
	second := rows[1].(map[string]any)
	if first["at"] != "2026-12-03 10:12:00" || second["at"] != "2026-12-03 11:12:00" {
		t.Fatalf("normalized repeated rows = %#v", rows)
	}
	if first["date"] != "2026-12-03T08:12:00Z" {
		t.Fatalf("unselected field changed: %#v", first["date"])
	}
}
