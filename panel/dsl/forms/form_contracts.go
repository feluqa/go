package forms

import (
	"encoding/json"
	formspkg "go.feluqa.numerimondes.com/forms"
	"go.feluqa.numerimondes.com/panel/request"
	"strings"
)

// PickTranslation chooses the default content locale or the first nonempty translation.
func PickTranslation(ctx *request.Ctx, raw any) any {
	value := raw
	if s, ok := raw.(string); ok && strings.HasPrefix(s, "{") {
		var decoded map[string]any
		if json.Unmarshal([]byte(s), &decoded) == nil {
			value = decoded
		}
	}
	m, ok := value.(map[string]any)
	if !ok {
		if s, isString := raw.(string); isString && strings.HasPrefix(s, `"`) {
			var decoded string
			if json.Unmarshal([]byte(s), &decoded) == nil {
				return decoded
			}
		}

		return raw
	}
	filled := func(v any) bool { return v != nil && v != "" }
	if preferred := m[ctx.DefaultLocale()]; filled(preferred) {
		return preferred
	}
	for _, locale := range ctx.ContentLocales {
		if filled(m[locale]) {
			return m[locale]
		}
	}
	for _, v := range m {
		if filled(v) {
			return v
		}
	}

	return nil
}

// CheckRules checks the declared rules against the host validation registry.
func CheckRules(ctx *request.Ctx, rules map[string][]string) error {
	if ctx == nil || ctx.HostRules == nil {
		return nil
	}
	return formspkg.CheckRules(ctx, rules, ctx.HostRules())
}

// CheckColumnRules checks inline-edit rules for the named column.
func CheckColumnRules(ctx *request.Ctx, name string, rules []string) error {
	if ctx == nil || ctx.HostRules == nil {
		return nil
	}
	return formspkg.CheckColumnRules(ctx, name, rules, ctx.HostRules())
}
