package schemas

import (
	"fmt"
	"slices"
	"strings"
)

// OneOf validates a string schema option against its allowed values.
func OneOf(value string, allowed []string, label string) string {
	if !slices.Contains(allowed, value) {
		panic(fmt.Sprintf("schemas: invalid %s %q, allowed: %s", label, value, strings.Join(allowed, ", ")))
	}
	return value
}

// ValidateGap validates the schema spacing scale, which ranges from zero to twelve.
func ValidateGap(value int, label string) int {
	if value < 0 || value > 12 {
		panic(fmt.Sprintf("schemas: invalid %s %d, must be between 0 and 12", label, value))
	}
	return value
}

// IconValue serializes a Lucide icon name with its left/right position.
func IconValue(name string, position []string) map[string]any {
	pos := "left"
	if len(position) > 0 && position[0] != "" {
		pos = OneOf(position[0], []string{"left", "right"}, "icon position")
	}
	return map[string]any{"name": name, "position": pos}
}
