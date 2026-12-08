// Package feluqa provides helpers for applications built with Laravel for Go.
package feluqa

import laravel "go.laravel.com"

// Run starts a Laravel for Go application and registers its configured views.
func Run(options laravel.Options) {
	laravel.Run(WithViews(options))
}

// WithViews registers configured .go.html application views. It is useful when
// building an application through laraveltest instead of starting it with Run.
func WithViews(options laravel.Options) laravel.Options {
	for _, registered := range options.Packages {
		if _, ok := registered.(*ViewSet); ok {
			return options
		}
	}
	options.Packages = append(options.Packages, NewViewSet())
	return options
}
