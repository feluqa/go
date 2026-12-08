// Package feluqa provides helpers for applications built with Laravel for Go.
package feluqa

import laravel "go.laravel.com"

// Run starts a Laravel for Go application configured by the caller.
func Run(options laravel.Options) {
	laravel.Run(WithComponents(options))
}

// WithComponents adds Feluqa's automatically discovered component sources to
// Laravel options. It's useful when building an application through
// laraveltest instead of starting it with [Run].
func WithComponents(options laravel.Options) laravel.Options {
	for _, registered := range options.Packages {
		if _, ok := registered.(*ComponentSet); ok {
			return options
		}
	}
	options.Packages = append(options.Packages, NewComponentSet())
	return options
}
