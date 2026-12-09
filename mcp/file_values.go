package mcp

import (
	"encoding/json"
	"strconv"

	supportformat "go.feluqa.numerimondes.com/support/format"
)

// IsFileKind reports field kinds that carry stored file values.
func IsFileKind(kind string) bool { return kind == "upload" || kind == "media" }

// ExcludesKind reports whether a field kind stays out of MCP input schemas.
func ExcludesKind(kind string, files bool) bool {
	return IsFileKind(kind) && !(files && kind == "upload")
}

// UnchangedFile reports whether an agent preserved a stored file field value.
// Remote references may be added or replace stored entries when enabled.
func UnchangedFile(value, stored any, remote bool) bool {
	if canonicalFileValue(value) == canonicalFileValue(stored) || (remote && IsRemoteReference(value)) {
		return true
	}
	if !remote {
		return false
	}
	before, after := keyedFileValue(stored), keyedFileValue(value)
	if after == nil || (before == nil && stored != nil) {
		return false
	}
	for key := range before {
		if _, kept := after[key]; !kept {
			return false
		}
	}
	for key, entry := range after {
		if !UnchangedFile(entry, before[key], true) {
			return false
		}
	}
	return true
}

func canonicalFileValue(value any) string {
	var walk func(any) any
	walk = func(value any) any {
		switch item := value.(type) {
		case float64, int, int64:
			return supportformat.ToString(item)
		case []any:
			out := make([]any, len(item))
			for i, entry := range item {
				out[i] = walk(entry)
			}
			return out
		case map[string]any:
			out := make(map[string]any, len(item))
			for key, entry := range item {
				out[key] = walk(entry)
			}
			return out
		default:
			return value
		}
	}
	raw, _ := json.Marshal(walk(value))
	return string(raw)
}

func keyedFileValue(value any) map[string]any {
	switch item := value.(type) {
	case map[string]any:
		return item
	case []any:
		out := make(map[string]any, len(item))
		for index, entry := range item {
			out[strconv.Itoa(index)] = entry
		}
		return out
	default:
		return nil
	}
}
