// Package feluqa provides helpers for applications built with Laravel for Go.
package feluqa

import (
	"log"

	laravel "go.laravel.com"
)

// Run starts a Laravel for Go application.
func Run(options laravel.Options) {
	values, err := LoadConfig(configDirectory(options))
	if err != nil {
		log.Panicf("feluqa: load application config: %v", err)
	}
	withConfigViewFuncs(&options, values)
	laravel.Run(options)
}
