package forms

import (
	"fmt"
	querydata "go.feluqa.numerimondes.com/data"
	supportformat "go.feluqa.numerimondes.com/support/format"
	"strings"
	"time"
)

// dateRules compare a date with a date expression or another field, as
// Laravel's after / before / after_or_equal / before_or_equal / date_equals.
var dateRules = map[string]func(value, other int64) bool{
	"after":           func(v, o int64) bool { return v > o },
	"after_or_equal":  func(v, o int64) bool { return v >= o },
	"before":          func(v, o int64) bool { return v < o },
	"before_or_equal": func(v, o int64) bool { return v <= o },
	"date_equals":     func(v, o int64) bool { return v == o },
}

// passesDateRule is Laravel's compareDates: the parameter is read as a date
// first, else as the key of another field ("*" takes this key's indices). An
// empty other field compares as PHP compares an int with null: after and
// after_or_equal pass, the rest fail.
func passesDateRule(ctx Context, in ruleInput, t target) bool {
	value, ok := dateValue(ctx, in.value)
	if !ok || len(in.params) == 0 {
		return false
	}
	other, ok := dateExpression(ctx, in.params[0])
	if !ok {
		other, ok = dateValue(ctx, querydata.Get(in.data, dependentKey(in.params[0], t)))
	}
	if !ok {
		return in.name == "after" || in.name == "after_or_equal"
	}

	return dateRules[in.name](value.Unix(), other.Unix())
}

func dateValue(ctx Context, value any) (time.Time, bool) {
	s, ok := value.(string)
	if !ok {
		return time.Time{}, false
	}

	return dateExpression(ctx, s)
}

// dateExpression reads a date, a datetime or one of strtotime's words
// (now, today, tomorrow, yesterday) in the app timezone.
func dateExpression(ctx Context, expr string) (time.Time, bool) {
	loc := location(ctx)
	now := time.Now().In(loc)
	midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	switch strings.ToLower(strings.TrimSpace(expr)) {
	case "now":
		return now, true
	case "today", "midnight":
		return midnight, true
	case "tomorrow":
		return midnight.AddDate(0, 0, 1), true
	case "yesterday":
		return midnight.AddDate(0, 0, -1), true
	}
	if !isDate(expr) {
		return time.Time{}, false
	}

	return supportformat.ParseMoment(location(ctx), expr)
}

// dependentKey puts the validated key's "*" indices into another field's key,
// as Laravel does for the parameters of dependent rules.
func dependentKey(other string, t target) string {
	if !strings.Contains(other, "*") {
		return other
	}
	pattern, key := strings.Split(t.pattern, "."), strings.Split(t.key, ".")
	indices := []string{}
	for i, part := range pattern {
		if part == "*" && i < len(key) {
			indices = append(indices, key[i])
		}
	}
	parts := strings.Split(other, ".")
	for i, part := range parts {
		if part == "*" && len(indices) > 0 {
			parts[i], indices = indices[0], indices[1:]
		}
	}

	return strings.Join(parts, ".")
}

// dateReplacement is :date: the expression itself, or the other field's label.
func dateReplacement(ctx Context, param string, attribute func(string) string) string {
	if _, ok := dateExpression(ctx, param); ok || param == "" {
		return param
	}

	return attribute(param)
}

var phpLayoutTokens = map[rune]string{
	'd': "02", 'j': "2", 'D': "Mon", 'l': "Monday", 'm': "01", 'n': "1", 'M': "Jan", 'F': "January",
	'Y': "2006", 'y': "06", 'H': "15", 'h': "03", 'g': "3", 'i': "04", 's': "05", 'A': "PM", 'a': "pm",
	'P': "-07:00", 'O': "-0700", 'T': "MST",
}

// phpLayout turns a PHP date format into a Go layout; a token Go cannot parse is an error.
func phpLayout(format string) (string, error) {
	var out strings.Builder
	runes := []rune(format)
	for i := 0; i < len(runes); i++ {
		ch := runes[i]
		if ch == '\\' && i+1 < len(runes) {
			i++
			if isASCIILetter(runes[i]) {
				return "", fmt.Errorf("the escaped letter %q is not supported", runes[i])
			}
			out.WriteRune(runes[i])
			continue
		}
		if layout, ok := phpLayoutTokens[ch]; ok {
			out.WriteString(layout)
			continue
		}
		if isASCIILetter(ch) {
			return "", fmt.Errorf("the format character %q is not supported", ch)
		}
		out.WriteRune(ch)
	}

	return out.String(), nil
}

// passesDateFormat is Laravel's date_format: the value parses with one of the
// formats and formats back to itself.
func passesDateFormat(ctx Context, in ruleInput) (bool, error) {
	s, ok := in.value.(string)
	if !ok {
		return false, nil
	}
	for _, format := range in.params {
		layout, err := phpLayout(format)
		if err != nil {
			return false, err
		}
		if t, err := time.ParseInLocation(layout, s, location(ctx)); err == nil && supportformat.PHPDate(t, format) == s {
			return true, nil
		}
	}

	return false, nil
}

func isASCIILetter(ch rune) bool { return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') }
