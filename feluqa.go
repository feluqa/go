// Package feluqa provides the application entry point.
package feluqa

import (
	"context"
	"html/template"
	"log"
	"maps"
	"path/filepath"

	authpkg "go.feluqa.numerimondes.com/auth"
	"go.feluqa.numerimondes.com/config"
	mediapkg "go.feluqa.numerimondes.com/media"
	"go.feluqa.numerimondes.com/permissions"
	"go.feluqa.numerimondes.com/sdk"
	testkitcommands "go.feluqa.numerimondes.com/testkit/commands"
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
	earlier := options.ViewFuncs
	configFuncs := config.ViewFuncs(values)
	options.ViewFuncs = func(ctx context.Context) template.FuncMap {
		functions := template.FuncMap{}
		if earlier != nil {
			maps.Copy(functions, earlier(ctx))
		}
		maps.Copy(functions, configFuncs(ctx))
		return functions
	}
	// First-party packages register their Laravel lifecycle through the same
	// package contract as application packages. Their migrations, commands,
	// routes, services, and other registrations are collected by the host.
	options.Packages = append(options.Packages, authpkg.Provider(), mediapkg.Provider(), permissions.New(), testkitcommands.Provider())
	for _, extension := range sdk.Extensions() {
		options.Packages = append(options.Packages, extension)
	}
	laravel.Run(options)
}
