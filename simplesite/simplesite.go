// Package simplesite maps files in a views/pages directory to HTTP routes.
package simplesite

import (
	"io/fs"
	"mime"
	"path"
	"slices"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Site discovers pages from the application's view filesystem and serves
// them through routes named after this package's Serve handler.
type Site struct {
	pages   fs.FS
	routes  map[string]page
	initErr error
}

type page struct {
	file string
	view string
}

// New creates a site using the application's Laravel view filesystem.
// Files belong in its pages directory, for example pages/about.html or
// pages/llm.txt.
func New(views fs.FS) *Site {
	pages, err := fs.Sub(views, "pages")
	return &Site{pages: pages, initErr: err}
}

// Register discovers files in pages and registers one GET route for each.
func (s *Site) Register(app *laravel.Registrar) error {
	if s.initErr != nil {
		return s.initErr
	}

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
			routes[uri] = page{file: name, view: "pages." + strings.ReplaceAll(view, "/", ".")}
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
		return web.View(entry.view, nil)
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
