// Package feluqa provides helpers for applications built with Laravel for Go.
package feluqa

import (
	"log"

	"go.feluqa.numerimondes.com/permissions"
	"go.feluqa.numerimondes.com/ui"
	laravel "go.laravel.com"
)

// Run starts a Laravel for Go application.
func Run(options laravel.Options) {
	values, err := LoadConfig(configDirectory(options))
	if err != nil {
		log.Panicf("feluqa: load application config: %v", err)
	}
	withConfigViewFuncs(&options, values)
	options.Packages = append(options.Packages, ui.New(), permissions.New())
	laravel.Run(options)
}
