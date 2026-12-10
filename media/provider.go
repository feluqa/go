package media

import laravel "go.laravel.com"

// Provider registers media-owned migrations with the Laravel host.
func Provider() laravel.Package { return provider{} }

type provider struct{}

func (provider) Register(app *laravel.Registrar) error {
	app.Migrations(Migrations()...)
	return nil
}
