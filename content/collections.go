package content

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"path"
	"sort"
	"strings"

	"github.com/yuin/goldmark"
)

// CollectionItem is Markdown content owned by a collection, never a route.
type CollectionItem struct {
	Name        string
	Locale      string
	Title       string
	Description string
	Order       int
	HTML        template.HTML
}

// Collections keeps editorial records separate from physical HTML pages.
type Collections map[string][]CollectionItem

func BuildCollections(files fs.FS, config Config) (Collections, error) {
	if config.DefaultLocale == "" {
		config.DefaultLocale = "en"
	}
	items := Collections{}
	err := fs.WalkDir(files, ".", func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.HasSuffix(name, ".md") {
			return nil
		}
		locale := strings.TrimPrefix(path.Ext(strings.TrimSuffix(name, ".md")), ".")
		if locale == strings.TrimSuffix(name, ".md") {
			locale = config.DefaultLocale
		}
		base := strings.TrimSuffix(name, "."+locale+".md")
		if base == name {
			base = strings.TrimSuffix(name, ".md")
		}
		source, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		meta, body, err := parseFrontMatter(string(source))
		if err != nil {
			return fmt.Errorf("content: collection %s: %w", name, err)
		}
		var rendered bytes.Buffer
		if err := goldmark.Convert([]byte(body), &rendered); err != nil {
			return fmt.Errorf("content: collection %s: render markdown: %w", name, err)
		}
		group := path.Dir(base)
		if group == "." {
			group = path.Base(base)
		}
		item := CollectionItem{Name: path.Base(base), Locale: locale, Title: meta["title"], Description: meta["description"], HTML: template.HTML(rendered.String())}
		items[group] = append(items[group], item)
		return nil
	})
	if err != nil {
		return nil, err
	}
	for group := range items {
		sort.Slice(items[group], func(i, j int) bool { return items[group][i].Name < items[group][j].Name })
	}
	return items, nil
}

func (c Collections) For(name, locale, fallback string) []CollectionItem {
	var result []CollectionItem
	for _, item := range c[name] {
		if item.Locale == locale {
			result = append(result, item)
		}
	}
	if len(result) != 0 {
		return result
	}
	for _, item := range c[name] {
		if item.Locale == fallback {
			result = append(result, item)
		}
	}
	return result
}
