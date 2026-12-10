package actions

// EffectsOrNil returns nil for a nil effects pointer, otherwise the effects outcome.
func EffectsOrNil(e *Effects) Outcome {
	if e == nil {
		return nil
	}

	return e
}
