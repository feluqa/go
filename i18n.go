package feluqa

import (
	"context"
	"html/template"
	"io/fs"

	"go.feluqa.numerimondes.com/i18n"
)

type Catalog = i18n.Catalog

func Load(files fs.FS, defaultLocale string, locales []string) (*Catalog, error) {
	return i18n.Load(files, defaultLocale, locales)
}

func Locale(ctx context.Context) string { return i18n.Locale(ctx) }
func WithLocale(ctx context.Context, locale string) context.Context {
	return i18n.WithLocale(ctx, locale)
}
func LocaleFromPath(path string) string { return i18n.LocaleFromPath(path) }
func Translate(value any, locale string, replacements map[string]any) string {
	return i18n.Translate(value, locale, replacements)
}
func TranslateJSON(source, locale string, replacements map[string]any) string {
	return i18n.TranslateJSON(source, locale, replacements)
}
func TranslatePlural(messages map[string]string, locale string, count int64) string {
	return i18n.TranslatePlural(messages, locale, count)
}
func TranslatePluralJSON(source, locale string, count int64) string {
	return i18n.TranslatePluralJSON(source, locale, count)
}
func PluralCategory(locale string, count int64) string { return i18n.PluralCategory(locale, count) }
func ViewFuncs(ctx context.Context) template.FuncMap   { return i18n.ViewFuncs(ctx) }
