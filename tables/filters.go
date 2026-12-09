package tables

import (
	"fmt"
	"slices"
	"strings"

	"go.feluqa.numerimondes.com/data"
	supportformat "go.feluqa.numerimondes.com/support/format"
)

var equalityFilterKinds = []string{"select", "radio", "number", "date", "datetime", "time"}
var substringFilterKinds = []string{"text", "textarea", "slug", "password"}

// FilterClauses converts a built-in table filter value to query clauses.
// Applications can replace this mapping at the panel boundary for custom fields.
func FilterClauses(name, kind string, value any) ([]data.Clause, error) {
	inClause := func(values []any) []data.Clause {
		scalars := make([]any, 0, len(values))
		for _, value := range values {
			if filterScalar(value) {
				scalars = append(scalars, value)
			}
		}
		if len(scalars) == 0 {
			return nil
		}
		return []data.Clause{{Target: data.Target{Field: name}, Op: "in", Value: scalars}}
	}

	switch {
	case slices.Contains(substringFilterKinds, kind):
		if !filterScalar(value) {
			return nil, nil
		}
		return []data.Clause{{Target: data.Target{Field: name}, Op: "contains", Value: supportformat.ToString(value)}}, nil
	case slices.Contains(equalityFilterKinds, kind):
		if values, ok := value.([]any); ok {
			return inClause(values), nil
		}
		return []data.Clause{{Target: data.Target{Field: name}, Op: "=", Value: value}}, nil
	case kind == "boolean":
		if !filterScalar(value) {
			return nil, nil
		}
		return []data.Clause{{Target: data.Target{Field: name}, Op: "=", Value: filterBoolean(value)}}, nil
	case kind == "tags" || kind == "in":
		if values, ok := value.([]any); ok {
			return inClause(values), nil
		}
		return inClause([]any{value}), nil
	case kind == "daterange":
		rangeValue, _ := value.(map[string]any)
		clauses := make([]data.Clause, 0, 2)
		if from, ok := rangeValue["from"].(string); ok && from != "" {
			clauses = append(clauses, data.Clause{Target: data.Target{Field: name}, Op: ">=", Value: from})
		}
		if to, ok := rangeValue["to"].(string); ok && to != "" {
			clauses = append(clauses, data.Clause{Target: data.Target{Field: name}, Op: "dateLte", Value: to})
		}
		return clauses, nil
	default:
		return nil, fmt.Errorf("tables: no default filter mapping for field kind %q (field %q); add FilterUsing", kind, name)
	}
}

// FilterValueShape describes the value accepted by a built-in table filter.
func FilterValueShape(kind string) string {
	switch {
	case slices.Contains(substringFilterKinds, kind):
		return "string, matched as a substring"
	case slices.Contains(equalityFilterKinds, kind):
		return "exact value, or an array of values a row matches any of"
	}
	shapes := map[string]string{
		"boolean": "boolean", "tags": "array of values, a row matches any of them",
		"in": "array of values, a row matches any of them", "daterange": `{"from": "Y-m-d", "to": "Y-m-d"}, either bound optional`,
	}
	if shape, ok := shapes[kind]; ok {
		return shape
	}
	return fmt.Sprintf("unsupported kind %q", kind)
}

func filterScalar(value any) bool {
	switch value.(type) {
	case string, float64, int, bool:
		return true
	default:
		return false
	}
}

func filterBoolean(value any) bool {
	if boolean, ok := value.(bool); ok {
		return boolean
	}
	return slices.Contains([]string{"1", "true", "yes"}, strings.ToLower(supportformat.ToString(value)))
}
