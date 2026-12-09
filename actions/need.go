package actions

// Need declares which request payload a server action consumes.
type Need string

const (
	NeedForm      Need = "form"
	NeedRow       Need = "row"
	NeedSelection Need = "selection"
)
