package request

import (
	"context"
	"embed"
	"encoding/json"
	formspkg "go.feluqa.numerimondes.com/forms"
	supportformat "go.feluqa.numerimondes.com/support/format"
	"strings"
	"sync"
	"time"
)

// Ctx is what one page render reads: the request's context, the panel's
// locales and timezone, the gate and the signed-in user. Outside a request
// (tests, scripts) NewCtx(nil) gives the defaults.
type Ctx struct {
	context.Context
	ContentLocales       []string
	DefaultContentLocale string
	// UnsavedGuard is the panel-wide default of a form's unsaved-changes guard.
	UnsavedGuard bool
	// Timezone is the zone the server formats dates in.
	Timezone *time.Location
	// Can answers an authorize() check; nil denies every ability.
	Can  func(ability string, args ...any) bool
	User any
	// Locale is the UI locale of this request.
	Locale string
	// Messages override translated server strings by key ("action.save").
	Messages map[string]string
	// Strings is the host dictionary of this request's locale (Panel.Strings):
	// Text translates a string equal to one of its keys.
	Strings map[string]string
	// ValidationMessages override validation messages by rule ("required", "max.string").
	ValidationMessages map[string]string
	// Services are bound by the host when it prepares a panel request.
	LookupField func(kind, name string) any
	ResolveURL  func(page string, params ...any) (string, error)
	HostRules   func() map[string]formspkg.HostRule
}

// NewCtx returns the default context around parent.
func NewCtx(parent context.Context) *Ctx {
	if parent == nil {
		parent = context.Background()
	}

	return &Ctx{
		Context:              parent,
		ContentLocales:       []string{"en"},
		DefaultContentLocale: "en",
		UnsavedGuard:         true,
		Timezone:             time.UTC,
		Locale:               "en",
	}
}

// DefaultLocale is the default content locale, or the first configured one.
func (c *Ctx) DefaultLocale() string {
	for _, locale := range c.ContentLocales {
		if locale == c.DefaultContentLocale {
			return locale
		}
	}
	if len(c.ContentLocales) > 0 {
		return c.ContentLocales[0]
	}

	return "en"
}

// FormContentLocales adapts the request's content locales for forms validation.
func (c *Ctx) FormContentLocales() []string { return c.ContentLocales }

// FormValidationMessages adapts request-specific rule messages for forms.
func (c *Ctx) FormValidationMessages() map[string]string { return c.ValidationMessages }

// FormLocation adapts the request timezone for forms parsing.
func (c *Ctx) FormLocation() *time.Location { return c.Location() }

// Allows checks the configured authorization function, denying when none is bound.
func (c *Ctx) Allows(ability string, args []any) bool {
	return c.Can != nil && c.Can(ability, args...)
}

// Location returns the configured timezone, using UTC when it is unset.
func (c *Ctx) Location() *time.Location {
	if c == nil || c.Timezone == nil {
		return time.UTC
	}

	return c.Timezone
}

// ApplyKindFormat formats a field or column value in the request timezone.
func (c *Ctx) ApplyKindFormat(kind string, meta map[string]any, value any) any {
	var location *time.Location
	if c != nil {
		location = c.Location()
	}
	return supportformat.ApplyKindFormat(kind, meta, value, location)
}

//go:embed resources/lang/*.json
var langFiles embed.FS

var (
	catalogsOnce sync.Once
	catalogs     map[string]map[string]string
)

func loadCatalogs() {
	catalogs = map[string]map[string]string{}
	for _, locale := range []string{"en", "uk"} {
		raw, err := langFiles.ReadFile("resources/lang/" + locale + ".json")
		if err != nil {
			continue
		}
		strings := map[string]string{}
		if json.Unmarshal(raw, &strings) == nil {
			catalogs[locale] = strings
		}
	}
}

// Text is text translated when it equals a key of the host dictionary
// (Strings), else text as written.
func (c *Ctx) Text(text string) string {
	if c == nil {
		return text
	}
	if translated, ok := c.Strings[text]; ok {
		return translated
	}

	return text
}

// Trans translates a server string by key in the request's locale, with
// :placeholder replacements; English is the fallback, then the key itself.
func (c *Ctx) Trans(key string, replace ...string) string {
	catalogsOnce.Do(loadCatalogs)
	if c == nil {
		c = &Ctx{Locale: "en"}
	}
	text, ok := c.Messages[key]
	if !ok {
		text, ok = catalogs[c.Locale][key]
	}
	if !ok {
		text, ok = catalogs["en"][key]
	}
	if !ok {
		text = key
	}
	for i := 0; i+1 < len(replace); i += 2 {
		text = strings.ReplaceAll(text, ":"+replace[i], replace[i+1])
	}

	return text
}

// URL is the path of a page of the panel serving this request, by its route
// name: ctx.URL("posts.edit", post.ID). An unknown name or a missing param
// panics, as any other mistake in a page does.
func (c *Ctx) URL(page string, params ...any) string {
	if c.ResolveURL == nil {
		panic("panel: Ctx.URL needs a request served by a panel")
	}
	path, err := c.ResolveURL(page, params...)
	if err != nil {
		panic(err)
	}

	return path
}

// BundledMessages returns a fresh copy of the built-in UI messages for locale.
func BundledMessages(locale string) map[string]string {
	catalogsOnce.Do(loadCatalogs)
	out := map[string]string{}
	for key, value := range catalogs[locale] {
		out[key] = value
	}
	return out
}
