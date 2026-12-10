package display_test

import (
	"testing"
	"time"

	"go.feluqa.numerimondes.com/panel/dsl/display"
)

func TestValueUsesTheHostTimezone(t *testing.T) {
	render := func(_ *time.Location, kind string, options map[string]any, _ string, _ map[string]any) (any, error) {
		if kind != "displayValue" {
			t.Fatalf("kind = %q", kind)
		}
		return options["value"], nil
	}
	value := display.NewValue(render, func(zone *time.Location) *time.Location { return zone },
		time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)).Datetime()
	got, err := value.Wire(time.FixedZone("UTC+2", 2*60*60))
	if err != nil {
		t.Fatal(err)
	}
	if got != "2026-12-10 12:00:00" {
		t.Fatalf("value = %v, want noon in the host timezone", got)
	}
}
