package forms

// OptionLookup describes a query made by an async option field: a search
// term, exact keys to label, the declared dependency values, and a result cap.
type OptionLookup struct {
	Search string
	// Keys, when set, asks for exactly these options and no others.
	Keys  []string
	Deps  map[string]string
	Limit int
}
