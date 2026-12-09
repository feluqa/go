package actions

// Outcome is the value returned by an action or form handler.
type Outcome interface{ outcome() }

// Redirect asks the client to navigate to the given URL.
type Redirect string

func (Redirect) outcome() {}
