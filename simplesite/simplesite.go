// Package simplesite maps HTML files in a views/pages directory to URLs.
package simplesite

import (
	"io/fs"
	"net/http"
	"path"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Site discovers static pages from files under pages in the application's
// view filesystem and serves them through one fallback route.
type Site struct {
	views fs.FS
}

// New creates a site using the application's Laravel view filesystem.
// Pages belong in its pages directory, for example pages/about.html.
func New(views fs.FS) *Site {
	return &Site{views: views}
}

// Register discovers pages and registers the site's single route.
func (s *Site) Register(app *laravel.Registrar) error {
	pages, err := fs.Sub(s.views, "pages")
	if err != nil {
		return err
	}

	routes := make(map[string]string)
	err = fs.WalkDir(pages, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(name, ".html") {
			return err
		}

		view := strings.TrimSuffix(name, ".html")
		uri := "/" + view
		if view == "index" {
			uri = "/"
		} else if strings.HasSuffix(view, "/index") {
			uri = "/" + strings.TrimSuffix(view, "/index")
		}
		if _, exists := routes[uri]; exists {
			return fs.ErrExist
		}
		routes[uri] = "pages." + strings.ReplaceAll(view, "/", ".")
		return nil
	})
	if err != nil {
		return err
	}
	if len(routes) == 0 {
		return fs.ErrNotExist
	}

	app.Web(func(route *routing.Router, _ *config.Config) {
		route.Fallback(func(r *web.Request) *web.Response {
			uri := "/" + strings.Trim(r.PathValue("fallback"), "/")
			if uri == "/" {
				if view, exists := routes[uri]; exists {
					return web.View(view, nil)
				}
				return web.Abort(http.StatusNotFound)
			}

			view, exists := routes[path.Clean(uri)]
			if !exists {
				return web.Abort(http.StatusNotFound)
			}
			return web.View(view, nil)
		})
	})

	return nil
}
