package feluqa

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"go.feluqa.numerimondes.com/views"
	laravel "go.laravel.com"
)

// ViewDirectory maps a Laravel view namespace to a directory below the
// application's base path.
type ViewDirectory struct {
	Namespace string `json:"namespace"`
	Path      string `json:"path"`
}

// ViewSet registers application view directories with Laravel.
type ViewSet struct {
	directories []ViewDirectory
}

// NewViewSet creates a view registry from application directories.
func NewViewSet(directories ...ViewDirectory) *ViewSet {
	return &ViewSet{directories: append([]ViewDirectory(nil), directories...)}
}

// Register reads config/views.json when no directories were supplied, then
// registers each namespace through Laravel's normal view registry.
func (s *ViewSet) Register(app *laravel.Registrar) error {
	directories := s.directories
	if len(directories) == 0 {
		var err error
		directories, err = discoverViewConfiguration(app.Config().App.BasePath)
		if err != nil {
			return err
		}
	}

	seen := make(map[string]bool, len(directories))
	for _, directory := range directories {
		if directory.Namespace == "" || directory.Path == "" || !fs.ValidPath(directory.Path) {
			return fmt.Errorf("feluqa: view directories need a namespace and a valid base-path-relative path")
		}
		if seen[directory.Namespace] {
			return fmt.Errorf("feluqa: view namespace %q is configured more than once", directory.Namespace)
		}
		seen[directory.Namespace] = true

		root, err := fs.Sub(os.DirFS(app.Config().App.BasePath), filepath.ToSlash(directory.Path))
		if err != nil {
			return fmt.Errorf("feluqa: open view directory %q: %w", directory.Path, err)
		}
		if _, err := fs.ReadDir(root, "."); err != nil {
			return fmt.Errorf("feluqa: read view directory %q: %w", directory.Path, err)
		}
		app.Views(directory.Namespace, views.Files(root))
	}

	return nil
}

func discoverViewConfiguration(basePath string) ([]ViewDirectory, error) {
	configPath := filepath.Join(basePath, "config", "views.json")
	contents, err := os.ReadFile(configPath)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("feluqa: read %s: %w", configPath, err)
	}

	var config struct {
		Views []ViewDirectory `json:"views"`
	}
	decoder := json.NewDecoder(bytes.NewReader(contents))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&config); err != nil {
		return nil, fmt.Errorf("feluqa: decode %s: %w", configPath, err)
	}
	for index := range config.Views {
		config.Views[index].Path = filepath.ToSlash(config.Views[index].Path)
		if config.Views[index].Namespace == "" || config.Views[index].Path == "" || !fs.ValidPath(config.Views[index].Path) {
			return nil, fmt.Errorf("feluqa: each view in %s needs a namespace and valid relative path", configPath)
		}
	}
	return config.Views, nil
}
