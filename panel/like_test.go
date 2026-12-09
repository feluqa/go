package admin

import "testing"

func TestContainsPatternEscapesWildcards(t *testing.T) {
	for term, want := range map[string]string{
		"post":   "%post%",
		"50%":    "%50!%%",
		"a_b":    "%a!_b%",
		"wow!":   "%wow!!%",
		"%_!all": "%!%!_!!all%",
	} {
		if got := containsPattern(term); got != want {
			t.Errorf("containsPattern(%q) = %q, want %q", term, got, want)
		}
	}
}
