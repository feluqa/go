package forms

import (
	"net/url"
	"strings"
)

// ParseQuery decodes bracketed query keys into nested maps and lists.
// Unsafe prototype-related keys are ignored.
func ParseQuery(values url.Values) map[string]any {
	out := map[string]any{}
	for raw, list := range values {
		path := strings.Split(raw, "[")
		for i := range path {
			path[i] = strings.TrimSuffix(path[i], "]")
		}
		if !safeQueryPath(path) {
			continue
		}
		for _, value := range list {
			assignQueryPath(out, path, value)
		}
	}
	return out
}

func safeQueryPath(path []string) bool {
	for _, key := range path {
		if key == "__proto__" || key == "constructor" || key == "prototype" {
			return false
		}
	}
	return true
}

func assignQueryPath(target map[string]any, path []string, value string) {
	key, rest := path[0], path[1:]
	if len(rest) == 0 {
		target[key] = value
		return
	}
	if rest[0] == "" {
		list, _ := target[key].([]any)
		if len(rest) == 1 {
			target[key] = append(list, value)
			return
		}
		child := map[string]any{}
		target[key] = append(list, child)
		assignQueryPath(child, rest[1:], value)
		return
	}
	child, ok := target[key].(map[string]any)
	if !ok {
		child = map[string]any{}
		target[key] = child
	}
	assignQueryPath(child, rest, value)
}
