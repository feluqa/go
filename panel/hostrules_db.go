package panel

import (
	datapkg "go.feluqa.numerimondes.com/data"
	formspkg "go.feluqa.numerimondes.com/forms"
)

// DatabaseHostRules are unique and exists against the request's database
// connection, so Unique() and Exists() work without host code. A panel's own
// HostRules of the same name win.
func DatabaseHostRules() map[string]formspkg.HostRule {
	return map[string]formspkg.HostRule{
		"unique": {
			Message: "The :attribute has already been taken.",
			Check: func(ctx formspkg.Context, value any, params []string, _ string) (bool, string, error) {
				ok, err := datapkg.Unique(ctx, value, params)
				return ok, "", err
			},
		},
		"exists": {
			Message: "The selected :attribute is invalid.",
			Check: func(ctx formspkg.Context, value any, params []string, _ string) (bool, string, error) {
				ok, err := datapkg.Exists(ctx, value, params)
				return ok, "", err
			},
		},
	}
}

// hostRules are the database rules under the panel's own, as a fresh map.
func (p *Panel) hostRules() map[string]formspkg.HostRule {
	out := DatabaseHostRules()
	for k, v := range p.HostRules {
		out[k] = v
	}

	return out
}
