package config

import (
	"context"
	"fmt"
	"html/template"
)

// ViewFuncs returns template helpers for reading application configuration.
func ViewFuncs(values Config) func(context.Context) template.FuncMap {
	return func(context.Context) template.FuncMap {
		return template.FuncMap{"config": func(key string) (any, error) {
			value, ok := values.Get(key)
			if !ok {
				return nil, fmt.Errorf("config: key %q is not defined", key)
			}
			return value, nil
		}}
	}
}
