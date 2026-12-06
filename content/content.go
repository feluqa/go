package content

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

	"feluqa/components"
)

type Page struct {
	Path                    string
	Route                   string
	Locale                  string
	RequestedLocale         string
	Source                  string
	Template                bool
	TemplateSource          string
	Locales                 []string
	Title                   string
	TitleTranslations       map[string]string
	Description             string
	DescriptionTranslations map[string]string
	Layout                  string
	Group                   string
	Order                   int
	Draft                   bool
	Fallback                bool
	Meta                    map[string]string
	HTML                    template.HTML
}

type Index struct {
	defaultLocale string
	locales       []string
	byRoute       map[string]Page
	byLocalePath  map[string]Page
	translations  map[string]map[string]Page
	pages         []Page
	BuildDuration time.Duration
}

type Config struct {
	DefaultLocale string
	Locales       []string
	Components    *components.Library
}

func Build(files fs.FS, config Config) (*Index, error) {
	started := time.Now()
	if config.DefaultLocale == "" {
		config.DefaultLocale = "en"
	}
	if len(config.Locales) == 0 {
		config.Locales = []string{config.DefaultLocale}
	}
	locales := unique(config.Locales)
	if !contains(locales, config.DefaultLocale) {
		return nil, fmt.Errorf("content: default locale %q is not supported", config.DefaultLocale)
	}
	index := &Index{defaultLocale: config.DefaultLocale, locales: locales, byRoute: map[string]Page{}, byLocalePath: map[string]Page{}, translations: map[string]map[string]Page{}}
	err := fs.WalkDir(files, ".", func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.HasSuffix(name, ".html") || strings.Contains(path.Base(name), ".disabled.") {
			return nil
		}
		pagePath, locale, ok := pageName(name, locales, config.DefaultLocale)
		if !ok {
			return fmt.Errorf("content: %q must be a physical <path>.html page; put language variants in <x-page> JSON props", name)
		}
		data, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		page := Page{Path: pagePath, Locale: locale, Source: name}
		page.Template = strings.HasSuffix(name, ".html")
		var front map[string]string
		var body string
		if page.Template {
			var translated map[string]map[string]string
			front, translated, body, err = parsePageComponent(string(data), config.DefaultLocale)
			if err != nil {
				return fmt.Errorf("content: %s: %w", name, err)
			}
			page.TitleTranslations = translated["title"]
			page.DescriptionTranslations = translated["description"]
			page.Title = page.TitleTranslations[config.DefaultLocale]
			page.Description = page.DescriptionTranslations[config.DefaultLocale]
			for key := range page.TitleTranslations {
				page.Locales = append(page.Locales, key)
			}
			for key := range page.DescriptionTranslations {
				page.Locales = append(page.Locales, key)
			}
		}
		page.Layout = value(front, "layout", "page")
		page.Group = front["group"]
		page.Meta = front
		page.Draft, _ = strconv.ParseBool(front["draft"])
		if order := front["order"]; order != "" {
			page.Order, err = strconv.Atoi(order)
			if err != nil {
				return fmt.Errorf("content: %s: order must be an integer", name)
			}
		}
		if page.Title == "" {
			return fmt.Errorf("content: %s: title is required", name)
		}
		if page.Template {
			body, err = config.Components.Compile(body)
			if err != nil {
				return fmt.Errorf("content: %s: compile components: %w", name, err)
			}
			page.TemplateSource = body
			if front["locales"] != "" {
				page.Locales = append(page.Locales, strings.Split(front["locales"], ",")...)
			}
			page.Locales = unique(page.Locales)
			if _, err := template.New(name).Funcs(templateFuncs()).Parse(page.TemplateSource); err != nil {
				return fmt.Errorf("content: %s: parse Go template inside <x-page>: %w", name, err)
			}
		}
		if index.translations[pagePath] == nil {
			index.translations[pagePath] = map[string]Page{}
		}
		if _, exists := index.translations[pagePath][locale]; exists {
			return fmt.Errorf("content: duplicate page %q for locale %q", pagePath, locale)
		}
		index.translations[pagePath][locale] = page
		for _, translatedLocale := range page.Locales {
			translatedLocale = strings.TrimSpace(translatedLocale)
			if !contains(locales, translatedLocale) {
				return fmt.Errorf("content: %s: template translation uses unsupported locale %q", name, translatedLocale)
			}
			if translatedLocale == locale {
				continue
			}
			if _, exists := index.translations[pagePath][translatedLocale]; exists {
				continue
			}
			translated := page
			translated.Locale = translatedLocale
			translated.RequestedLocale = translatedLocale
			index.translations[pagePath][translatedLocale] = translated
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for pagePath, translations := range index.translations {
		defaultPage, ok := translations[config.DefaultLocale]
		if !ok {
			continue
		}
		for _, locale := range locales {
			page, exists := translations[locale]
			if !exists {
				page = defaultPage
				page.Fallback = true
			} else {
				page.Route = routeFor(pagePath)
				page.RequestedLocale = locale
				index.translations[pagePath][locale] = page
			}
			if page.Draft {
				continue
			}
			page.Route = routeFor(pagePath)
			page.RequestedLocale = locale
			index.byLocalePath[locale+"\x00"+pagePath] = page
			if locale == config.DefaultLocale {
				if prior, exists := index.byRoute[page.Route]; exists {
					return nil, fmt.Errorf("content: duplicate route %q from %s and %s", page.Route, prior.Source, page.Source)
				}
				index.byRoute[page.Route] = page
				index.pages = append(index.pages, page)
			}
		}
	}
	sort.Slice(index.pages, func(i, j int) bool { return index.pages[i].Route < index.pages[j].Route })
	index.BuildDuration = time.Since(started)
	return index, nil
}

func (i *Index) Page(route string) (Page, bool) { p, ok := i.byRoute[route]; return p, ok }
func (i *Index) Pages() []Page                  { return append([]Page(nil), i.pages...) }
func (i *Index) Locales() []string              { return append([]string(nil), i.locales...) }
func (i *Index) DefaultLocale() string          { return i.defaultLocale }
func (i *Index) LocalizedRoute(pagePath, locale string) (string, bool) {
	page, ok := i.byLocalePath[locale+"\x00"+pagePath]
	return page.Route, ok
}
func (i *Index) CanonicalRoute(pagePath string) (string, bool) {
	return i.LocalizedRoute(pagePath, i.defaultLocale)
}
func (i *Index) Group(group string) []Page {
	return i.GroupFor(i.defaultLocale, group)
}
func (i *Index) GroupFor(locale, group string) []Page {
	var pages []Page
	for pagePath, translations := range i.translations {
		page, ok := translations[locale]
		if !ok {
			page, ok = translations[i.defaultLocale]
		}
		if ok && !page.Draft && page.Group == group {
			page.Route = routeFor(pagePath)
			page.RequestedLocale = locale
			pages = append(pages, page)
		}
	}
	sort.Slice(pages, func(a, b int) bool {
		if pages[a].Order == pages[b].Order {
			return pages[a].Route < pages[b].Route
		}
		return pages[a].Order < pages[b].Order
	})
	return pages
}
func (i *Index) Translations(page Page) []Page {
	var pages []Page
	for _, locale := range i.locales {
		if p, ok := i.translations[page.Path][locale]; ok && !p.Draft {
			pages = append(pages, p)
		}
	}
	return pages
}

func TemplateName(page Page) string {
	pagePath := strings.ReplaceAll(page.Path, "/", "_")
	if pagePath == "" {
		pagePath = "home"
	}
	return "page." + pagePath + "." + page.Locale
}

func (i *Index) RenderTemplate(page Page, functions template.FuncMap, data any) (template.HTML, error) {
	parsed := template.New("page-set").Funcs(templateFuncs()).Funcs(functions)
	seen := map[string]bool{}
	for _, translations := range i.translations {
		for _, source := range translations {
			key := source.Source + "\x00" + source.Locale
			if !source.Template || seen[key] {
				continue
			}
			seen[key] = true
			if _, err := parsed.New(TemplateName(source)).Parse(source.TemplateSource); err != nil {
				return "", fmt.Errorf("content: parse %s: %w", source.Source, err)
			}
		}
	}
	var output bytes.Buffer
	if err := parsed.ExecuteTemplate(&output, TemplateName(page), data); err != nil {
		return "", fmt.Errorf("content: render %s: %w", page.Source, err)
	}
	return template.HTML(output.String()), nil
}

func pageName(name string, locales []string, defaultLocale string) (string, string, bool) {
	extension := path.Ext(name)
	base := strings.TrimSuffix(name, extension)
	fileLocale := strings.TrimPrefix(path.Ext(base), ".")
	if contains(locales, fileLocale) {
		return "", "", false
	}
	pagePath := base
	if pagePath == "index" {
		pagePath = ""
	} else if strings.HasSuffix(pagePath, "/index") {
		pagePath = strings.TrimSuffix(pagePath, "/index")
	}
	pagePath = strings.Trim(path.Clean(pagePath), "/.")
	if pagePath == "." {
		pagePath = ""
	}
	return pagePath, defaultLocale, true
}

func RenderTemplate(page Page, functions template.FuncMap, data any) (template.HTML, error) {
	parsed, err := template.New(page.Source).Funcs(templateFuncs()).Funcs(functions).Parse(page.TemplateSource)
	if err != nil {
		return "", fmt.Errorf("content: parse %s: %w", page.Source, err)
	}
	var output bytes.Buffer
	if err := parsed.Execute(&output, data); err != nil {
		return "", fmt.Errorf("content: render %s: %w", page.Source, err)
	}
	return template.HTML(output.String()), nil
}

func templateFuncs() template.FuncMap {
	return template.FuncMap{
		"t":            func(string, ...any) string { return "" },
		"tn":           func(string, any) string { return "" },
		"config":       func(string) any { return nil },
		"component":    func(string, map[string]any, map[string]any, string, any) (template.HTML, error) { return "", nil },
		"componentBag": func(...any) (map[string]any, error) { return map[string]any{}, nil },
		"cmpID":        func(any) string { return "" },
		"trim":         func(any) string { return "" },
		"default":      func(fallback, value any) any { return value },
		"dict":         func(...any) (map[string]any, error) { return map[string]any{}, nil },
		"merge":        func(map[string]any, map[string]any) (template.HTMLAttr, error) { return "", nil },
		"csrfField":    func() template.HTML { return "" },
		"old":          func(string, ...any) string { return "" },
		"error":        func(string, ...string) string { return "" },
		"session":      func(string) any { return nil },
	}
}
func routeFor(pagePath string) string {
	if pagePath == "" {
		return "/"
	}
	return "/" + pagePath + "/"
}
func parseFrontMatter(source string) (map[string]string, string, error) {
	lines := strings.Split(strings.ReplaceAll(source, "\r\n", "\n"), "\n")
	if len(lines) == 0 || lines[0] != "---" {
		return nil, "", fmt.Errorf("front matter must start with ---")
	}
	meta := map[string]string{}
	end := -1
	for n := 1; n < len(lines); n++ {
		if lines[n] == "---" {
			end = n
			break
		}
		key, value, ok := strings.Cut(lines[n], ":")
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		if !ok || key == "" || value == "" {
			return nil, "", fmt.Errorf("invalid front matter line %d", n+1)
		}
		if _, duplicate := meta[key]; duplicate {
			return nil, "", fmt.Errorf("duplicate front matter key %q", key)
		}
		meta[key] = strings.Trim(value, "\"'")
	}
	if end < 0 {
		return nil, "", fmt.Errorf("front matter is missing closing ---")
	}
	return meta, strings.Join(lines[end+1:], "\n"), nil
}
func value(values map[string]string, key, fallback string) string {
	if values[key] != "" {
		return values[key]
	}
	return fallback
}
func unique(values []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, v := range values {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}
func contains(values []string, target string) bool {
	for _, v := range values {
		if v == target {
			return true
		}
	}
	return false
}
