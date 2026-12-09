package forms

import (
	querydata "go.feluqa.numerimondes.com/data"
	supportformat "go.feluqa.numerimondes.com/support/format"
	"regexp"
	"strconv"
	"strings"
)

func ruleMessage(ctx Context, in ruleInput, t target, opts ValidateOptions) string {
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

func messageTemplate(ctx Context, in ruleInput, opts ValidateOptions) string {
	custom := opts.Messages
	if custom == nil && ctx != nil {
		custom = ctx.FormValidationMessages()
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

	return supportformat.ToString(value)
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
