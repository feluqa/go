package feluqa

import (
	"context"
	"fmt"
	"html/template"
	"maps"
	"path/filepath"

	"go.feluqa.numerimondes.com/config"
	laravel "go.laravel.com"
)

type Config = config.Config
type Source = config.Source

func Build(sources ...Source) (Config, error) { return config.Build(sources...) }

// LoadConfig reads the application's config directory at startup.
func LoadConfig(dir string) (Config, error) { return config.LoadDir(dir) }

// ConfigViewFuncs exposes app configuration as {{config "dotted.key"}}.
func ConfigViewFuncs(values Config) func(context.Context) template.FuncMap {
	return func(context.Context) template.FuncMap {
		return template.FuncMap{
			"config": func(key string) (any, error) {
				value, ok := values.Get(key)
				if !ok {
					return nil, fmt.Errorf("feluqa: configuration key %q is not defined", key)
				}
				return value, nil
			},
		}
	}
}

func configDirectory(options laravel.Options) string {
	if options.Config != nil && options.Config.App.BasePath != "" {
		return filepath.Join(options.Config.App.BasePath, "config")
	}
	if options.Env != nil {
		if basePath := options.Env.String("APP_BASE_PATH", ""); basePath != "" {
			return filepath.Join(basePath, "config")
		}
	}
	return "config"
}

func withConfigViewFuncs(options *laravel.Options, values Config) {
	previous := options.ViewFuncs
	configFuncs := ConfigViewFuncs(values)
	options.ViewFuncs = func(ctx context.Context) template.FuncMap {
		functions := template.FuncMap{}
		if previous != nil {
			maps.Copy(functions, previous(ctx))
		}
		maps.Copy(functions, configFuncs(ctx))
		return functions
	}
}
