package feluqa

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"go.feluqa.numerimondes.com/components"
	laravel "go.laravel.com"
	"go.laravel.com/view"
)

// ComponentDirectory maps a template namespace to a directory below the
// application's base path.
type ComponentDirectory struct {
	Namespace string
	Path      string
}

// ComponentSet registers filesystem-backed components with Laravel's view
// system.
type ComponentSet struct {
	directories []ComponentDirectory
	library     *components.Library
}

// NewComponentSet creates a component registry from application directories.
func NewComponentSet(directories ...ComponentDirectory) *ComponentSet {
	return &ComponentSet{directories: append([]ComponentDirectory(nil), directories...)}
}

// Register discovers the component templates below the application's base
// path and registers their namespaces with Laravel.
func (s *ComponentSet) Register(app *laravel.Registrar) error {
	directories := make(map[string]bool, len(s.directories))
	sources := make([]components.Source, 0, len(s.directories))
	for _, directory := range s.directories {
		if directory.Namespace == "" || directory.Path == "" || !fs.ValidPath(directory.Path) {
			return fmt.Errorf("feluqa: component directories need a namespace and a valid base-path-relative path")
		}
		if directories[directory.Namespace] {
			return fmt.Errorf("feluqa: component namespace %q is configured more than once", directory.Namespace)
		}
		directories[directory.Namespace] = true

		root, err := fs.Sub(os.DirFS(app.Config().App.BasePath), filepath.ToSlash(directory.Path))
		if err != nil {
			return fmt.Errorf("feluqa: open component directory %q: %w", directory.Path, err)
		}
		if _, err := fs.ReadDir(root, "."); err != nil {
			return fmt.Errorf("feluqa: read component directory %q: %w", directory.Path, err)
		}
		sources = append(sources, components.Source{Namespace: directory.Namespace, Files: root})
	}

	library, err := components.Discover(sources...)
	if err != nil {
		return err
	}
	s.library = library
	for _, source := range sources {
		app.Views(source.Namespace, library.Files(source.Files))
	}
	return nil
}

// ViewFuncs returns the template functions used by compiled component tags.
func (s *ComponentSet) ViewFuncs(ctx context.Context) template.FuncMap {
	functions := template.FuncMap{}
	functions["componentBag"] = func(values ...any) (components.AttributeBag, error) {
		return components.Bag(values...)
	}
	functions["component"] = func(name string, props, attrs components.AttributeBag, slot string, data any) (template.HTML, error) {
		var renderedSlot bytes.Buffer
		if strings.TrimSpace(slot) != "" {
			slotFuncs := view.Funcs(ctx)
			for name, function := range functions {
				slotFuncs[name] = function
			}
			tmpl, err := template.New("component-slot").Funcs(slotFuncs).Parse(slot)
			if err != nil {
				return "", fmt.Errorf("feluqa: parse slot for %s: %w", name, err)
			}
			if err := tmpl.Execute(&renderedSlot, data); err != nil {
				return "", fmt.Errorf("feluqa: render slot for %s: %w", name, err)
			}
		}

		componentData := components.FromAttributes(props, attrs, components.Slot(renderedSlot.String()))
		output, err := view.Render(ctx, name, componentData)
		return template.HTML(output), err
	}
	return functions
}
