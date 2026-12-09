package panel

import (
	"fmt"
	"go.feluqa.numerimondes.com/schemas"
	supportformat "go.feluqa.numerimondes.com/support/format"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// appendRules appends Laravel rule strings, deduplicated. A regex rule must
// come as its own list element: "|" inside the pattern would be split.
func appendRules(owner string, existing []string, rules []string) []string {
	var list []string
	for _, rule := range rules {
		if strings.Contains(rule, "regex:") {
			list = append(list, rule)
			continue
		}
		list = append(list, strings.Split(rule, "|")...)
	}
	out := slices.Clone(existing)
	for _, rule := range list {
		if rule != "" && !slices.Contains(out, rule) {
			out = append(out, rule)
		}
	}

	return out
}

var (
	valuelessConstraints = []string{"required", "email", "url", "integer"}
	valuedConstraints    = []string{"min", "max", "regex", "in"}
)

// toConstraints maps rules onto the client's constraint vocabulary; other rules are server-only.
func toConstraints(rules []string) map[string]any {
	out := map[string]any{}
	for _, rule := range rules {
		name, value, hasValue := strings.Cut(rule, ":")
		switch {
		case slices.Contains(valuelessConstraints, name):
			out[name] = true
		case slices.Contains(valuedConstraints, name) && hasValue:
			out[name] = castConstraint(name, value)
		}
	}

	return out
}

func castConstraint(name, value string) any {
	switch name {
	case "in":
		return toAnyList(ParseCSV(value))
	case "min", "max":
		if isNumeric(value) {
			if n, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64); err == nil {
				return n
			}
			f, _ := strconv.ParseFloat(strings.TrimSpace(value), 64)
			return f
		}
	case "regex":
		return barePattern(value)
	}

	return value
}

var numericPattern = regexp.MustCompile(`(?i)^\s*[+-]?(\d+\.?\d*|\.\d+)(e[+-]?\d+)?\s*$`)

func isNumeric(value any) bool {
	switch v := value.(type) {
	case string:
		return numericPattern.MatchString(v)
	default:
		_, ok := supportformat.ToFloat(value)
		return ok
	}
}

// ParseCSV is str_getcsv for one line: quoted values may contain commas and doubled quotes.
func ParseCSV(line string) []string {
	out := []string{}
	at := 0
	for at <= len(line) {
		value, end := readCell(line, at)
		out = append(out, value)
		at = end + 1
	}

	return out
}

func readCell(line string, at int) (string, int) {
	if at >= len(line) || line[at] != '"' {
		comma := strings.IndexByte(line[min(at, len(line)):], ',')
		if comma == -1 {
			return line[min(at, len(line)):], len(line)
		}
		return line[at : at+comma], at + comma
	}
	var value strings.Builder
	i := at + 1
	for i < len(line) && !(line[i] == '"' && (i+1 >= len(line) || line[i+1] != '"')) {
		value.WriteByte(line[i])
		if line[i] == '"' {
			i += 2
		} else {
			i++
		}
	}
	comma := strings.IndexByte(line[min(i, len(line)):], ',')
	if comma == -1 {
		return value.String(), len(line)
	}

	return value.String(), i + comma
}

// barePattern turns a PCRE "/pat/i" into a bare "pat" the client feeds to new RegExp.
func barePattern(value string) string {
	if value == "" {
		return value
	}
	delimiter := value[:1]
	end := strings.LastIndex(value, delimiter)
	if end < 1 {
		return value
	}

	return value[1:end]
}

// condToRequiredRule is the Laravel rule that reproduces a field-comparison Cond.
func condToRequiredRule(cond schemas.Cond) string {
	f := cond.Field()
	value := cond.Data()["value"]
	switch cond.Operator() {
	case "eq":
		return "required_if:" + f + "," + ruleValue(value)
	case "in":
		return "required_if:" + f + "," + ruleList(value)
	case "neq":
		return "required_unless:" + f + "," + ruleValue(value)
	case "notIn":
		return "required_unless:" + f + "," + ruleList(value)
	case "notEmpty":
		return "required_with:" + f
	case "truthy":
		return "required_if_accepted:" + f
	case "empty":
		return "required_without:" + f
	}
	panic(fmt.Sprintf("panel: RequiredIf: operator %q is not supported server-side", cond.Operator()))
}

func ruleValue(value any) string {
	text := "null"
	switch v := value.(type) {
	case nil:
	case bool:
		text = strconv.FormatBool(v)
	default:
		text = phpString(v)
	}
	if strings.Contains(text, ",") {
		panic(fmt.Sprintf("panel: RequiredIf: value %q contains a comma, which a Laravel rule string cannot encode", text))
	}

	return text
}

func ruleList(values any) string {
	parts := []string{}
	for _, value := range asList(values) {
		parts = append(parts, ruleValue(value))
	}

	return strings.Join(parts, ",")
}

func toAnyList[T any](in []T) []any {
	out := make([]any, len(in))
	for i, v := range in {
		out[i] = v
	}

	return out
}
