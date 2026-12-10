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

func checkRules(ctx *Ctx, rules map[string][]string) error {
	if ctx == nil || ctx.panel == nil {
		return nil
	}
	return formspkg.CheckRules(ctx, rules, ctx.panel.hostRules())
}

func checkColumnRules(ctx *Ctx, name string, rules []string) error {
	if ctx == nil || ctx.panel == nil {
		return nil
	}
	return formspkg.CheckColumnRules(ctx, name, rules, ctx.panel.hostRules())
}
