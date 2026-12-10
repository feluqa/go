package forms

import "strings"

// fieldLevelRules apply to the whole list on `field`; the rest go to each `field.*` element.
var (
	fieldLevelRules    = []string{"nullable", "array", "min", "max", "size", "between", "present", "filled"}
	fieldLevelPrefixes = []string{"required", "missing", "prohibited"}
)

// SplitRules separates list-level rules from rules for each element.
func SplitRules(key string, entries, element []string) map[string][]string {
	fieldList := []string{"array"}
	elementList := append([]string{}, element...)
	for _, entry := range entries {
		switch {
		case !isFieldLevel(RuleName(entry)):
			elementList = append(elementList, entry)
		case entry != "array":
			fieldList = append(fieldList, entry)
		}
	}
	out := map[string][]string{key: fieldList}
	if len(elementList) > 0 {
		out[key+".*"] = elementList
	}

	return out
}

// RuleName returns the name before a validation rule's parameters.
func RuleName(entry string) string {
	name, _, _ := strings.Cut(entry, ":")

	return name
}

func isFieldLevel(name string) bool {
	if Contains(fieldLevelRules, name) {
		return true
	}
	for _, prefix := range fieldLevelPrefixes {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}

	return false
}
