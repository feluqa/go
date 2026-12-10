package actions

// ClientOnly reports navigation and submit actions with no server callback.
func (a *ActionBuilder) ClientOnly() bool {
	if a.handler != nil || a.queryFn != nil || a.spec == nil {
		return false
	}
	kind, _ := a.spec["type"].(string)
	return kind == "visit" || kind == "submit"
}
