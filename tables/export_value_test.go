package tables

import (
	"testing"
	"time"
)

func TestExportValueUsesTableDisplayMetadata(t *testing.T) {
	loc := time.FixedZone("test", 2*60*60)
	cases := []struct {
		name    string
		value   any
		options ExportValueOptions
		want    any
	}{
		{"boolean", true, ExportValueOptions{Kind: "boolean", Yes: "Yes", No: "No"}, "Yes"},
		{"badge", "active", ExportValueOptions{Kind: "badge", BadgeLabels: map[string]any{"active": "Active"}}, "Active"},
		{"choice", 2, ExportValueOptions{Choices: []ExportChoice{{Value: 2.0, Label: "Two"}}}, "Two"},
		{"list", []any{"a", true, 2}, ExportValueOptions{}, "a, 1, 2"},
		{"timestamp", time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), ExportValueOptions{Location: loc}, "2026-01-02T05:04:05+02:00"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ExportValue(tc.value, tc.options); got != tc.want {
				t.Fatalf("ExportValue() = %#v, want %#v", got, tc.want)
			}
		})
	}
}
