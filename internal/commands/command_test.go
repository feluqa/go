package commands

import (
	"bytes"
	"strings"
	"testing"
)

func TestUsageListsRegisteredCommandSignatures(t *testing.T) {
	var output bytes.Buffer
	if err := WriteUsage(&output); err != nil {
		t.Fatal(err)
	}
	for _, command := range Registered() {
		if !strings.Contains(output.String(), commandName(command)) {
			t.Errorf("usage omits command %q", commandName(command))
		}
		if !strings.Contains(output.String(), command.Description()) {
			t.Errorf("usage omits description for %q", commandName(command))
		}
	}
}

func TestRecipeListShowsRegisteredRecipes(t *testing.T) {
	var output bytes.Buffer
	if err := WriteRecipes(&output); err != nil {
		t.Fatal(err)
	}
	for _, command := range Registered() {
		recipe, ok := command.(recipeMarker)
		if !ok {
			continue
		}
		if !strings.Contains(output.String(), commandName(command)) || !strings.Contains(output.String(), recipe.Summary()) {
			t.Errorf("recipe list omits %q or its summary", commandName(command))
		}
	}
}
