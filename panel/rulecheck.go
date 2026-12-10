package panel

import (
	formspkg "go.feluqa.numerimondes.com/forms"
)

// hostRules are the database rules under the panel's own, as a fresh map.
func (p *Panel) hostRules() map[string]formspkg.HostRule {
	out := formspkg.DatabaseHostRules()
	for k, v := range p.HostRules {
		out[k] = v
	}

	return out
}
