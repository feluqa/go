package feluqa

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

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

// ViewDirectory maps an application view namespace to a directory below the
// application's base path. It remains separate from component namespaces.
type ViewDirectory struct {
	Namespace string `json:"namespace"`
	Path      string `json:"path"`
}

// ComponentSet registers filesystem-backed components with Laravel's view
// system.
type ComponentSet struct {
	directories   []ComponentDirectory
	views         []ViewDirectory
	slotTemplates sync.Map
}

const prefixlessComponentNamespace = "feluqa-components"

// NewComponentSet creates a component registry from application directories.
func NewComponentSet(directories ...ComponentDirectory) *ComponentSet {
	return &ComponentSet{directories: append([]ComponentDirectory(nil), directories...)}
}

// Register discovers the component templates below the application's base
// path and registers their namespaces with Laravel.
func (s *ComponentSet) Register(app *laravel.Registrar) error {
	directories := s.directories
	views := s.views
	if len(directories) == 0 {
		var err error
		directories, views, err = discoverComponentConfiguration(app.Config().App.BasePath)
		if err != nil {
			return err
		}
	}
	if len(directories) == 0 && len(views) == 0 {
		return nil
	}

	pathsByNamespace := make(map[string]map[string]bool, len(directories))
	filesByNamespace := make(map[string][]fs.FS, len(directories))
	var namespaces []string
	sources := make([]components.Source, 0, len(directories))
	for _, directory := range directories {
		if directory.Path == "" || !fs.ValidPath(directory.Path) {
			return fmt.Errorf("feluqa: component directories need a valid base-path-relative path")
		}
		prefixless := directory.Namespace == ""
		namespace := directory.Namespace
		if prefixless {
			namespace = prefixlessComponentNamespace
		}
		if pathsByNamespace[namespace] == nil {
			pathsByNamespace[namespace] = map[string]bool{}
			namespaces = append(namespaces, namespace)
		}
		if pathsByNamespace[namespace][directory.Path] {
			return fmt.Errorf("feluqa: path %q is configured more than once for component namespace %q", directory.Path, namespace)
		}
		pathsByNamespace[namespace][directory.Path] = true

		root, err := fs.Sub(os.DirFS(app.Config().App.BasePath), filepath.ToSlash(directory.Path))
		if err != nil {
			return fmt.Errorf("feluqa: open component directory %q: %w", directory.Path, err)
		}
		if _, err := fs.ReadDir(root, "."); err != nil {
			return fmt.Errorf("feluqa: read component directory %q: %w", directory.Path, err)
		}
		filesByNamespace[namespace] = append(filesByNamespace[namespace], root)
		sources = append(sources, components.Source{Namespace: namespace, Prefixless: prefixless, Files: root})
	}

	library, err := components.Discover(sources...)
	if err != nil {
		return err
	}
	for _, namespace := range namespaces {
		app.Views(namespace, library.Files(mergedFS(filesByNamespace[namespace])))
	}

	viewFiles := make(map[string][]fs.FS, len(views))
	viewNamespaces := make([]string, 0, len(views))
	viewPaths := make(map[string]map[string]bool, len(views))
	for _, directory := range views {
		if directory.Namespace == "" || directory.Path == "" || !fs.ValidPath(directory.Path) {
			return fmt.Errorf("feluqa: view directories need a namespace and a valid base-path-relative path")
		}
		if pathsByNamespace[directory.Namespace] != nil {
			return fmt.Errorf("feluqa: view namespace %q conflicts with a component namespace; keep view and component namespaces separate", directory.Namespace)
		}
		if viewPaths[directory.Namespace] == nil {
			viewPaths[directory.Namespace] = map[string]bool{}
			viewNamespaces = append(viewNamespaces, directory.Namespace)
		}
		if viewPaths[directory.Namespace][directory.Path] {
			return fmt.Errorf("feluqa: path %q is configured more than once for view namespace %q", directory.Path, directory.Namespace)
		}
		viewPaths[directory.Namespace][directory.Path] = true
		root, err := fs.Sub(os.DirFS(app.Config().App.BasePath), filepath.ToSlash(directory.Path))
		if err != nil {
			return fmt.Errorf("feluqa: open view directory %q: %w", directory.Path, err)
		}
		if _, err := fs.ReadDir(root, "."); err != nil {
			return fmt.Errorf("feluqa: read view directory %q: %w", directory.Path, err)
		}
		viewFiles[directory.Namespace] = append(viewFiles[directory.Namespace], root)
	}
	for _, namespace := range viewNamespaces {
		app.Views(namespace, library.Files(mergedFS(viewFiles[namespace])))
	}
	app.ViewFuncs(s.ViewFuncs)
	return nil
}

func discoverComponentConfiguration(basePath string) ([]ComponentDirectory, []ViewDirectory, error) {
	configPath := filepath.Join(basePath, "config", "components.json")
	contents, err := os.ReadFile(configPath)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("feluqa: read %s: %w", configPath, err)
	}
	var config struct {
		Components []struct {
			Namespace *string  `json:"namespace"`
			Paths     []string `json:"paths"`
		} `json:"components"`
		Views []ViewDirectory `json:"views"`
	}
	decoder := json.NewDecoder(bytes.NewReader(contents))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&config); err != nil {
		return nil, nil, fmt.Errorf("feluqa: decode %s: %w", configPath, err)
	}
	var components []ComponentDirectory
	for _, component := range config.Components {
		if component.Namespace == nil || len(component.Paths) == 0 {
			return nil, nil, fmt.Errorf("feluqa: each component declaration in %s needs a namespace key and at least one path; use an empty namespace for prefixless tags", configPath)
		}
		if *component.Namespace == prefixlessComponentNamespace {
			return nil, nil, fmt.Errorf("feluqa: component namespace %q is reserved for declarations with an empty namespace", prefixlessComponentNamespace)
		}
		for _, path := range component.Paths {
			path = filepath.ToSlash(path)
			if path == "" || !fs.ValidPath(path) {
				return nil, nil, fmt.Errorf("feluqa: component path %q in %s must be a valid relative path", path, configPath)
			}
			components = append(components, ComponentDirectory{Namespace: *component.Namespace, Path: path})
		}
	}
	for index := range config.Views {
		config.Views[index].Path = filepath.ToSlash(config.Views[index].Path)
		if config.Views[index].Namespace == "" || config.Views[index].Path == "" || !fs.ValidPath(config.Views[index].Path) {
			return nil, nil, fmt.Errorf("feluqa: each view in %s needs a namespace and valid relative path", configPath)
		}
	}
	return components, config.Views, nil
}

type mergedFS []fs.FS

func (files mergedFS) Open(name string) (fs.File, error) {
	for _, source := range files {
		file, err := source.Open(name)
		if err == nil {
			return file, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
	}
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
}

func (files mergedFS) ReadDir(name string) ([]fs.DirEntry, error) {
	entries := make(map[string]fs.DirEntry)
	for _, source := range files {
		children, err := fs.ReadDir(source, name)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return nil, err
		}
		for _, child := range children {
			if prior, exists := entries[child.Name()]; exists {
				if !prior.IsDir() || !child.IsDir() {
					return nil, fmt.Errorf("feluqa: duplicate file %q in merged component directories", child.Name())
				}
				continue
			}
			entries[child.Name()] = child
		}
	}
	if len(entries) == 0 {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: fs.ErrNotExist}
	}
	children := make([]fs.DirEntry, 0, len(entries))
	for _, entry := range entries {
		children = append(children, entry)
	}
	sort.Slice(children, func(i, j int) bool { return children[i].Name() < children[j].Name() })
	return children, nil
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
			parsed, err := componentSlotTemplate(s, slot)
			if err != nil {
				return "", fmt.Errorf("feluqa: parse slot for %s: %w", name, err)
			}
			tmpl, err := parsed.Clone()
			if err != nil {
				return "", fmt.Errorf("feluqa: clone slot for %s: %w", name, err)
			}
			slotFuncs := view.Funcs(ctx)
			if _, exists := slotFuncs["dict"]; !exists {
				slotFuncs["dict"] = componentDict
			}
			for name, function := range s.ViewFuncs(ctx) {
				slotFuncs[name] = function
			}
			tmpl.Funcs(slotFuncs)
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

func componentSlotTemplate(set *ComponentSet, source string) (*template.Template, error) {
	if cached, ok := set.slotTemplates.Load(source); ok {
		return cached.(*template.Template), nil
	}
	functions := view.Funcs(context.Background())
	functions["dict"] = componentDict
	for name, function := range set.ViewFuncs(context.Background()) {
		functions[name] = function
	}
	parsed, err := template.New("component-slot").Funcs(functions).Parse(source)
	if err != nil {
		return nil, err
	}
	cached, _ := set.slotTemplates.LoadOrStore(source, parsed)
	return cached.(*template.Template), nil
}

func componentDict(pairs ...any) (map[string]any, error) {
	if len(pairs)%2 != 0 {
		return nil, fmt.Errorf("dict takes names and values in pairs, but has %d arguments", len(pairs))
	}
	values := make(map[string]any, len(pairs)/2)
	for i := 0; i < len(pairs); i += 2 {
		name, ok := pairs[i].(string)
		if !ok {
			return nil, fmt.Errorf("dict's argument %d is a name, so it must be a string, not %T", i+1, pairs[i])
		}
		values[name] = pairs[i+1]
	}
	return values, nil
}
