package format

// ScalarString converts supported scalar form values to their wire text.
// Other values return false so callers can reject structured input.
func ScalarString(value any) (string, bool) {
	switch value.(type) {
	case string, float64, int, int64, bool:
		return ToString(value), true
	default:
		return "", false
	}
}
