package feluqa

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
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

// ComponentSet registers filesystem-backed components with Laravel's view
// system.
type ComponentSet struct {
	directories []ComponentDirectory
}

var componentSlots sync.Map
var componentNamespacePattern = regexp.MustCompile(`<x-([A-Za-z][A-Za-z0-9_-]*):`)

// NewComponentSet creates a component registry from application directories.
func NewComponentSet(directories ...ComponentDirectory) *ComponentSet {
	return &ComponentSet{directories: append([]ComponentDirectory(nil), directories...)}
}

// Register discovers the component templates below the application's base
// path and registers their namespaces with Laravel.
func (s *ComponentSet) Register(app *laravel.Registrar) error {
	directories := s.directories
	if len(directories) == 0 {
		var err error
		directories, err = discoverComponentDirectories(app.Config().App.BasePath)
		if err != nil {
			return err
		}
	}
	if len(directories) == 0 {
		return nil
	}

	pathsByNamespace := make(map[string]map[string]bool, len(directories))
	filesByNamespace := make(map[string][]fs.FS, len(directories))
	var namespaces []string
	sources := make([]components.Source, 0, len(directories))
	for _, directory := range directories {
		if directory.Namespace == "" || directory.Path == "" || !fs.ValidPath(directory.Path) {
			return fmt.Errorf("feluqa: component directories need a namespace and a valid base-path-relative path")
		}
		if pathsByNamespace[directory.Namespace] == nil {
			pathsByNamespace[directory.Namespace] = map[string]bool{}
			namespaces = append(namespaces, directory.Namespace)
		}
		if pathsByNamespace[directory.Namespace][directory.Path] {
			return fmt.Errorf("feluqa: path %q is configured more than once for component namespace %q", directory.Path, directory.Namespace)
		}
		pathsByNamespace[directory.Namespace][directory.Path] = true

		root, err := fs.Sub(os.DirFS(app.Config().App.BasePath), filepath.ToSlash(directory.Path))
		if err != nil {
			return fmt.Errorf("feluqa: open component directory %q: %w", directory.Path, err)
		}
		if _, err := fs.ReadDir(root, "."); err != nil {
			return fmt.Errorf("feluqa: read component directory %q: %w", directory.Path, err)
		}
		filesByNamespace[directory.Namespace] = append(filesByNamespace[directory.Namespace], root)
		sources = append(sources, components.Source{Namespace: directory.Namespace, Files: root})
	}

	library, err := components.Discover(sources...)
	if err != nil {
		return err
	}
	for _, namespace := range namespaces {
		app.Views(namespace, library.Files(mergedFS(filesByNamespace[namespace])))
	}
	app.ViewFuncs(s.ViewFuncs)
	return nil
}

func discoverComponentDirectories(basePath string) ([]ComponentDirectory, error) {
	root := filepath.Join(basePath, "resources", "components")
	entries, err := os.ReadDir(root)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("feluqa: read resources/components: %w", err)
	}

	directories := []ComponentDirectory{}
	var flatFiles bool
	for _, entry := range entries {
		path := filepath.Join(root, entry.Name())
		if entry.IsDir() {
			if hasComponentTemplates(path) {
				directories = append(directories, ComponentDirectory{
					Namespace: entry.Name(),
					Path:      filepath.ToSlash(filepath.Join("resources", "components", entry.Name())),
				})
			}
			continue
		}
		if strings.HasSuffix(entry.Name(), ".go.html") {
			flatFiles = true
		}
	}

	if flatFiles {
		namespaces, err := componentNamespaces(filepath.Join(basePath, "resources", "views"))
		if err != nil {
			return nil, err
		}
		if len(namespaces) != 1 {
			namespaces, err = componentNamespaces(filepath.Join(basePath, "resources", "components"))
		}
		if err != nil {
			return nil, err
		}
		if len(namespaces) != 1 {
			return nil, fmt.Errorf("feluqa: flat component files need one namespace in their x-tags; found %d, use resources/components/<namespace>/ for multiple namespaces", len(namespaces))
		}
		directories = append(directories, ComponentDirectory{
			Namespace: namespaces[0],
			Path:      "resources/components",
		})
	}

	viewNamespaces := make(map[string]bool)
	for _, directory := range directories {
		viewPath := filepath.Join(basePath, "resources", "views", directory.Namespace)
		info, err := os.Stat(viewPath)
		if errors.Is(err, fs.ErrNotExist) || err == nil && !info.IsDir() {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("feluqa: inspect resources/views/%s: %w", directory.Namespace, err)
		}
		if viewNamespaces[directory.Namespace] {
			continue
		}
		viewNamespaces[directory.Namespace] = true
		directories = append(directories, ComponentDirectory{
			Namespace: directory.Namespace,
			Path:      filepath.ToSlash(filepath.Join("resources", "views", directory.Namespace)),
		})
	}

	return directories, nil
}

func hasComponentTemplates(root string) bool {
	found := false
	_ = fs.WalkDir(os.DirFS(root), ".", func(name string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && strings.HasSuffix(name, ".go.html") {
			found = true
		}
		return err
	})
	return found
}

func componentNamespaces(roots ...string) ([]string, error) {
	namespaces := map[string]bool{}
	for _, root := range roots {
		info, err := os.Stat(root)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("feluqa: inspect %s: %w", root, err)
		}
		if !info.IsDir() {
			continue
		}
		files := os.DirFS(root)
		err = fs.WalkDir(files, ".", func(name string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(name, ".html") {
				return err
			}
			contents, err := fs.ReadFile(files, name)
			if err != nil {
				return err
			}
			for _, match := range componentNamespacePattern.FindAllSubmatch(contents, -1) {
				namespaces[string(match[1])] = true
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("feluqa: inspect component namespaces in %s: %w", root, err)
		}
	}
	result := make([]string, 0, len(namespaces))
	for namespace := range namespaces {
		result = append(result, namespace)
	}
	sort.Strings(result)
	return result, nil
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
	if cached, ok := componentSlots.Load(source); ok {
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
	cached, _ := componentSlots.LoadOrStore(source, parsed)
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
