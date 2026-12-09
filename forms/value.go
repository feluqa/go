package forms

import (
	"strings"

	"go.feluqa.numerimondes.com/support"
)

// IsBlank reports Laravel's not-filled values: nil, blank text, and empty lists.
func IsBlank(value any) bool {
	switch v := value.(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(v) == ""
	case []any:
		return len(v) == 0
	case map[string]any:
		return len(v) == 0
	default:
		return support.AsList(value) != nil && len(support.AsList(value)) == 0
	}
}
