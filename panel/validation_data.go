package panel

import (
	"slices"
	"sort"
	"strconv"
	"strings"
)

// dataChild reads one segment of a decoded JSON value: a map key or a list index.
func dataChild(value any, segment string) (any, bool) {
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
	}

	return nil, false
}

// dataHas is Arr::has over a dot path.
func dataHas(data any, key string) bool {
	current := data
	for _, segment := range strings.Split(key, ".") {
		next, ok := dataChild(current, segment)
		if !ok {
			return false
		}
		current = next
	}

	return true
}

// DataGet is Arr::get over a dot path; nil when absent.
func DataGet(data any, key string) any {
	current := data
	for _, segment := range strings.Split(key, ".") {
		next, ok := dataChild(current, segment)
		if !ok {
			return nil
		}
		current = next
	}

	return current
}

// DataSet writes value at a dot path into target, creating lists for numeric segments.
// Lists are built as maps first and converted by finishLists.
func DataSet(target map[string]any, key string, value any) {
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

// finishLists turns maps whose keys are exactly 0..n-1 back into lists, recursively,
// so a validated repeater keeps its rows as a list.
func finishLists(value any, like any) any {
	m, ok := value.(map[string]any)
	if !ok {
		return value
	}
	if list, isList := like.([]any); isList {
		out := []any{}
		for i := range list {
			if child, present := m[strconv.Itoa(i)]; present {
				out = append(out, finishLists(child, list[i]))
			}
		}

		return out
	}
	likeMap, _ := like.(map[string]any)
	for key, child := range m {
		m[key] = finishLists(child, likeMap[key])
	}

	return m
}

// expandKey turns "sections.*.heading" into the concrete keys present in the data.
func expandKey(data any, key string) []string {
	star := strings.Index(key, "*")
	if star == -1 {
		return []string{key}
	}
	head := ""
	if star > 0 {
		head = key[:star-1]
	}
	tail := key[star+1:]
	container := data
	if head != "" {
		container = DataGet(data, head)
	}
	prefix := ""
	if head != "" {
		prefix = head + "."
	}
	keys := []string{}
	switch v := container.(type) {
	case map[string]any:
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
	case []any:
		for i := range v {
			keys = append(keys, strconv.Itoa(i))
		}
	default:
		return nil
	}
	out := []string{}
	for _, k := range keys {
		out = append(out, expandKey(data, prefix+k+tail)...)
	}

	return out
}

// EmptyToNull is ConvertEmptyStringsToNull; a richtext document is left as written.
func EmptyToNull(value any) any {
	switch v := value.(type) {
	case string:
		if v == "" {
			return nil
		}
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = EmptyToNull(item)
		}

		return out
	case map[string]any:
		if isEditorState(v) {
			return v
		}
		out := make(map[string]any, len(v))
		for k, item := range v {
			out[k] = EmptyToNull(item)
		}

		return out
	}

	return value
}

// neverTrim are the keys TrimStrings leaves alone.
var neverTrim = []string{"current_password", "password", "password_confirmation"}

// TrimStrings is Laravel's TrimStrings: every string except password keys, the
// except keys and richtext documents.
func TrimStrings(value any, except []string) any {
	return trimAt(value, append(slices.Clone(neverTrim), except...), nil)
}

func trimAt(value any, except []string, path []string) any {
	switch v := value.(type) {
	case string:
		if excepted(path, except) {
			return v
		}

		return strings.Trim(v, " \t\n\r\v\f\u00a0\ufeff\u200b\u200e")
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = trimAt(item, except, append(slices.Clone(path), strconv.Itoa(i)))
		}

		return out
	case map[string]any:
		if isEditorState(v) {
			return v
		}
		out := make(map[string]any, len(v))
		for k, item := range v {
			out[k] = trimAt(item, except, append(slices.Clone(path), k))
		}

		return out
	}

	return value
}

func excepted(path, except []string) bool {
	for _, entry := range except {
		tail := strings.Split(entry, ".")
		if len(tail) > len(path) {
			continue
		}
		at := path[len(path)-len(tail):]
		match := true
		for i, segment := range tail {
			if segment != "*" && segment != at[i] {
				match = false

				break
			}
		}
		if match {
			return true
		}
	}

	return false
}

func isEditorState(v map[string]any) bool {
	root, ok := v["root"].(map[string]any)

	return ok && root["type"] == "root"
}
