package i18n

import (
	"context"
	"fmt"
	"html/template"
	"slices"
	"strings"
	"unicode"

	"go.laravel.com/web"
)

type localeKey struct{}

func Middleware() web.MiddlewareFunc {
	return func(r *web.Request, next web.Next) *web.Response {
		return next(r.WithContext(context.WithValue(r.Context(), localeKey{}, LocaleFromPath(r.URL.Path))))
	}
}

func Locale(ctx context.Context) string {
	if locale, ok := ctx.Value(localeKey{}).(string); ok && locale != "" {
		return locale
	}
	return "en"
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
	}
	return text
}
