package laravelgo

import (
	"context"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"

	"feluqa/components"
	feluqaConfig "feluqa/config"
	"feluqa/content"
	"feluqa/i18n"
	"feluqa/simplesite"
	"go.laravel.com/cookie"
	"go.laravel.com/head"
	"go.laravel.com/routing"
	"go.laravel.com/session"
	"go.laravel.com/view"
	"go.laravel.com/web"
)

type PageData struct {
	Page         content.Page
	Content      template.HTML
	Locale       string
	Nav          []content.Page
	Translations []content.Page
	Items        []content.Page
	Collection   []content.CollectionItem
	Locales      []string
	Currency     string
	DocumentMS   float64
	BuildMS      float64
}

func RegisterPages(route *routing.Router, index *content.Index, values feluqaConfig.Config, collections content.Collections) {
	locales := values.Strings("site.site.locales")
	canonicalURL := strings.TrimSuffix(values.String("site.site.canonical_url"), "/")
	route.Post(simplesite.LocaleRoute, func(r *web.Request) *web.Response {
		form, err := r.Bind[simplesite.LocaleChange]()
		if err != nil {
			return web.Fail(err)
		}
		if !supported(locales, form.Locale) {
			return web.Abort(http.StatusUnprocessableEntity)
		}
		location, err := simplesite.LocaleDestination(index, form)
		if err != nil {
			return web.Abort(http.StatusNotFound)
		}
		return web.Redirect(location).WithCookie(cookie.New("locale", form.Locale, 365*24*time.Hour))
	})

	for _, page := range index.Pages() {
		if page.RequestedLocale != index.DefaultLocale() {
			continue
		}
		page := page
		route.Get(page.Route, func(r *web.Request) *web.Response {
			locale := i18n.Locale(r.Context())
			viewPage := localizePage(page, locale)
			viewPage.RequestedLocale = locale
			if len(viewPage.Locales) > 0 && !supported(viewPage.Locales, locale) {
				viewPage.Locale = page.Locale
			} else {
				viewPage.Locale = locale
			}
			headLinks := []head.Link{}
			if canonicalURL != "" {
				head.Merge(r, head.Head{Title: viewPage.Title, Description: viewPage.Description, Canonical: head.CanonicalURL(canonicalURL + page.Route), Links: headLinks})
			} else {
				head.Merge(r, head.Head{Title: viewPage.Title, Description: viewPage.Description, Canonical: head.CanonicalURL(page.Route), Links: headLinks})
			}
			data := PageData{
				Page:         viewPage,
				Locale:       locale,
				Nav:          navigation(index, locale),
				Translations: index.Translations(page),
				Locales:      locales,
				Currency:     selectedCurrency(r, values),
				BuildMS:      float64(index.BuildDuration.Microseconds()) / 1000,
				Collection:   collections.For(collectionName(page.Path), locale, index.DefaultLocale()),
			}
			if page.Path == "projects" {
				data.Items = group(index, locale, "projects")
			}
			if page.Path == "services" {
				data.Items = group(index, locale, "services")
			}
			if page.Template {
				started := time.Now()
				functions := view.Funcs(r)
				for name, function := range requestTemplateFuncs(r) {
					functions[name] = function
				}
				for name, function := range TemplateFuncs(locale, nil, values) {
					functions[name] = function
				}
				for name, function := range ComponentFuncs(r, functions) {
					functions[name] = function
				}
				body, err := index.RenderTemplate(page, functions, data)
				if err != nil {
					return web.Fail(err)
				}
				data.Content = body
				data.DocumentMS = float64(time.Since(started).Microseconds()) / 1000
			} else {
				data.Content = page.HTML
			}
			return web.View("templates.site-layout", data)
		})
		if page.Route != "/" {
			trimmed := strings.TrimSuffix(page.Route, "/")
			route.PermanentRedirect(trimmed, page.Route)
		}
	}
	route.Get("/sitemap.xml", func(r *web.Request) *web.Response {
		base := canonicalURL
		if base == "" {
			base = "https://example.invalid"
		}
		var out strings.Builder
		if err := index.WriteCanonicalSitemap(&out, base); err != nil {
			return web.Fail(err)
		}
		return web.HTML(out.String()).WithHeader("Content-Type", "application/xml; charset=utf-8")
	})
	route.Get("/robots.txt", func(*web.Request) *web.Response {
		base := canonicalURL
		if base == "" {
			base = "https://example.invalid"
		}
		return web.Text("User-agent: *\nAllow: /\nSitemap: " + base + "/sitemap.xml\n")
	})
	route.Fallback(func(*web.Request) *web.Response { return web.Abort(http.StatusNotFound) })
}

// requestTemplateFuncs adapts Laravel's request-bound view helpers for page
// templates rendered before the outer site layout. The layout itself still
// uses Laravel's normal request-aware rendering context.
func requestTemplateFuncs(r *web.Request) template.FuncMap {
	return template.FuncMap{
		"csrfField": func() template.HTML {
			if !r.HasSession() {
				return ""
			}
			return template.HTML(`<input type="hidden" name="_token" value="` + template.HTMLEscapeString(r.Session().Token()) + `" autocomplete="off">`)
		},
		"old": func(field string, fallback ...any) string {
			if r.HasSession() {
				if value, ok := r.Session().OldInput(field); ok {
					return fmt.Sprint(value)
				}
			}
			if len(fallback) > 0 {
				return fmt.Sprint(fallback[0])
			}
			return ""
		},
		"error": func(field string, bags ...string) string {
			if !r.HasSession() {
				return ""
			}
			bag := session.DefaultBag
			if len(bags) > 0 && bags[0] != "" {
				bag = bags[0]
			}
			messages := r.Session().Errors(bag).Messages(field)
			if len(messages) > 0 {
				return messages[0]
			}
			return ""
		},
		"session": func(key string) any {
			if !r.HasSession() {
				return nil
			}
			return r.Session().Get(key)
		},
	}
}

func navigation(index *content.Index, locale string) []content.Page {
	return group(index, locale, "navigation")
}

func group(index *content.Index, locale, name string) []content.Page {
	pages := index.GroupFor(locale, name)
	for i := range pages {
		pages[i] = localizePage(pages[i], locale)
		pages[i].Route, _ = index.CanonicalRoute(pages[i].Path)
	}
	return pages
}

func collectionName(pagePath string) string {
	if strings.HasPrefix(pagePath, "policies/") {
		return "policies"
	}
	if strings.HasPrefix(pagePath, "legal/") {
		return "legal"
	}
	return pagePath
}

func selectedCurrency(r *web.Request, values feluqaConfig.Config) string {
	selected := values.String("site.site.currency.default")
	if saved, err := r.Cookie("numerimondes_currency"); err == nil && supported(values.Strings("site.site.currency.options"), saved.Value) {
		return saved.Value
	}
	return selected
}

func localizePage(page content.Page, locale string) content.Page {
	if value := page.TitleTranslations[locale]; value != "" {
		page.Title = value
	}
	if value := page.DescriptionTranslations[locale]; value != "" {
		page.Description = value
	}
	return page
}

func TemplateFuncs(locale string, catalog *i18n.Catalog, values feluqaConfig.Config) template.FuncMap {
	functions := template.FuncMap{
		"config": func(key string) any { return values.MustGet(key) },
		"cmpID":  components.ID,
		"trim":   components.Trim,
	}
	functions["t"] = func(key string, pairs ...any) string {
		arguments := arguments(pairs...)
		if strings.HasPrefix(strings.TrimSpace(key), "{") {
			return i18n.TranslateJSON(key, locale, arguments)
		}
		if catalog == nil {
			return i18n.Translate(key, locale, arguments)
		}
		return catalog.T(locale, key, arguments)
	}
	functions["tn"] = func(key string, count any) string {
		amount, _ := strconv.ParseInt(fmt.Sprint(count), 10, 64)
		if strings.HasPrefix(strings.TrimSpace(key), "{") {
			return i18n.TranslatePluralJSON(key, locale, amount)
		}
		if catalog == nil {
			return i18n.TranslatePlural(map[string]string{"en.other": key}, locale, amount)
		}
		return catalog.TN(locale, key, amount)
	}
	return functions
}

// ComponentFuncs renders a discovered .go.html component with its props,
// passthrough attributes, caller slot and caller data.
func ComponentFuncs(ctx context.Context, renderFuncs template.FuncMap) template.FuncMap {
	functions := template.FuncMap{}
	for name, function := range renderFuncs {
		functions[name] = function
	}
	functions["componentBag"] = components.Bag
	functions["component"] = func(name string, props, attrs map[string]any, slot string, caller any) (template.HTML, error) {
		slotTemplate, err := template.New("component-slot").Funcs(functions).Parse(slot)
		if err != nil {
			return "", fmt.Errorf("component %s: parse slot: %w", name, err)
		}
		var renderedSlot strings.Builder
		if err := slotTemplate.Execute(&renderedSlot, caller); err != nil {
			return "", fmt.Errorf("component %s: render slot: %w", name, err)
		}
		data := components.FromAttributes(props, attrs, template.HTML(renderedSlot.String()))
		rendered, err := view.Render(ctx, name, data)
		if err != nil {
			return "", err
		}
		return template.HTML(rendered), nil
	}
	return template.FuncMap{
		"componentBag": functions["componentBag"],
		"component":    functions["component"],
	}
}

func LocaleMiddleware(locales []string, defaultLocale string) web.MiddlewareFunc {
	return func(r *web.Request, next web.Next) *web.Response {
		locale := defaultLocale
		if preferred, err := r.Cookie("locale"); err == nil && supported(locales, preferred.Value) {
			locale = preferred.Value
		} else if accepted := language(r.Header.Get("Accept-Language"), locales); accepted != "" {
			locale = accepted
		}
		return next(r.WithContext(i18n.WithLocale(r.Context(), locale)))
	}
}

func ViewFuncs(values feluqaConfig.Config, catalog *i18n.Catalog) func(context.Context) template.FuncMap {
	return func(ctx context.Context) template.FuncMap {
		functions := i18n.ViewFuncs(ctx)
		for name, function := range TemplateFuncs(i18n.Locale(ctx), catalog, values) {
			functions[name] = function
		}
		for name, function := range ComponentFuncs(ctx, functions) {
			functions[name] = function
		}
		return functions
	}
}

func arguments(values ...any) map[string]any {
	if len(values) == 1 {
		if named, ok := values[0].(map[string]any); ok {
			return named
		}
	}
	result := map[string]any{}
	for n := 0; n+1 < len(values); n += 2 {
		if key, ok := values[n].(string); ok {
			result[key] = values[n+1]
		}
	}
	return result
}

func supported(locales []string, locale string) bool {
	for _, value := range locales {
		if value == locale {
			return true
		}
	}
	return false
}
func language(header string, locales []string) string {
	for _, choice := range strings.Split(header, ",") {
		tag := strings.TrimSpace(strings.SplitN(choice, ";", 2)[0])
		for _, locale := range locales {
			if tag == locale || strings.HasPrefix(tag, locale+"-") {
				return locale
			}
		}
	}
	return ""
}
