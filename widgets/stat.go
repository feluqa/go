package widgets

// StatResult contains a live stat value and optional refreshed details.
type StatResult struct {
	Value       any
	Description string
	Sparkline   []float64
}

// SplitStatResult extracts refreshed details from a StatResult value.
func SplitStatResult(value any) (any, map[string]any) {
	result, ok := value.(StatResult)
	if pointer, isPointer := value.(*StatResult); isPointer && pointer != nil {
		result, ok = *pointer, true
	}
	if !ok {
		return value, nil
	}
	fresh := map[string]any{}
	if result.Description != "" {
		fresh["description"] = result.Description
	}
	if len(result.Sparkline) > 0 {
		fresh["sparkline"] = result.Sparkline
	}
	return result.Value, fresh
}
