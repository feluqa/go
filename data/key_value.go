package data

// IsKeyValue reports whether a value can identify a query record.
func IsKeyValue(v any) bool {
	switch v.(type) {
	case string, float64, int, int64:
		return true
	}

	return false
}
