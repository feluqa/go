// Package feluqa provides helpers for applications built with Laravel for Go.
package feluqa

import laravel "go.laravel.com"
import "go.feluqa.numerimondes.com/views"

// Run starts Laravel with .go.html files exposed as ordinary .html views.
func Run(options laravel.Options) {
	laravel.Run(WithViews(options))
}

// WithViews exposes .go.html application views through Laravel's normal view
// names, so site/index.go.html is rendered as site.index.
func WithViews(options laravel.Options) laravel.Options {
	if options.Views != nil {
		options.Views = views.Files(options.Views)
	}
	return options
}
