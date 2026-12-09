package panel

import (
	"fmt"
	"sort"
	"strings"
)

// checkColumnRules is checkRules for an inline-editable cell: a date rule's
// field parameter reads the row, which render can't see, so only its name is checked.
func checkColumnRules(ctx *Ctx, name string, rules []string) error {
	known := map[string][]string{name: rules}
	for _, rule := range rules {
		rname, raw, has := strings.Cut(rule, ":")
		if dateRules[rname] != nil && has {
			known[raw] = nil
		}
	}

	return checkRules(ctx, known)
}

// checkRules fails a form's render on a rule its submit could not run: an
// unknown rule name, a bad pattern, or a date rule whose parameter is neither
// a date nor a key of the form. Laravel only finds these on submit.
func checkRules(ctx *Ctx, rules map[string][]string) error {
	if ctx == nil || ctx.panel == nil {
		return nil
	}
	hostRules := ctx.panel.hostRules()
	keys := make([]string, 0, len(rules))
	for key := range rules {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		for _, rule := range rules[key] {
			if err := checkRule(ctx, rule, rules, hostRules); err != nil {
				return fmt.Errorf("panel: field %q: rule %q: %w", key, rule, err)
			}
		}
	}

	return nil
}

func checkRule(ctx *Ctx, rule string, rules map[string][]string, hostRules map[string]HostRule) error {
	name, raw, has := strings.Cut(rule, ":")
	params := ruleParams(name, raw, has)
	switch {
	case markers[name], name == "confirmed", name == "distinct":
		return nil
	case name == "regex" || name == "not_regex":
		_, err := pcre(strings.Join(params, ","))

		return err
	case dateRules[name] != nil:
		return checkDateParam(ctx, params, rules)
	case name == "date_format":
		if len(params) == 0 {
			return fmt.Errorf("takes a format")
		}
		for _, format := range params {
			if _, err := phpLayout(format); err != nil {
				return err
			}
		}

		return nil
	}
	if _, ok := checks[name]; ok {
		return nil
	}
	if _, ok := hostRules[name]; ok {
		return nil
	}

	return fmt.Errorf("not supported; register it in Panel.HostRules")
}

func checkDateParam(ctx *Ctx, params []string, rules map[string][]string) error {
	if len(params) != 1 {
		return fmt.Errorf("takes one date or field")
	}
	if _, ok := dateExpression(ctx, params[0]); ok {
		return nil
	}
	if _, ok := rules[params[0]]; ok {
		return nil
	}

	return fmt.Errorf("%q is neither a date (a Y-m-d date, now, today, tomorrow, yesterday) nor a field of this form", params[0])
}
