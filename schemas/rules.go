package schemas

import (
	"feluqa.com/support"
	supportformat "feluqa.com/support/format"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// AppendRules adds Laravel rule strings without duplicates. A regex rule must
// come as its own list element: "|" inside the pattern would be split.
func AppendRules(owner string, existing []string, rules []string) []string {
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

// ToConstraints maps rules onto the client's constraint vocabulary; other rules are server-only.
func ToConstraints(rules []string) map[string]any {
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
		return support.AnyList(ParseCSV(value))
	case "min", "max":
		if IsNumeric(value) {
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

// IsNumeric reports whether a value has a numeric string or scalar form.
func IsNumeric(value any) bool {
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
