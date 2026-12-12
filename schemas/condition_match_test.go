package schemas

import (
	"encoding/json"
	"os"
	"testing"
)

func TestConditionConformance(t *testing.T) {
	raw, err := os.ReadFile("../conformance/cases/conditions.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures []struct {
		Name      string
		Condition map[string]any
		Data      map[string]any
		Match     bool
	}
	if err := json.Unmarshal(raw, &fixtures); err != nil {
		t.Fatal(err)
	}
	for _, fixture := range fixtures {
		t.Run(fixture.Name, func(t *testing.T) {
			if got := (Cond{data: fixture.Condition}).Match(func(path string) any { return fixture.Data[path] }); got != fixture.Match {
				t.Fatalf("got %v, want %v", got, fixture.Match)
			}
		})
	}
}
