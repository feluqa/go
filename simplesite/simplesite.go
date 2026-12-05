package simplesite

import (
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"go.laravel.com/routing"
	"go.laravel.com/web"
)

type Page struct {
	Name string
	URL  string
}

type Renderer func(*web.Request, Page) *web.Response

func Register(route *routing.Router, pages fs.FS, render Renderer) error {
	discovered, err := Discover(pages)
	if err != nil {
		return err
	}
	for _, page := range discovered {
		page := page
		route.Get(page.URL, func(r *web.Request) *web.Response {
			return render(r, page)
		})
	}
	return nil
}

func URLs(pages fs.FS) (map[string]string, error) {
	discovered, err := Discover(pages)
	if err != nil {
		return nil, err
	}
	urls := make(map[string]string, len(discovered))
	for _, page := range discovered {
		urls[page.Name] = page.URL
	}
	return urls, nil
}

func Discover(pages fs.FS) ([]Page, error) {
	var discovered []Page
	err := fs.WalkDir(pages, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(name, ".vue") || name == "Error.vue" {
			return nil
		}

		relative := strings.TrimSuffix(name, ".vue")
		component := path.Clean(relative)
		routeName := relative
		base := path.Base(routeName)
		if strings.HasSuffix(base, ".go") {
			routeName = path.Join(path.Dir(routeName), strings.TrimSuffix(base, ".go"))
		}
		if path.Base(routeName) == "index" {
			routeName = path.Dir(routeName)
		}
		routeName = strings.Trim(path.Clean(routeName), ". /")
		url := "/"
		if routeName != "" {
			url += strings.ToLower(routeName)
		}
		discovered = append(discovered, Page{Name: component, URL: url})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("simplesite: discovering pages: %w", err)
	}

	slices.SortFunc(discovered, func(a, b Page) int { return strings.Compare(a.URL, b.URL) })
	for index := 1; index < len(discovered); index++ {
		if discovered[index-1].URL == discovered[index].URL {
			return nil, fmt.Errorf("simplesite: more than one page maps to %q", discovered[index].URL)
		}
	}
	for _, page := range discovered {
		if page.URL == "/" {
			return discovered, nil
		}
	}
	return nil, fmt.Errorf("simplesite: pages must contain index.vue or index.go.vue")
}
