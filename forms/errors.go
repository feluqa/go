package forms

// InvalidError carries validation messages for a value that could not be
// decoded into its requested Go type.
type InvalidError struct {
	Errors ValidationErrors
}

func (e *InvalidError) Error() string { return "The given data was invalid." }

// Invalid creates an error from field validation messages.
func Invalid(errs ValidationErrors) error { return &InvalidError{Errors: errs} }
