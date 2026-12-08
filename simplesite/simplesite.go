// Package simplesite maps files in a pages directory to HTTP routes.
package simplesite

import (
	"io/fs"
	"mime"
	"path"
	"slices"
	"strings"

	"go.feluqa.numerimondes.com"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Site discovers pages from the application's view filesystem and serves
// them through routes named after this package's Serve handler.
type Site struct {
	pages  fs.FS
	routes map[string]page
}

type page struct {
	file string
	view string
}

// New creates a site using a filesystem rooted at the site's pages directory.
// Files such as index.html and llm.txt are discovered automatically.
func New(pages fs.FS) *Site {
	return &Site{pages: pages}
}

// Register discovers files in pages and registers one GET route for each.
func (s *Site) Register(app *laravel.Registrar) error {
	routes := make(map[string]page)
	err := fs.WalkDir(s.pages, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}

		uri := "/" + name
		if strings.HasSuffix(name, ".html") {
			view := strings.TrimSuffix(name, ".html")
			if view == "index" {
				uri = "/"
			} else if strings.HasSuffix(view, "/index") {
				uri = "/" + strings.TrimSuffix(view, "/index")
			} else {
				uri = "/" + view
			}
			if _, exists := routes[uri]; exists {
				return fs.ErrExist
			}
			routes[uri] = page{file: name, view: "simplesite::" + strings.ReplaceAll(view, "/", ".")}
			return nil
		}

		if _, exists := routes[uri]; exists {
			return fs.ErrExist
		}
		routes[uri] = page{file: name}
		return nil
	})
	if err != nil {
		return err
	}
	if len(routes) == 0 {
		return fs.ErrNotExist
	}

	s.routes = routes
	if err := feluqa.RegisterViews(app, viewsConfig(s.pages)); err != nil {
		return err
	}
	app.Web(func(route *routing.Router, _ *config.Config) {
		uris := make([]string, 0, len(routes))
		for uri := range routes {
			uris = append(uris, uri)
		}
		slices.Sort(uris)
		for _, uri := range uris {
			route.Get(uri, s.Serve)
		}
	})

	return nil
}

// Serve renders HTML pages as Laravel views and serves other page files as
// static responses with a content type inferred from their extension.
func (s *Site) Serve(r *web.Request) *web.Response {
	uri := r.URL.Path
	if uri != "/" {
		uri = strings.TrimSuffix(uri, "/")
	}
	entry, ok := s.routes[uri]
	if !ok {
		return web.Abort(404)
	}
	if entry.view != "" {
		return web.View(entry.view, map[string]any{"CurrentPath": uri})
	}

	content, err := fs.ReadFile(s.pages, entry.file)
	if err != nil {
		return web.Fail(err)
	}
	contentType := mime.TypeByExtension(path.Ext(entry.file))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return web.Text(string(content)).
		WithHeader("Content-Type", contentType).
		WithHeader("X-Content-Type-Options", "nosniff").
		WithHeader("Content-Security-Policy", "default-src 'none'; sandbox")
}
