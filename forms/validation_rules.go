package forms

import (
	"encoding/json"
	querydata "go.feluqa.numerimondes.com/data"
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"go.feluqa.numerimondes.com/schemas"
	supportformat "go.feluqa.numerimondes.com/support/format"
)

func Contains(list []string, item string) bool {
	for _, x := range list {
		if x == item {
			return true
		}
	}

	return false
}

// filled is Laravel's validateRequired: nil, a blank string and an empty list are missing.
func filled(value any) bool { return !IsBlank(value) }

func text(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case float64, int, int64, json.Number:
		return supportformat.ToString(x)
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
			return Contains(params, "true") || Contains(params, "1")
		}

		return Contains(params, "false") || Contains(params, "0")
	}
	if value == nil {
		return Contains(params, "null")
	}

	return Contains(params, supportformat.ToString(value))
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

	return float64(utf8.RuneCountInString(supportformat.ToString(in.value)))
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

	return Contains(accepted, text(v))
}

var checks map[string]func(ruleInput) bool

// allowedKeys is Laravel's array:a,b: with params, every key must be one of them.
func allowedKeys(value map[string]any, keys []string) bool {
	if len(keys) == 0 {
		return true
	}
	for key := range value {
		if !Contains(keys, key) {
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
				key := supportformat.ToString(item)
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
		"present":  func(in ruleInput) bool { return DataHas(in.data, in.key) },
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
	if _, err := url.Parse(value); err != nil || Contains(scriptSchemes, scheme) {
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
