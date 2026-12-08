// Package config holds immutable, typed application configuration.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Config is a dotted-key tree built during startup and then read by the app.
type Config map[string]any

// Source is one configuration fragment. Name is the dot-separated prefix
// contributed by its filename, such as "site.site" for config/site.site.go.
type Source struct {
	Name   string
	Values Config
}

// LoadDir reads JSON configuration files beneath dir once and builds the
// application's dotted-key configuration tree. A file's relative path is its
// prefix: config/mail/smtp.json contributes keys under mail.smtp.
func LoadDir(dir string) (Config, error) {
	var sources []Source
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			if errors.Is(walkErr, os.ErrNotExist) && path == dir {
				return fs.SkipAll
			}
			return walkErr
		}
		if entry.IsDir() || filepath.Ext(path) != ".json" {
			return nil
		}

		relative, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		name := strings.TrimSuffix(filepath.ToSlash(relative), ".json")
		contents, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		var values Config
		decoder := json.NewDecoder(bytes.NewReader(contents))
		decoder.UseNumber()
		if err := decoder.Decode(&values); err != nil {
			return fmt.Errorf("config: decode %s: %w", path, err)
		}
		if values == nil {
			return fmt.Errorf("config: %s must contain a JSON object", path)
		}
		sources = append(sources, Source{Name: strings.ReplaceAll(name, "/", "."), Values: values})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return Build(sources...)
}

// Build combines named source fragments into one dotted-key tree. Nested maps
// merge recursively, so a source can extend a value declared in another file.
func Build(sources ...Source) (Config, error) {
	result := Config{}
	for _, source := range sources {
		if strings.TrimSpace(source.Name) == "" {
			return nil, fmt.Errorf("config: source name is empty")
		}
		parts := strings.Split(source.Name, ".")
		for _, part := range parts {
			if part == "" || strings.ContainsAny(part, `/\\`) {
				return nil, fmt.Errorf("config: invalid source name %q", source.Name)
			}
		}
		branch := map[string]any(cloneMap(map[string]any(source.Values)))
		for index := len(parts) - 1; index >= 0; index-- {
			branch = map[string]any{parts[index]: branch}
		}
		if err := mergeMaps(map[string]any(result), branch); err != nil {
			return nil, fmt.Errorf("config: source %q: %w", source.Name, err)
		}
	}
	return result, nil
}

func mergeMaps(destination, source map[string]any) error {
	for key, value := range source {
		if prior, exists := destination[key]; exists {
			priorMap, priorIsMap := prior.(map[string]any)
			valueMap, valueIsMap := value.(map[string]any)
			if priorIsMap && valueIsMap {
				if err := mergeMaps(priorMap, valueMap); err != nil {
					return err
				}
				continue
			}
			return fmt.Errorf("key %q is defined with incompatible or duplicate values", key)
		}
		destination[key] = value
	}
	return nil
}

func (c Config) Get(key string) (any, bool) {
	var current any = map[string]any(c)
	for _, part := range strings.Split(key, ".") {
		values, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		current, ok = values[part]
		if !ok {
			return nil, false
		}
	}
	return current, true
}

func (c Config) String(key string) string {
	if value, ok := c.Get(key); ok {
		if text, ok := value.(string); ok {
			return text
		}
	}
	return ""
}
func (c Config) Strings(key string) []string {
	if value, ok := c.Get(key); ok {
		if items, ok := value.([]string); ok {
			return append([]string(nil), items...)
		}
	}
	return nil
}
func (c Config) MustGet(key string) any {
	value, ok := c.Get(key)
	if !ok {
		panic(fmt.Sprintf("config: missing key %q", key))
	}
	return value
}

// Clone returns a detached config tree for passing across package boundaries.
func (c Config) Clone() Config {
	return Config(cloneMap(map[string]any(c)))
}

func cloneMap(values map[string]any) map[string]any {
	clone := make(map[string]any, len(values))
	for key, value := range values {
		clone[key] = cloneValue(value)
	}
	return clone
}

func cloneValue(value any) any {
	switch value := value.(type) {
	case map[string]any:
		return cloneMap(value)
	case []string:
		return append([]string(nil), value...)
	case []any:
		clone := make([]any, len(value))
		for index, item := range value {
			clone[index] = cloneValue(item)
		}
		return clone
	default:
		return value
	}
}
