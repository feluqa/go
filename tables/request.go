package tables

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// RequestWindow resolves the page and per-page values supplied by a table request.
// Unsupported per-page values use fallback; invalid page values use page one.
func RequestWindow(params map[string]any, fallback int, options []int) (page, perPage int) {
	perPage = fallback
	if requested, err := strconv.Atoi(requestText(params["perPage"])); err == nil && slices.Contains(options, requested) {
		perPage = requested
	}
	page, err := strconv.Atoi(requestText(params["page"]))
	if err != nil || page < 1 {
		page = 1
	}
	return page, perPage
}

// RequestedSort accepts a sort only when the table declared the field sortable.
// The default field is accepted even when it is not listed among visible columns.
func RequestedSort(params map[string]any, defaultField string, sortable []string) (field, direction string) {
	field = requestText(params["sort"])
	if field == "" {
		return "", ""
	}
	if field != defaultField && !slices.Contains(sortable, field) {
		return "", ""
	}
	direction = "asc"
	if params["dir"] == "desc" {
		direction = "desc"
	}
	return field, direction
}

func requestText(value any) string {
	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v)
	case float64, int:
		return fmt.Sprint(v)
	default:
		return ""
	}
}
