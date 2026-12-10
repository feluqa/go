package actions

import "slices"

// Need declares which request payload a server action consumes.
type Need string

const (
	NeedForm      Need = "form"
	NeedRow       Need = "row"
	NeedSelection Need = "selection"
)

// ConsumesForm reports whether a server action declares a form payload.
func ConsumesForm(spec map[string]any) bool {
	needs, _ := spec["needs"].([]Need)
	return spec["type"] == "server" && slices.Contains(needs, NeedForm)
}
