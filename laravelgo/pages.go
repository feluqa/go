package laravelgo

import (
	"context"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"

	"feluqa/content"
	"feluqa/i18n"
	"feluqa/simplesite"
	"feluqa/site"
	"go.laravel.com/head"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

type PageData struct {
	Page         content.Page
	Content      template.HTML
	Settings     site.Settings
	Locale       string
	Nav          []content.Page
	Translations []content.Page
	Items        []content.Page
	Collection   []content.CollectionItem
	Locales      []string
	DocumentMS   float64
	BuildMS      float64
}

type settingsKey struct{}

func RegisterPages(route *routing.Router, index *content.Index, settings site.Settings, collections content.Collections) {
	route.Post(simplesite.LocaleRoute, func(r *web.Request) *web.Response {
		form, err := r.Bind[simplesite.LocaleChange]()
		if err != nil {
			return web.Fail(err)
		}
		if !supported(settings.Locales, form.Locale) {
			return web.Abort(http.StatusUnprocessableEntity)
		}
		location, err := simplesite.LocaleDestination(index, form)
		if err != nil {
			return web.Abort(http.StatusNotFound)
		}
		return web.Redirect(location)
	})

	for _, page := range index.Pages() {
		page := page
		route.Get(page.Route, func(r *web.Request) *web.Response {
			viewPage := localizePage(page, page.RequestedLocale)
			headLinks := make([]head.Link, 0)
			for _, alternate := range index.Translations(page) {
				headLinks = append(headLinks, head.Link{Rel: "alternate", Href: alternate.Route, Hreflang: alternate.Locale})
			}
			if settings.CanonicalURL != "" {
				head.Merge(r, head.Head{Title: viewPage.Title, Description: viewPage.Description, Canonical: head.CanonicalURL(settings.CanonicalURL + page.Route), Links: headLinks})
			} else {
				head.Merge(r, head.Head{Title: viewPage.Title, Description: viewPage.Description, Canonical: head.CanonicalURL(page.Route), Links: headLinks})
			}
			data := PageData{
				Page:         viewPage,
				Settings:     settings,
				Locale:       page.RequestedLocale,
				Nav:          index.GroupFor(page.RequestedLocale, "navigation"),
				Translations: index.Translations(page),
				Locales:      settings.Locales,
				BuildMS:      float64(index.BuildDuration.Microseconds()) / 1000,
				Collection:   collections.For(collectionName(page.Path), page.RequestedLocale, index.DefaultLocale()),
			}
			if page.Path == "projects" {
				data.Items = index.GroupFor(page.RequestedLocale, "projects")
			}
			if page.Path == "services" {
				data.Items = index.GroupFor(page.RequestedLocale, "services")
			}
			if page.Template {
				started := time.Now()
				body, err := index.RenderTemplate(page, TemplateFuncs(page.RequestedLocale, nil, settings), data)
				if err != nil {
					return web.Fail(err)
				}
				data.Content = body
				data.DocumentMS = float64(time.Since(started).Microseconds()) / 1000
			} else {
				data.Content = page.HTML
			}
			return web.View("site.page", data)
		})
		if page.Route != "/" {
			trimmed := strings.TrimSuffix(page.Route, "/")
			route.PermanentRedirect(trimmed, page.Route)
		}
	}
	route.Get("/sitemap.xml", func(r *web.Request) *web.Response {
		base := strings.TrimSuffix(settings.CanonicalURL, "/")
		if base == "" {
			base = "https://example.invalid"
		}
		var out strings.Builder
		if err := index.WriteSitemap(&out, base); err != nil {
			return web.Fail(err)
		}
		return web.HTML(out.String()).WithHeader("Content-Type", "application/xml; charset=utf-8")
	})
	route.Get("/robots.txt", func(*web.Request) *web.Response {
		base := strings.TrimSuffix(settings.CanonicalURL, "/")
		if base == "" {
			base = "https://example.invalid"
		}
		return web.Text("User-agent: *\nAllow: /\nSitemap: " + base + "/sitemap.xml\n")
	})
	route.Fallback(func(*web.Request) *web.Response { return web.Abort(http.StatusNotFound) })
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

func localizePage(page content.Page, locale string) content.Page {
	if value := page.TitleTranslations[locale]; value != "" {
		page.Title = value
	}
	if value := page.DescriptionTranslations[locale]; value != "" {
		page.Description = value
	}
	return page
}

func TemplateFuncs(locale string, catalog *i18n.Catalog, settings site.Settings) template.FuncMap {
	functions := template.FuncMap{
		"__t": func(value any, replacements ...map[string]any) string {
			var values map[string]any
			if len(replacements) > 0 {
				values = replacements[0]
			}
			if source, ok := value.(string); ok {
				return i18n.TranslateJSON(source, locale, values)
			}
			return i18n.Translate(value, locale, values)
		},
		"site": func() site.Settings { return settings },
		"__tn": func(count any, source string) string {
			amount, _ := strconv.ParseInt(fmt.Sprint(count), 10, 64)
			return i18n.TranslatePluralJSON(source, locale, amount)
		},
	}
	functions["t"] = func(key string, pairs ...any) string {
		if catalog == nil {
			return i18n.Translate(key, locale, arguments(pairs...))
		}
		return catalog.T(locale, key, arguments(pairs...))
	}
	functions["tn"] = func(key string, count any) string {
		amount, _ := strconv.ParseInt(fmt.Sprint(count), 10, 64)
		if catalog == nil {
			return fmt.Sprint(amount)
		}
		return catalog.TN(locale, key, amount)
	}
	return functions
}

func LocaleMiddleware(locales []string, defaultLocale string) web.MiddlewareFunc {
	return func(r *web.Request, next web.Next) *web.Response {
		locale := i18n.LocaleFromPath(r.URL.Path)
		if !supported(locales, locale) {
			if cookie, err := r.Cookie("locale"); err == nil && supported(locales, cookie.Value) {
				locale = cookie.Value
			} else if accepted := language(r.Header.Get("Accept-Language"), locales); accepted != "" {
				locale = accepted
			} else {
				locale = defaultLocale
			}
		}
		return next(r.WithContext(i18n.WithLocale(r.Context(), locale)))
	}
}

func SettingsMiddleware(settings site.Settings) web.MiddlewareFunc {
	return func(r *web.Request, next web.Next) *web.Response {
		return next(r.WithContext(context.WithValue(r.Context(), settingsKey{}, settings)))
	}
}

func ViewFuncs(catalog *i18n.Catalog) func(context.Context) template.FuncMap {
	return func(ctx context.Context) template.FuncMap {
		functions := i18n.ViewFuncs(ctx)
		settings, _ := ctx.Value(settingsKey{}).(site.Settings)
		for name, function := range TemplateFuncs(i18n.Locale(ctx), catalog, settings) {
			functions[name] = function
		}
		return functions
	}
}

func arguments(values ...any) map[string]any {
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
