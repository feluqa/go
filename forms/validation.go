package forms

import (
	"encoding/json"
	querydata "feluqa.com/data"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"feluqa.com/schemas"
	"github.com/dlclark/regexp2"
)

// HostRule is a rule the host implements, e.g. unique/exists against its own database.
// Check returns ok, or a failure message of its own ("" uses Message).
type HostRule struct {
	Check   func(ctx Context, value any, params []string, key string) (ok bool, message string, err error)
	Message string
	// CheckData is Check with the data under validation, for package rules.
	CheckData func(ctx Context, data any, value any, params []string, key string) (bool, string, error)
}

// ValidateOptions tunes one Validate run.
type ValidateOptions struct {
	// Conditions apply Go and browser condition semantics to the declared keys.
	Conditions map[string]InputConditions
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
func Validate(ctx Context, data map[string]any, rules map[string][]string, opts ValidateOptions) (map[string]any, ValidationErrors, error) {
	patterns := make([]string, 0, len(rules))
	for pattern := range rules {
		patterns = append(patterns, pattern)
	}
	sort.Strings(patterns)
	errs := ValidationErrors{}
	validated := map[string]any{}
	omitted := omittedInputs(opts.Conditions, data)
	for _, pattern := range patterns {
		list := rules[pattern]
		for _, key := range ExpandKey(data, pattern) {
			if len(omitted) > 0 && inputOmitted(omitted, key) {
				continue
			}
			present := DataHas(data, key)
			condition := opts.Conditions[pattern]
			if condition.Required.Operator() != "" && condition.Required.Match(conditionInput(data, pattern, key)) {
				value := querydata.Get(data, key)
				in := ruleInput{key: key, name: "required", value: value, data: data, sizeKind: sizeKind(list, value)}
				if !checks["required"](in) {
					errs[key] = []string{ruleMessage(ctx, in, target{key: key, pattern: pattern, list: list}, opts)}
					continue
				}
			}
			if !present && Contains(list, "sometimes") {
				continue
			}
			messages, err := checkKey(ctx, data, target{key: key, pattern: pattern, list: list}, opts)
			if err != nil {
				return nil, nil, err
			}
			if len(messages) > 0 {
				errs[key] = messages
			} else if present {
				var locales []string
				if ctx != nil {
					locales = ctx.FormContentLocales()
				}
				querydata.Set(validated, key, validatedValue(querydata.Get(data, key), pattern, list, patterns, locales))
			}
		}
	}
	if len(errs) > 0 {
		return nil, errs, nil
	}
	out, _ := FinishLists(validated, any(data)).(map[string]any)

	return out, nil, nil
}

// validatedValue is Laravel's excludeUnvalidatedArrayKeys: an array whose
// members have rules of their own is only a container, rebuilt from those
// members, so an undeclared key is not handed on. A translatable field's
// container keeps the keys of locales the site does not edit, so turning a
// language off and on again keeps its translations.
func validatedValue(value any, pattern string, list, patterns, locales []string) any {
	if !Contains(list, "array") {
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
			if !Contains(locales, key) && localeKeyRe.MatchString(key) && sameShape(v, m, locales) {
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
		if !Contains(locales, locale) {
			return false
		}
	}
	for _, locale := range locales {
		if !Contains(patterns, pattern+"."+locale) {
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

func checkKey(ctx Context, data any, t target, opts ValidateOptions) ([]string, error) {
	value := querydata.Get(data, t.key)
	present := DataHas(data, t.key)
	skipOptional := !present || (Contains(t.list, "nullable") && value == nil)
	kind := sizeKind(t.list, value)
	bail := Contains(t.list, "bail")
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

func passes(ctx Context, in ruleInput, t target, opts ValidateOptions) (bool, string, error) {
	switch in.name {
	case "confirmed":
		other := in.key + "_confirmation"

		return DataHas(in.data, other) && looseEqual(querydata.Get(in.data, other), in.value), "", nil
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

	if host.CheckData != nil {
		return host.CheckData(ctx, in.data, in.value, in.params, t.key)
	}

	return host.Check(ctx, in.value, in.params, t.key)
}

func distinctAmongSiblings(in ruleInput, t target) bool {
	norm := func(v any) string {
		if Contains(in.params, "strict") {
			raw, _ := json.Marshal(v)

			return string(raw)
		}
		s := text(v)
		if s == "" && v != nil {
			raw, _ := json.Marshal(v)
			s = string(raw)
		}
		if Contains(in.params, "ignore_case") {
			s = strings.ToLower(s)
		}

		return s
	}
	own := norm(in.value)
	for _, key := range ExpandKey(in.data, t.pattern) {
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
	if _, ok := value.([]any); ok || Contains(list, "array") {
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
