package forms

import (
	"fmt"
	"sort"
	"strings"
)

// CheckRules validates rule syntax and parameters before the form is rendered.
// Unknown rules, malformed patterns, and invalid date references fail early.
func CheckRules(ctx Context, rules map[string][]string, hostRules map[string]HostRule) error {
	if ctx == nil {
		return nil
	}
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

// CheckColumnRules checks rules for an inline editable column. A date rule may
// refer to another row field that is unavailable during the render-time check.
func CheckColumnRules(ctx Context, name string, rules []string, hostRules map[string]HostRule) error {
	known := map[string][]string{name: rules}
	for _, rule := range rules {
		rname, raw, has := strings.Cut(rule, ":")
		if dateRules[rname] != nil && has {
			known[raw] = nil
		}
	}
	return CheckRules(ctx, known, hostRules)
}

func checkRule(ctx Context, rule string, rules map[string][]string, hostRules map[string]HostRule) error {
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

	return fmt.Errorf("not supported; register it in the host rules")
}

func checkDateParam(ctx Context, params []string, rules map[string][]string) error {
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
