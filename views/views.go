// Package views adapts .go.html files to Laravel's standard HTML view registry.
package views

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
)

// Files exposes .go.html files as logical .html views, so Laravel resolves
// layout.go.html as layout and keeps the Go-template suffix in the source file.
func Files(files fs.FS) fs.FS {
	return goHTMLFS{files: files}
}

type goHTMLFS struct{ files fs.FS }

func (f goHTMLFS) Open(name string) (fs.File, error) {
	file, err := f.files.Open(name)
	if err == nil || !errors.Is(err, fs.ErrNotExist) || !strings.HasSuffix(name, ".html") || strings.HasSuffix(name, ".go.html") {
		return file, err
	}
	return f.files.Open(strings.TrimSuffix(name, ".html") + ".go.html")
}

func (f goHTMLFS) ReadDir(name string) ([]fs.DirEntry, error) {
	entries, err := fs.ReadDir(f.files, name)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool, len(entries))
	for index, entry := range entries {
		logical := entry.Name()
		if strings.HasSuffix(logical, ".go.html") {
			logical = strings.TrimSuffix(logical, ".go.html") + ".html"
			entries[index] = renamedEntry{DirEntry: entry, name: logical}
		}
		if seen[logical] {
			return nil, fmt.Errorf("feluqa/views: multiple files resolve to %q", path.Join(name, logical))
		}
		seen[logical] = true
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	return entries, nil
}

type renamedEntry struct {
	fs.DirEntry
	name string
}

func (e renamedEntry) Name() string { return e.name }
