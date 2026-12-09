package mcp

import (
	"regexp"
	"strconv"
	"strings"

	"go.feluqa.numerimondes.com/actions"
)

var canonicalInteger = regexp.MustCompile(`^(0|-?[1-9]\d*)$`)

var needHints = map[string]string{
	"form":      "Pass form with the fields search() lists.",
	"row":       "Pass a row from query().",
	"selection": "Pass the `_key` of rows from query() as selection.",
}

// ValidateNeeds checks that an MCP execute call supplies every value its
// action handler declares it needs.
func ValidateNeeds(id string, needs []actions.Need, args map[string]any) error {
	_, hasForm := args["form"].(map[string]any)
	row, hasRow := args["row"].(map[string]any)
	selection, _ := args["selection"].([]any)
	hasSelection := len(selection) > 0
	for _, key := range selection {
		hasSelection = hasSelection && IsRowKey(key)
	}
	provided := map[string]bool{"form": hasForm, "row": hasRow, "selection": hasSelection}
	missing, hints := []string{}, []string{}
	for _, need := range needs {
		if present, known := provided[string(need)]; known && !present {
			missing = append(missing, string(need))
			hints = append(hints, needHints[string(need)])
		}
	}
	if len(missing) > 0 {
		return AgentErrorf("%q needs %s. %s", id, strings.Join(missing, ", "), strings.Join(hints, " "))
	}
	for _, need := range needs {
		if need == actions.NeedRow {
			key := row["_key"]
			if key == nil {
				key = row["id"]
			}
			if !IsRowKey(key) {
				return AgentErrorf(`%q needs a row with its key "_key". Pass a row from query() unchanged.`, id)
			}
		}
	}
	return nil
}

// IsRowKey reports whether value can identify a row returned by query().
func IsRowKey(value any) bool {
	switch key := value.(type) {
	case float64:
		return key == float64(int64(key))
	case string:
		return key != ""
	default:
		return false
	}
}

// SelectionKeys converts canonical integer strings to numbers for the query driver.
func SelectionKeys(value any) []any {
	list, _ := value.([]any)
	out := make([]any, len(list))
	for index, key := range list {
		out[index] = key
		if text, ok := key.(string); ok && canonicalInteger.MatchString(text) {
			if number, err := strconv.ParseInt(text, 10, 64); err == nil {
				out[index] = float64(number)
			}
		}
	}
	return out
}
