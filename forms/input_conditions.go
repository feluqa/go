package forms

import (
	"strings"

	"feluqa.com/data"
	"feluqa.com/schemas"
)

// InputConditions defines whether a field is required or excluded at submission.
type InputConditions struct {
	Required schemas.Cond
	Omit     schemas.Cond
}

// conditionInput resolves paths relative to the closest repeater row. A
// leading slash addresses the root. Missing row keys stay missing.
func conditionInput(input map[string]any, pattern, key string) func(string) any {
	prefix := ""
	if star := strings.LastIndex(pattern, "*"); star >= 0 {
		parts := strings.Split(key, ".")
		depth := strings.Count(pattern[:star], ".") + 1
		prefix = strings.Join(parts[:depth], ".") + "."
	}
	return func(path string) any {
		if path, root := strings.CutPrefix(path, "/"); root {
			return data.Get(input, path)
		}
		return data.Get(input, prefix+path)
	}
}

// omittedInputs resolves omitted paths once per validation.
func omittedInputs(conditions map[string]InputConditions, input map[string]any) map[string]bool {
	if len(conditions) == 0 {
		return nil
	}
	omitted := map[string]bool{}
	for pattern, condition := range conditions {
		if condition.Omit.Operator() == "" {
			continue
		}
		for _, key := range ExpandKey(input, pattern) {
			if condition.Omit.Match(conditionInput(input, pattern, key)) {
				omitted[key] = true
			}
		}
	}
	return omitted
}

// inputOmitted includes descendants of an omitted container.
func inputOmitted(omitted map[string]bool, key string) bool {
	for {
		if omitted[key] {
			return true
		}
		dot := strings.LastIndexByte(key, '.')
		if dot < 0 {
			return false
		}
		key = key[:dot]
	}
}
