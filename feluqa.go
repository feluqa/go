// Package feluqa provides the application entry point.
package feluqa

import (
	"context"
	"html/template"
	"log"
	"maps"
	"path/filepath"

	authpkg "feluqa.com/auth"
	"feluqa.com/config"
	mediapkg "feluqa.com/media"
	"feluqa.com/permissions"
	"feluqa.com/sdk"
	laravel "go.laravel.com"
)

// Command is a Laravel Go console command accepted by Feluqa applications.
type Command = laravel.Command

// Argument describes a positional Feluqa console command argument.
type Argument = laravel.Argument

// Package contributes resources to a Feluqa application lifecycle.
type Package = laravel.Package

// Registrar registers application resources owned by a package.
type Registrar = laravel.Registrar

// Routes configures the application's route groups.
type Routes = laravel.Routes

// Options configures a Feluqa application using Laravel Go's application options.
type Options = laravel.Options

// Run starts a Feluqa application.
func Run(options Options) {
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
	options.Packages = append(options.Packages, authpkg.Provider(), mediapkg.Provider(), permissions.New())
	for _, extension := range sdk.Extensions() {
		options.Packages = append(options.Packages, extension)
	}
	laravel.Run(options)
}
