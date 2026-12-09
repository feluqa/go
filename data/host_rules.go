package data

import (
	"context"
	"strings"

	"go.feluqa.numerimondes.com/support/format"
	"go.laravel.com/db"
)

// Unique reports whether value is unused in the table and column named by
// params. An optional third parameter excludes a row ID; a fourth names its
// key column.
func Unique(ctx context.Context, value any, params []string) (bool, error) {
	if value == nil || len(params) < 2 {
		return true, nil
	}
	query := db.Table(params[0]).WhereEq(params[1], value)
	if len(params) >= 3 && params[2] != "" && !strings.EqualFold(params[2], "null") {
		column := "id"
		if len(params) >= 4 && params[3] != "" {
			column = params[3]
		}
		query = query.WhereNe(column, params[2])
	}
	taken, err := query.Exists(ctx)
	return !taken, err
}

// Exists reports whether each requested value exists in the named table and
// column. Lists require every member to have a matching row.
func Exists(ctx context.Context, value any, params []string) (bool, error) {
	if value == nil || len(params) < 2 {
		return true, nil
	}
	values, isList := value.([]any)
	if !isList {
		values = []any{value}
	}
	stored, err := db.Table(params[0]).WhereIn(params[1], values).Distinct().Pluck[any](ctx, params[1])
	if err != nil {
		return false, err
	}
	present := make(map[string]bool, len(stored))
	for _, item := range stored {
		present[format.ToString(item)] = true
	}
	for _, item := range values {
		if !present[format.ToString(item)] {
			return false, nil
		}
	}
	return true, nil
}
