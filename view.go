package feluqa

import (
	"embed"
	"errors"
	"io/fs"
	"slices"
	"sync"

	laravel "go.laravel.com"
)

//go:embed view/templates
var templates embed.FS

// ViewConfig declares the views and frontend sources contributed by a package.
// Templates are registered with Laravel under Namespace. Frontend sources
// are build inputs for Feluqa's frontend pipeline, not Go templates.
type ViewConfig struct {
	Namespace string
	Templates fs.FS
	Frontend  []FrontendSource
}

// FrontendSource identifies a Go package's frontend entry. Entry is relative
// to the package directory; Framework selects the matching compiler.
type FrontendSource struct {
	Framework string
	Package   string
	Entry     string
}

var registry = struct {
	sync.RWMutex
	configs []ViewConfig
}{}

// Expose declares views or frontend sources from an imported Feluqa package.
// Call it from that package's config file. Go includes only packages linked
// into the application binary, so extension packages still need to be imported.
func ExposeViews(config ViewConfig) error {
	if config.Templates != nil && config.Namespace == "" {
		return errors.New("feluqa: package view config needs a namespace")
	}
	if config.Templates == nil && len(config.Frontend) == 0 {
		return errors.New("feluqa: package view config needs templates or frontend sources")
	}
	for _, source := range config.Frontend {
		if source.Framework == "" || source.Package == "" || source.Entry == "" {
			return errors.New("feluqa: frontend source needs a framework, Go package and entry")
		}
	}
	config.Frontend = slices.Clone(config.Frontend)

	registry.Lock()
	defer registry.Unlock()
	registry.configs = append(registry.configs, config)
	return nil
}

// ViewConfigs returns the built-in view config and registered package
// contributions. Build tools can use Frontend sources without parsing Go
// template views themselves.
func ViewConfigs() []ViewConfig {
	base, err := fs.Sub(templates, "view/templates")
	if err != nil {
		panic(err) // embedded path is fixed at compile time
	}

	registry.RLock()
	defer registry.RUnlock()

	configs := make([]ViewConfig, 0, len(registry.configs)+1)
	configs = append(configs, ViewConfig{Namespace: "feluqa", Templates: base})
	for _, config := range registry.configs {
		config.Frontend = slices.Clone(config.Frontend)
		configs = append(configs, config)
	}
	return configs
}

func newViewsPackage() *viewsPackage { return &viewsPackage{configs: ViewConfigs()} }

// viewsPackage registers the collected view namespaces with Laravel.
type viewsPackage struct{ configs []ViewConfig }

// Register adds the package's templates to the application's view set.
func (p *viewsPackage) Register(app *laravel.Registrar) error {
	seen := make(map[string]struct{}, len(p.configs))
	var frontend []FrontendSource
	for _, config := range p.configs {
		frontend = append(frontend, config.Frontend...)
		if config.Templates == nil {
			continue
		}
		if _, duplicate := seen[config.Namespace]; duplicate {
			return errors.New("feluqa: duplicate view namespace " + config.Namespace)
		}
		seen[config.Namespace] = struct{}{}
		app.Views(config.Namespace, config.Templates)
	}
	if len(frontend) > 0 {
		app.Commands(&frontendBuildCommand{sources: frontend})
	}
	return nil
}

// RegisterViews adds one package's templates to Laravel. Use this when the view
// filesystem is created at runtime rather than contributed during init.
func RegisterViews(app *laravel.Registrar, config ViewConfig) error {
	if config.Namespace == "" || config.Templates == nil {
		return errors.New("feluqa: runtime view config needs a namespace and filesystem")
	}
	app.Views(config.Namespace, config.Templates)
	return nil
}
