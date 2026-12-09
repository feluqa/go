package support

// AnyList converts a typed slice into a JSON-friendly []any value.
func AnyList[T any](values []T) []any {
	result := make([]any, len(values))
	for i, value := range values {
		result[i] = value
	}
	return result
}
