// Package config holds immutable, typed application configuration.
package config

import (
	"fmt"
	"strings"
)

// Config is a dotted-key tree built during startup and then read by the app.
type Config map[string]any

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
