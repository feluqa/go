// Package ui provides Feluqa's reusable website layout and server-rendered UI views.
package ui

import (
	"embed"
	"io/fs"

	laravel "go.laravel.com"
)

//go:embed templates
var templates embed.FS

// Website registers Feluqa's shared website views and HTML components.
type Website struct{}

// New returns the package that registers Feluqa's UI views.
func New() *Website { return &Website{} }

// Register makes the layout and components available in the feluqa namespace.
func (*Website) Register(app *laravel.Registrar) error {
	views, err := fs.Sub(templates, "templates")
	if err != nil {
		return err
	}
	app.Views("feluqa", views)
	return nil
}
