package config

import "testing"

func TestBuildPrefixesAndMergesNamedSources(t *testing.T) {
	values, err := Build(
		Source{Name: "site", Values: Config{"site": map[string]any{"company": "Example Company"}}},
		Source{Name: "site.site", Values: Config{"locale": "en"}},
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := values.MustGet("site.site.company"); got != "Example Company" {
		t.Fatalf("site.site.company = %v", got)
	}
	if got := values.MustGet("site.site.locale"); got != "en" {
		t.Fatalf("site.site.locale = %v", got)
	}
}

func TestBuildRejectsDuplicateLeafKeys(t *testing.T) {
	_, err := Build(
		Source{Name: "site", Values: Config{"name": "Example Company"}},
		Source{Name: "site", Values: Config{"name": "Feluqa"}},
	)
	if err == nil {
		t.Fatal("duplicate configuration key should fail")
	}
}
