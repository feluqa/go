package panel

import (
	formspkg "go.feluqa.numerimondes.com/forms"
)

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
