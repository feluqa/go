package panel

import (
	"encoding/json"
	"fmt"
	querydata "go.feluqa.numerimondes.com/data"
	"math"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dlclark/regexp2"
	"go.feluqa.numerimondes.com/schemas"
	supportformat "go.feluqa.numerimondes.com/support/format"
)

// HostRule is a rule the host implements, e.g. unique/exists against its own database.
// Check returns ok, or a failure message of its own ("" uses Message).
type HostRule struct {
	Check   func(ctx *Ctx, value any, params []string, key string) (ok bool, message string, err error)
	Message string
	// withData is Check with the data under validation, for package rules.
	withData func(ctx *Ctx, data any, value any, params []string, key string) (bool, string, error)
}

// ValidateOptions tunes one Validate run.
type ValidateOptions struct {
	// Attributes are field labels by rule key: they replace :attribute in messages.
	Attributes map[string]string
	// HostRules are rules the host implements (unique, exists, …).
	HostRules map[string]HostRule
	// Messages override templates by rule ("required", "max.string"); default: the ctx's.
	Messages map[string]string
}

// ValidationErrors are the failures by concrete key, each with its messages.
type ValidationErrors map[string][]string

// Validate is Laravel's Validator over the DSL's rule strings. An unknown rule or a
// bad pattern is an error, never a pass: validation fails closed.
func Validate(ctx *Ctx, data map[string]any, rules map[string][]string, opts ValidateOptions) (map[string]any, ValidationErrors, error) {
	patterns := make([]string, 0, len(rules))
	for pattern := range rules {
		patterns = append(patterns, pattern)
	}
	sort.Strings(patterns)
	errs := ValidationErrors{}
	validated := map[string]any{}
	for _, pattern := range patterns {
		list := rules[pattern]
		for _, key := range expandKey(data, pattern) {
			present := dataHas(data, key)
			if !present && contains(list, "sometimes") {
				continue
			}
			messages, err := checkKey(ctx, data, target{key: key, pattern: pattern, list: list}, opts)
			if err != nil {
				return nil, nil, err
			}
			if len(messages) > 0 {
				errs[key] = messages
			} else if present {
				querydata.Set(validated, key, validatedValue(querydata.Get(data, key), pattern, list, patterns, ctx.ContentLocales))
			}
		}
	}
	if len(errs) > 0 {
		return nil, errs, nil
	}
	out, _ := finishLists(validated, any(data)).(map[string]any)

	return out, nil, nil
}

// validatedValue is Laravel's excludeUnvalidatedArrayKeys: an array whose
// members have rules of their own is only a container, rebuilt from those
// members, so an undeclared key is not handed on. A translatable field's
// container keeps the keys of locales the site does not edit, so turning a
// language off and on again keeps its translations.
func validatedValue(value any, pattern string, list, patterns, locales []string) any {
	if !contains(list, "array") {
		return value
	}
	switch value.(type) {
	case map[string]any, []any:
	default:
		return value
	}
	if !slices.ContainsFunc(patterns, func(other string) bool { return strings.HasPrefix(other, pattern+".") }) {
		return value
	}
	out := map[string]any{}
	if m, ok := value.(map[string]any); ok && translatableContainer(pattern, patterns, locales) {
		for key, v := range m {
			if !contains(locales, key) && localeKeyRe.MatchString(key) && sameShape(v, m, locales) {
				out[key] = v
			}
		}
	}

	return out
}

// sameShape: an inactive locale's value is null or of the kind an active
// locale of the field sent (a string when none did), so a kept translation
// is never a shape the field could not hold.
func sameShape(value any, translations map[string]any, locales []string) bool {
	if value == nil {
		return true
	}
	want := ""
	for _, locale := range locales {
		if v := translations[locale]; v != nil {
			want = jsonKind(v)

			break
		}
	}
	if want == "" {
		want = "string"
	}

	return jsonKind(value) == want
}

func jsonKind(v any) string {
	switch v.(type) {
	case string:
		return "string"
	case map[string]any:
		return "object"
	case []any:
		return "array"
	case bool:
		return "bool"
	}

	return "number"
}

// localeKeyRe is a locale code: en, uk, pt_BR, zh-Hant.
var localeKeyRe = regexp.MustCompile(`^[a-z]{2,3}([_-][A-Za-z0-9]{2,8})?$`)

// translatableContainer: pattern's member rules are one per content locale,
// as translatableRules writes them.
func translatableContainer(pattern string, patterns, locales []string) bool {
	if len(locales) == 0 {
		return false
	}
	for _, other := range patterns {
		rest, ok := strings.CutPrefix(other, pattern+".")
		if !ok {
			continue
		}
		locale, _, _ := strings.Cut(rest, ".")
		if !contains(locales, locale) {
			return false
		}
	}
	for _, locale := range locales {
		if !contains(patterns, pattern+"."+locale) {
			return false
		}
	}

	return true
}

type target struct {
	key, pattern string
	list         []string
}

type ruleInput struct {
	key, name string
	value     any
	params    []string
	data      any
	sizeKind  string
}

var markers = map[string]bool{"sometimes": true, "bail": true, "nullable": true}

var implicitRules = map[string]bool{
	"accepted": true, "filled": true, "present": true, "required": true, "required_if": true,
	"required_if_accepted": true, "required_unless": true, "required_with": true, "required_without": true,
}

func checkKey(ctx *Ctx, data any, t target, opts ValidateOptions) ([]string, error) {
	value := querydata.Get(data, t.key)
	present := dataHas(data, t.key)
	skipOptional := !present || (contains(t.list, "nullable") && value == nil)
	kind := sizeKind(t.list, value)
	bail := contains(t.list, "bail")
	messages := []string{}
	for _, rule := range t.list {
		if markers[rule] {
			continue
		}
		name, raw, hasRaw := strings.Cut(rule, ":")
		implicit := implicitRules[name]
		if !implicit && skipOptional {
			continue
		}
		in := ruleInput{key: t.key, name: name, value: value, params: ruleParams(name, raw, hasRaw), data: data, sizeKind: kind}
		ok, custom, err := passes(ctx, in, t, opts)
		if err != nil {
			return nil, fmt.Errorf("rule %q on %q: %w", rule, t.pattern, err)
		}
		if ok {
			continue
		}
		if custom == "" {
			custom = ruleMessage(ctx, in, t, opts)
		}
		messages = append(messages, custom)
		if implicit || bail {
			break
		}
	}

	return messages, nil
}

func ruleParams(name, raw string, has bool) []string {
	if !has {
		return nil
	}
	if strings.HasSuffix(name, "regex") {
		return []string{raw}
	}

	return schemas.ParseCSV(raw)
}

func passes(ctx *Ctx, in ruleInput, t target, opts ValidateOptions) (bool, string, error) {
	switch in.name {
	case "confirmed":
		other := in.key + "_confirmation"

		return dataHas(in.data, other) && looseEqual(querydata.Get(in.data, other), in.value), "", nil
	case "distinct":
		if strings.Contains(t.pattern, "*") {
			return distinctAmongSiblings(in, t), "", nil
		}
	case "regex", "not_regex":
		re, err := pcre(strings.Join(in.params, ","))
		if err != nil {
			return false, "", err
		}
		matched, err := re.MatchString(text(in.value))
		if err != nil {
			return false, "", err
		}

		return matched == (in.name == "regex"), "", nil
	}
	if _, ok := dateRules[in.name]; ok {
		return passesDateRule(ctx, in, t), "", nil
	}
	if in.name == "date_format" {
		ok, err := passesDateFormat(ctx, in)

		return ok, "", err
	}
	if check, ok := checks[in.name]; ok {
		return check(in), "", nil
	}
	host, ok := opts.HostRules[in.name]
	if !ok {
		return false, "", fmt.Errorf("validation rule %q is not supported; register it as a host rule", in.name)
	}

	if host.withData != nil {
		return host.withData(ctx, in.data, in.value, in.params, t.key)
	}

	return host.Check(ctx, in.value, in.params, t.key)
}

func distinctAmongSiblings(in ruleInput, t target) bool {
	norm := func(v any) string {
		if contains(in.params, "strict") {
			raw, _ := json.Marshal(v)

			return string(raw)
		}
		s := text(v)
		if s == "" && v != nil {
			raw, _ := json.Marshal(v)
			s = string(raw)
		}
		if contains(in.params, "ignore_case") {
			s = strings.ToLower(s)
		}

		return s
	}
	own := norm(in.value)
	for _, key := range expandKey(in.data, t.pattern) {
		if key != t.key && norm(querydata.Get(in.data, key)) == own {
			return false
		}
	}

	return true
}

func sizeKind(list []string, value any) string {
	for _, rule := range list {
		name, _, _ := strings.Cut(rule, ":")
		if name == "numeric" || name == "integer" || name == "decimal" {
			return "numeric"
		}
	}
	if _, ok := value.([]any); ok || contains(list, "array") {
		return "array"
	}
	if _, ok := value.(map[string]any); ok {
		return "array"
	}

	return "string"
}

// pcre compiles a PHP-delimited pattern (/…/flags); lookaround is supported.
func pcre(param string) (*regexp2.Regexp, error) {
	if len(param) < 2 {
		return nil, fmt.Errorf("invalid pattern %q", param)
	}
	delimiter := param[:1]
	end := strings.LastIndex(param, delimiter)
	if end <= 0 {
		return nil, fmt.Errorf("pattern %q has no closing delimiter", param)
	}
	var options regexp2.RegexOptions
	for _, flag := range param[end+1:] {
		switch flag {
		case 'i':
			options |= regexp2.IgnoreCase
		case 'm':
			options |= regexp2.Multiline
		case 's':
			options |= regexp2.Singleline
		case 'u':
		default:
			return nil, fmt.Errorf("pattern %q has an unsupported flag %q", param, flag)
		}
	}
	re, err := regexp2.Compile(param[1:end], options)
	if err != nil {
		return nil, err
	}
	re.MatchTimeout = time.Second

	return re, nil
}

func ruleMessage(ctx *Ctx, in ruleInput, t target, opts ValidateOptions) string {
	attribute := func(key string) string {
		if label, ok := opts.Attributes[key]; ok {
			return label
		}

		return humanizeKey(key)
	}
	first, second := "", ""
	if len(in.params) > 0 {
		first = in.params[0]
	}
	if len(in.params) > 1 {
		second = in.params[1]
	}
	attr, ok := opts.Attributes[t.pattern]
	if !ok {
		attr = attribute(t.key)
	}
	value := displayValue(querydata.Get(in.data, first))
	if in.name == "multiple_of" {
		value = first
	}
	maxValue := second
	if in.name == "max" {
		maxValue = first
	}
	replacements := map[string]string{
		"attribute": attr, "other": attribute(first), "value": value,
		"values": valuesReplacement(in.name, in.params, attribute),
		"min":    first, "max": maxValue, "size": first, "digits": first,
		"date": dateReplacement(ctx, first, attribute), "format": first,
	}

	return formatMessage(messageTemplate(ctx, in, opts), replacements)
}

func messageTemplate(ctx *Ctx, in ruleInput, opts ValidateOptions) string {
	custom := opts.Messages
	if custom == nil && ctx != nil {
		custom = ctx.ValidationMessages
	}
	for _, key := range []string{in.name + "." + in.sizeKind, in.name} {
		if text, ok := custom[key]; ok {
			return text
		}
	}
	for _, key := range []string{in.name + "." + in.sizeKind, in.name} {
		if text, ok := validationMessages[key]; ok {
			return text
		}
	}
	if host, ok := opts.HostRules[in.name]; ok && host.Message != "" {
		return host.Message
	}

	return "The :attribute field is invalid."
}

func valuesReplacement(name string, params []string, attribute func(string) string) string {
	if name == "required_with" || name == "required_without" {
		labels := make([]string, len(params))
		for i, p := range params {
			labels[i] = attribute(p)
		}

		return strings.Join(labels, " / ")
	}
	if strings.HasPrefix(name, "required_") && len(params) > 0 {
		return strings.Join(params[1:], ", ")
	}

	return strings.Join(params, ", ")
}

func displayValue(value any) string {
	switch v := value.(type) {
	case bool:
		return strconv.FormatBool(v)
	case nil:
		return "empty"
	}

	return phpString(value)
}

var placeholder = regexp.MustCompile(`:([a-z]+)`)

func formatMessage(template string, replacements map[string]string) string {
	return placeholder.ReplaceAllStringFunc(template, func(match string) string {
		if value, ok := replacements[match[1:]]; ok {
			return value
		}

		return match
	})
}

var camelBoundary = regexp.MustCompile(`([a-z\d])([A-Z])`)

// humanizeKey is Laravel's fallback attribute name: snake_case, underscores as spaces.
func humanizeKey(key string) string {
	return strings.ReplaceAll(strings.ToLower(camelBoundary.ReplaceAllString(key, "${1}_${2}")), "_", " ")
}

func contains(list []string, item string) bool {
	for _, x := range list {
		if x == item {
			return true
		}
	}

	return false
}

// filled is Laravel's validateRequired: nil, a blank string and an empty list are missing.
func filled(value any) bool { return !isBlank(value) }

func text(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case float64, int, int64, json.Number:
		return phpString(x)
	}

	return ""
}

func looseEqual(a, b any) bool {
	ra, _ := json.Marshal(a)
	rb, _ := json.Marshal(b)

	return string(ra) == string(rb)
}

func matchesAny(value any, params []string) bool {
	if b, ok := value.(bool); ok {
		if b {
			return contains(params, "true") || contains(params, "1")
		}

		return contains(params, "false") || contains(params, "0")
	}
	if value == nil {
		return contains(params, "null")
	}

	return contains(params, phpString(value))
}

func sizeOf(in ruleInput) float64 {
	if in.sizeKind == "numeric" && schemas.IsNumeric(in.value) {
		f, _ := supportformat.ToFloat(in.value)

		return f
	}
	switch v := in.value.(type) {
	case []any:
		return float64(len(v))
	case map[string]any:
		return float64(len(v))
	}

	return float64(utf8.RuneCountInString(phpString(in.value)))
}

func param(in ruleInput, i int) float64 {
	if i >= len(in.params) {
		return math.NaN()
	}
	f, err := strconv.ParseFloat(in.params[i], 64)
	if err != nil {
		return math.NaN()
	}

	return f
}

func others(in ruleInput) []any {
	out := make([]any, len(in.params))
	for i, p := range in.params {
		out[i] = querydata.Get(in.data, p)
	}

	return out
}

func requiredWhen(condition func(ruleInput) bool) func(ruleInput) bool {
	return func(in ruleInput) bool { return !condition(in) || filled(in.value) }
}

var (
	alphaRe     = regexp.MustCompile(`^[\p{L}\p{M}]+$`)
	alphaDashRe = regexp.MustCompile(`^[\p{L}\p{M}\p{N}_-]+$`)
	alphaNumRe  = regexp.MustCompile(`^[\p{L}\p{M}\p{N}]+$`)
	digitsRe    = regexp.MustCompile(`^\d+$`)
	emailRe     = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	integerRe   = regexp.MustCompile(`^[+-]?\d+$`)
	uuidRe      = regexp.MustCompile(`(?i)^[\da-f]{8}-[\da-f]{4}-[\da-f]{4}-[\da-f]{4}-[\da-f]{12}$`)
	ymdRe       = regexp.MustCompile(`^(\d{4})-(\d{2})-(\d{2})`)
	schemeRe    = regexp.MustCompile(`(?i)^([a-z][a-z0-9+.-]*)://`)
)

var accepted = []string{"yes", "on", "1", "true"}

func isAccepted(v any) bool {
	if b, ok := v.(bool); ok {
		return b
	}

	return contains(accepted, text(v))
}

var checks map[string]func(ruleInput) bool

// allowedKeys is Laravel's array:a,b: with params, every key must be one of them.
func allowedKeys(value map[string]any, keys []string) bool {
	if len(keys) == 0 {
		return true
	}
	for key := range value {
		if !contains(keys, key) {
			return false
		}
	}

	return true
}

func init() {
	checks = map[string]func(ruleInput) bool{
		"accepted": func(in ruleInput) bool { return isAccepted(in.value) },
		"alpha": func(in ruleInput) bool {
			s, ok := in.value.(string)

			return ok && alphaRe.MatchString(s)
		},
		"alpha_dash": func(in ruleInput) bool { return alphaDashRe.MatchString(text(in.value)) },
		"alpha_num":  func(in ruleInput) bool { return alphaNumRe.MatchString(text(in.value)) },
		"array": func(in ruleInput) bool {
			switch v := in.value.(type) {
			case []any:
				return len(in.params) == 0
			case map[string]any:
				return allowedKeys(v, in.params)
			}

			return false
		},
		"between": func(in ruleInput) bool { return sizeOf(in) >= param(in, 0) && sizeOf(in) <= param(in, 1) },
		"boolean": func(in ruleInput) bool {
			switch v := in.value.(type) {
			case bool:
				return true
			case float64:
				return v == 0 || v == 1
			case int:
				return v == 0 || v == 1
			case string:
				return v == "0" || v == "1"
			}

			return false
		},
		"date": func(in ruleInput) bool {
			s, ok := in.value.(string)

			return ok && isDate(s)
		},
		"different": func(in ruleInput) bool {
			for _, other := range others(in) {
				if looseEqual(other, in.value) {
					return false
				}
			}

			return true
		},
		"digits": func(in ruleInput) bool {
			s := text(in.value)

			return digitsRe.MatchString(s) && float64(len(s)) == param(in, 0)
		},
		"digits_between": func(in ruleInput) bool {
			s := text(in.value)

			return digitsRe.MatchString(s) && float64(len(s)) >= param(in, 0) && float64(len(s)) <= param(in, 1)
		},
		"distinct": func(in ruleInput) bool {
			list, ok := in.value.([]any)
			if !ok {
				return true
			}
			seen := map[string]bool{}
			for _, item := range list {
				key := phpString(item)
				if seen[key] {
					return false
				}
				seen[key] = true
			}

			return true
		},
		"email":     func(in ruleInput) bool { return emailRe.MatchString(text(in.value)) },
		"ends_with": func(in ruleInput) bool { return anyAffix(in, strings.HasSuffix) },
		"filled":    func(in ruleInput) bool { return filled(in.value) },
		"in": func(in ruleInput) bool {
			if list, ok := in.value.([]any); ok {
				for _, item := range list {
					if !matchesAny(item, in.params) {
						return false
					}
				}

				return true
			}

			return matchesAny(in.value, in.params)
		},
		"integer": func(in ruleInput) bool { return integerRe.MatchString(text(in.value)) },
		"json": func(in ruleInput) bool {
			s, ok := in.value.(string)

			return ok && json.Valid([]byte(s))
		},
		"lowercase": func(in ruleInput) bool { return text(in.value) == strings.ToLower(text(in.value)) },
		"max":       func(in ruleInput) bool { return sizeOf(in) <= param(in, 0) },
		"min":       func(in ruleInput) bool { return sizeOf(in) >= param(in, 0) },
		"multiple_of": func(in ruleInput) bool {
			f, _ := supportformat.ToFloat(in.value)
			return schemas.IsNumeric(in.value) && math.Mod(f, param(in, 0)) == 0
		},
		"not_in":   func(in ruleInput) bool { return !matchesAny(in.value, in.params) },
		"numeric":  func(in ruleInput) bool { return schemas.IsNumeric(in.value) },
		"present":  func(in ruleInput) bool { return dataHas(in.data, in.key) },
		"required": func(in ruleInput) bool { return filled(in.value) },
		"required_if": requiredWhen(func(in ruleInput) bool {
			return len(in.params) > 0 && matchesAny(others(in)[0], in.params[1:])
		}),
		"required_if_accepted": requiredWhen(func(in ruleInput) bool { return len(in.params) > 0 && isAccepted(others(in)[0]) }),
		"required_unless": requiredWhen(func(in ruleInput) bool {
			return len(in.params) > 0 && !matchesAny(others(in)[0], in.params[1:])
		}),
		"required_with": requiredWhen(func(in ruleInput) bool {
			for _, other := range others(in) {
				if filled(other) {
					return true
				}
			}

			return false
		}),
		"required_without": requiredWhen(func(in ruleInput) bool {
			for _, other := range others(in) {
				if !filled(other) {
					return true
				}
			}

			return false
		}),
		"same":        func(in ruleInput) bool { return len(in.params) > 0 && looseEqual(others(in)[0], in.value) },
		"size":        func(in ruleInput) bool { return sizeOf(in) == param(in, 0) },
		"starts_with": func(in ruleInput) bool { return anyAffix(in, strings.HasPrefix) },
		"string": func(in ruleInput) bool {
			_, ok := in.value.(string)

			return ok
		},
		"uppercase": func(in ruleInput) bool { return text(in.value) == strings.ToUpper(text(in.value)) },
		"url":       func(in ruleInput) bool { return isURL(text(in.value), in.params) },
		"uuid":      func(in ruleInput) bool { return uuidRe.MatchString(text(in.value)) },
	}
}

func anyAffix(in ruleInput, has func(s, affix string) bool) bool {
	for _, p := range in.params {
		if has(text(in.value), p) {
			return true
		}
	}

	return false
}

func isDate(value string) bool {
	if m := ymdRe.FindStringSubmatch(value); m != nil {
		y, _ := strconv.Atoi(m[1])
		mo, _ := strconv.Atoi(m[2])
		d, _ := strconv.Atoi(m[3])
		real := time.Date(y, time.Month(mo), d, 0, 0, 0, 0, time.UTC)
		if int(real.Month()) != mo || real.Day() != d {
			return false
		}
	}
	_, ok := supportformat.ParseMoment(nil, value)

	return ok
}

var scriptSchemes = []string{"javascript", "vbscript"}

func isURL(value string, protocols []string) bool {
	m := schemeRe.FindStringSubmatch(value)
	if m == nil {
		return false
	}
	scheme := strings.ToLower(m[1])
	if _, err := url.Parse(value); err != nil || contains(scriptSchemes, scheme) {
		return false
	}
	if len(protocols) == 0 {
		return true
	}
	for _, p := range protocols {
		if strings.ToLower(p) == scheme {
			return true
		}
	}

	return false
}

// validationMessages are Laravel's lang/en/validation.php for the implemented rules.
var validationMessages = map[string]string{
	"accepted":             "The :attribute field must be accepted.",
	"alpha":                "The :attribute field must only contain letters.",
	"alpha_dash":           "The :attribute field must only contain letters, numbers, dashes, and underscores.",
	"alpha_num":            "The :attribute field must only contain letters and numbers.",
	"array":                "The :attribute field must be an array.",
	"between.array":        "The :attribute field must have between :min and :max items.",
	"between.numeric":      "The :attribute field must be between :min and :max.",
	"between.string":       "The :attribute field must be between :min and :max characters.",
	"boolean":              "The :attribute field must be true or false.",
	"confirmed":            "The :attribute field confirmation does not match.",
	"after":                "The :attribute field must be a date after :date.",
	"after_or_equal":       "The :attribute field must be a date after or equal to :date.",
	"before":               "The :attribute field must be a date before :date.",
	"before_or_equal":      "The :attribute field must be a date before or equal to :date.",
	"date":                 "The :attribute field must be a valid date.",
	"date_equals":          "The :attribute field must be a date equal to :date.",
	"date_format":          "The :attribute field must match the format :format.",
	"different":            "The :attribute field and :other must be different.",
	"digits":               "The :attribute field must be :digits digits.",
	"digits_between":       "The :attribute field must be between :min and :max digits.",
	"distinct":             "The :attribute field has a duplicate value.",
	"email":                "The :attribute field must be a valid email address.",
	"ends_with":            "The :attribute field must end with one of the following: :values.",
	"filled":               "The :attribute field must have a value.",
	"in":                   "The selected :attribute is invalid.",
	"integer":              "The :attribute field must be an integer.",
	"json":                 "The :attribute field must be a valid JSON string.",
	"lowercase":            "The :attribute field must be lowercase.",
	"max.array":            "The :attribute field must not have more than :max items.",
	"max.numeric":          "The :attribute field must not be greater than :max.",
	"max.string":           "The :attribute field must not be greater than :max characters.",
	"min.array":            "The :attribute field must have at least :min items.",
	"min.numeric":          "The :attribute field must be at least :min.",
	"min.string":           "The :attribute field must be at least :min characters.",
	"multiple_of":          "The :attribute field must be a multiple of :value.",
	"not_in":               "The selected :attribute is invalid.",
	"not_regex":            "The :attribute field format is invalid.",
	"numeric":              "The :attribute field must be a number.",
	"present":              "The :attribute field must be present.",
	"regex":                "The :attribute field format is invalid.",
	"required":             "The :attribute field is required.",
	"required_if":          "The :attribute field is required when :other is :value.",
	"required_if_accepted": "The :attribute field is required when :other is accepted.",
	"required_unless":      "The :attribute field is required unless :other is in :values.",
	"required_with":        "The :attribute field is required when :values is present.",
	"required_without":     "The :attribute field is required when :values is not present.",
	"same":                 "The :attribute field must match :other.",
	"size.array":           "The :attribute field must contain :size items.",
	"size.numeric":         "The :attribute field must be :size.",
	"size.string":          "The :attribute field must be :size characters.",
	"starts_with":          "The :attribute field must start with one of the following: :values.",
	"string":               "The :attribute field must be a string.",
	"uppercase":            "The :attribute field must be uppercase.",
	"url":                  "The :attribute field must be a valid URL.",
	"uuid":                 "The :attribute field must be a valid UUID.",
}
