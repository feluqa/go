package forms

import (
	"go.feluqa.numerimondes.com/data"
)

// DatabaseHostRules returns unique and exists rules backed by the request's
// database connection.
func DatabaseHostRules() map[string]HostRule {
	return map[string]HostRule{
		"unique": {
			Message: "The :attribute has already been taken.",
			Check: func(ctx Context, value any, params []string, _ string) (bool, string, error) {
				ok, err := data.Unique(ctx, value, params)
				return ok, "", err
			},
		},
		"exists": {
			Message: "The selected :attribute is invalid.",
			Check: func(ctx Context, value any, params []string, _ string) (bool, string, error) {
				ok, err := data.Exists(ctx, value, params)
				return ok, "", err
			},
		},
	}
}
