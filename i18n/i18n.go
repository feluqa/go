package i18n

import (
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"slices"
	"strings"
	"unicode"
)

type localeKey struct{}

func Locale(ctx context.Context) string {
	if locale, ok := ctx.Value(localeKey{}).(string); ok && locale != "" {
		return locale
	}
	return "en"
}

func TranslateJSON(source, locale string, replacements map[string]any) string {
	var messages map[string]string
	if err := json.Unmarshal([]byte(source), &messages); err != nil || len(messages) == 0 {
		return replace(source, replacements)
	}
	return Translate(messages, locale, replacements)
}

func TranslatePluralJSON(source, locale string, count int64) string {
	var messages map[string]string
	if err := json.Unmarshal([]byte(source), &messages); err != nil || len(messages) == 0 {
		return replace(source, map[string]any{"count": count})
	}
	return TranslatePlural(messages, locale, count)
}

func WithLocale(ctx context.Context, locale string) context.Context {
	return context.WithValue(ctx, localeKey{}, locale)
}

func LocaleFromPath(path string) string {
	path = strings.Trim(path, "/")
	if path == "" {
		return "en"
	}
	first := strings.ToLower(strings.SplitN(path, "/", 2)[0])
	if len(first) < 2 || len(first) > 5 {
		return "en"
	}
	for _, char := range first {
		if !unicode.IsLetter(char) && char != '-' {
			return "en"
		}
	}
	return first
}

func Translate(value any, locale string, replacements map[string]any) string {
	var messages map[string]string
	switch translations := value.(type) {
	case string:
		return replace(translations, replacements)
	case map[string]string:
		messages = translations
	case map[string]any:
		messages = make(map[string]string, len(translations))
		for language, translation := range translations {
			if text, ok := translation.(string); ok {
				messages[language] = text
			}
		}
	default:
		return ""
	}

	text := messages[locale]
	if text == "" && strings.Contains(locale, "-") {
		text = messages[strings.SplitN(locale, "-", 2)[0]]
	}
	if text == "" {
		text = messages["en"]
	}
	if text == "" {
		languages := make([]string, 0, len(messages))
		for language := range messages {
			languages = append(languages, language)
		}
		slices.Sort(languages)
		if len(languages) > 0 {
			text = messages[languages[0]]
		}
	}

	return replace(text, replacements)
}

func TranslatePlural(messages map[string]string, locale string, count int64) string {
	category := PluralCategory(locale, count)
	text := messages[locale+"."+category]
	if text == "" && strings.Contains(locale, "-") {
		text = messages[strings.SplitN(locale, "-", 2)[0]+"."+category]
	}
	if text == "" {
		text = messages["en."+category]
	}
	if text == "" {
		text = messages[locale+".other"]
	}
	if text == "" {
		text = messages["en.other"]
	}
	return replace(text, map[string]any{"count": count})
}

func ViewFuncs(ctx context.Context) template.FuncMap {
	return template.FuncMap{
		"locale": func() string { return Locale(ctx) },
		"__t": func(value any, replacements ...map[string]any) string {
			var values map[string]any
			if len(replacements) > 0 {
				values = replacements[0]
			}
			return Translate(value, Locale(ctx), values)
		},
	}
}

func replace(text string, replacements map[string]any) string {
	for key, value := range replacements {
		text = strings.ReplaceAll(text, ":"+key, fmt.Sprint(value))
		text = strings.ReplaceAll(text, "{"+key+"}", fmt.Sprint(value))
	}
	return text
}
