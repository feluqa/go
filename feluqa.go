// Package feluqa provides the application entry point.
package feluqa

import (
	"context"
	"html/template"
	"log"
	"maps"
	"path/filepath"

	"go.feluqa.numerimondes.com/config"
	"go.feluqa.numerimondes.com/permissions"
	laravel "go.laravel.com"
)

// Run starts a Laravel for Go application.
func Run(options laravel.Options) {
	dir := "config"
	if options.Config != nil && options.Config.App.BasePath != "" {
		dir = filepath.Join(options.Config.App.BasePath, dir)
	} else if options.Env != nil {
		if base := options.Env.String("APP_BASE_PATH", ""); base != "" {
			dir = filepath.Join(base, dir)
		}
	}
	values, err := config.LoadDir(dir)
	if err != nil {
		log.Panicf("feluqa: load application config: %v", err)
	}
	previous := options.ViewFuncs
	configFuncs := config.ViewFuncs(values)
	options.ViewFuncs = func(ctx context.Context) template.FuncMap {
		functions := template.FuncMap{}
		if previous != nil {
			maps.Copy(functions, previous(ctx))
		}
		maps.Copy(functions, configFuncs(ctx))
		return functions
	}
	options.Packages = append(options.Packages, permissions.New())
	laravel.Run(options)
}
