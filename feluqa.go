// Package feluqa provides helpers for applications built with Laravel for Go.
package feluqa

import laravel "go.laravel.com"

// Run starts a Laravel for Go application.
func Run(options laravel.Options) {
	laravel.Run(options)
}
