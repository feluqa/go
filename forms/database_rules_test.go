package forms

import "testing"

func TestDatabaseHostRules(t *testing.T) {
	rules := DatabaseHostRules()
	for _, name := range []string{"unique", "exists"} {
		rule, ok := rules[name]
		if !ok {
			t.Fatalf("DatabaseHostRules() lacks %q", name)
		}
		if rule.Check == nil || rule.Message == "" {
			t.Fatalf("DatabaseHostRules()[%q] is incomplete", name)
		}
	}
}
