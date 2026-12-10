package actions

// AuthorizeRecord adds a per-record check to a typed row, edit or view
// action; it runs after the record loads, before the handler.
func (a *ActionBuilder) AuthorizeRecord[T any](check func(ctx *ActionCtx, record T) error) *ActionBuilder {
	a.recordCheck = RecordCheck[T](check)

	return a
}

// CheckRecord runs the typed record authorization check before an action executes.
func (a *ActionBuilder) CheckRecord[T any](ctx *ActionCtx, record T) error {
	if a.recordCheck == nil {
		return nil
	}
	check, ok := a.recordCheck.(RecordCheck[T])
	if !ok {
		panic("panel: action " + a.name + ": AuthorizeRecord takes a different record type than the action")
	}

	return check(ctx, record)
}
