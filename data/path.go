package data

import (
	"strconv"
	"strings"
)

// Get reads a nested map or list value at a dot path; nil when absent.
func Get(value any, key string) any {
	current := value
	for _, segment := range strings.Split(key, ".") {
		next, ok := child(current, segment)
		if !ok {
			return nil
		}
		current = next
	}
	return current
}

// Set writes a value at a dot path, creating intermediate maps as needed.
func Set(target map[string]any, key string, value any) {
	segments := strings.Split(key, ".")
	current := target
	for _, segment := range segments[:len(segments)-1] {
		next, ok := current[segment].(map[string]any)
		if !ok {
			next = map[string]any{}
			current[segment] = next
		}
		current = next
	}
	current[segments[len(segments)-1]] = value
}

func child(value any, segment string) (any, bool) {
	switch v := value.(type) {
	case map[string]any:
		child, ok := v[segment]
		return child, ok
	case []any:
		i, err := strconv.Atoi(segment)
		if err != nil || i < 0 || i >= len(v) || strconv.Itoa(i) != segment {
			return nil, false
		}
		return v[i], true
	default:
		return nil, false
	}
}
