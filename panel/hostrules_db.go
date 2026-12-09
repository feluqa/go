package panel

import (
	"strings"

	"go.laravel.com/db"
)

// DatabaseHostRules are unique and exists against the request's database
// connection, so Unique() and Exists() work without host code. A panel's own
// HostRules of the same name win.
func DatabaseHostRules() map[string]HostRule {
	return map[string]HostRule{
		"unique": {
			Message: "The :attribute has already been taken.",
			Check: func(ctx *Ctx, value any, params []string, _ string) (bool, string, error) {
				if value == nil || len(params) < 2 {
					return true, "", nil
				}
				q := db.Table(params[0]).WhereEq(params[1], value)
				if len(params) >= 3 && params[2] != "" && !strings.EqualFold(params[2], "null") {
					column := "id"
					if len(params) >= 4 && params[3] != "" {
						column = params[3]
					}
					q = q.WhereNe(column, params[2])
				}
				taken, err := q.Exists(ctx)

				return !taken, "", err
			},
		},
		"exists": {
			Message: "The selected :attribute is invalid.",
			Check: func(ctx *Ctx, value any, params []string, _ string) (bool, string, error) {
				if value == nil || len(params) < 2 {
					return true, "", nil
				}
				values, isList := value.([]any)
				if !isList {
					values = []any{value}
				}
				// Distinct stored values, so two rows holding one value never stand in for a missing one.
				stored, err := db.Table(params[0]).WhereIn(params[1], values).Distinct().Pluck[any](ctx, params[1])
				if err != nil {
					return false, "", err
				}
				present := map[string]bool{}
				for _, v := range stored {
					present[phpString(v)] = true
				}
				for _, v := range values {
					if !present[phpString(v)] {
						return false, "", nil
					}
				}

				return true, "", nil
			},
		},
	}
}

// hostRules are the database rules under the panel's own, as a fresh map.
func (p *Panel) hostRules() map[string]HostRule {
	out := DatabaseHostRules()
	for k, v := range p.HostRules {
		out[k] = v
	}

	return out
}
