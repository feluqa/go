package i18n

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"strings"
)

type Catalog struct {
	defaultLocale string
	locales       map[string]map[string]string
}

func Load(files fs.FS, defaultLocale string, locales []string) (*Catalog, error) {
	catalog := &Catalog{defaultLocale: defaultLocale, locales: map[string]map[string]string{}}
	for _, locale := range locales {
		data, err := fs.ReadFile(files, path.Join(locale+".json"))
		if err != nil {
			return nil, fmt.Errorf("i18n: read %s catalog: %w", locale, err)
		}
		messages := map[string]string{}
		if err := json.Unmarshal(data, &messages); err != nil {
			return nil, fmt.Errorf("i18n: parse %s catalog: %w", locale, err)
		}
		catalog.locales[locale] = messages
	}
	if catalog.locales[defaultLocale] == nil {
		return nil, fmt.Errorf("i18n: default locale %q has no catalog", defaultLocale)
	}
	return catalog, nil
}

func (c *Catalog) T(locale, key string, values map[string]any) string {
	text := c.locales[locale][key]
	if text == "" && strings.Contains(locale, "-") {
		text = c.locales[strings.SplitN(locale, "-", 2)[0]][key]
	}
	if text == "" {
		text = c.locales[c.defaultLocale][key]
	}
	if text == "" {
		text = key
	}
	return replace(text, values)
}

func (c *Catalog) TN(locale, key string, count int64) string {
	category := PluralCategory(locale, count)
	text := c.T(locale, key+"."+category, map[string]any{"count": count})
	if text == key+"."+category {
		text = c.T(locale, key+".other", map[string]any{"count": count})
	}
	return text
}

func PluralCategory(locale string, count int64) string {
	switch strings.SplitN(locale, "-", 2)[0] {
	case "en":
		if count == 1 {
			return "one"
		}
	case "fr":
		if count == 0 || count == 1 {
			return "one"
		}
		if count >= 1_000_000 && count%1_000_000 == 0 {
			return "many"
		}
	}
	return "other"
}
