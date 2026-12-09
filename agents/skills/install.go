package skills

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

const marker = ".installed-by-skills-install"
const markerText = "Written by skills:install from the Go packages the app uses.\n" +
	"Rerun it after an upgrade; edits here are replaced.\n"

// Source is one skill folder and its embedded files.
type Source struct {
	Name  string
	Files fs.FS
}

// Sources returns each immediate skill folder in fsys as a Source.
func Sources(fsys fs.FS) ([]Source, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, err
	}
	var out []Source
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		files, err := fs.Sub(fsys, entry.Name())
		if err != nil {
			return nil, err
		}
		out = append(out, Source{Name: entry.Name(), Files: files})
	}
	return out, nil
}

// Change reports what Install did for one skill folder.
type Change struct {
	Name   string
	Status string // installed, updated, current, own, removed
}

// Install writes the shipped skills under dir. It never overwrites an
// unmarked directory, which belongs to the application. With check enabled,
// it writes nothing and returns an error if an installed copy is missing or
// stale.
func Install(sources []Source, dir string, check bool) ([]Change, error) {
	var changes []Change
	type owned struct {
		by    string
		files map[string][]byte
	}
	owners := map[string]owned{}
	unique := make([]Source, 0, len(sources))
	for _, source := range sources {
		if source.Name == "" || !fs.ValidPath(source.Name) || strings.Contains(source.Name, "/") {
			return nil, fmt.Errorf("invalid skill name %q", source.Name)
		}
		if _, err := fs.Stat(source.Files, "SKILL.md"); err != nil {
			return nil, fmt.Errorf("skill %q has no SKILL.md", source.Name)
		}
		files, err := skillFiles(source.Files)
		if err != nil {
			return nil, fmt.Errorf("skill %q: %w", source.Name, err)
		}
		if first, ok := owners[source.Name]; ok {
			if !maps.EqualFunc(first.files, files, bytes.Equal) {
				return nil, fmt.Errorf("skill %q comes from both %s and another source; rename one", source.Name, first.by)
			}
			continue
		}
		owners[source.Name] = owned{by: "another source", files: files}
		unique = append(unique, source)
	}

	stale := []string{}
	names := map[string]bool{}
	for _, source := range unique {
		names[source.Name] = true
		target := filepath.Join(dir, source.Name)
		state, err := skillState(target, source.Files)
		if err != nil {
			return nil, err
		}
		switch state {
		case own:
			changes = append(changes, Change{Name: source.Name, Status: "own"})
		case current:
			changes = append(changes, Change{Name: source.Name, Status: "current"})
		case missing, outdated:
			if check {
				stale = append(stale, source.Name)
				continue
			}
			if err := writeSkill(target, source.Files); err != nil {
				return nil, err
			}
			status := "installed"
			if state == outdated {
				status = "updated"
			}
			changes = append(changes, Change{Name: source.Name, Status: status})
		}
	}
	removed, err := staleManagedSkills(dir, names)
	if err != nil {
		return nil, err
	}
	for _, name := range removed {
		if check {
			stale = append(stale, name)
			continue
		}
		if err := os.RemoveAll(filepath.Join(dir, name)); err != nil {
			return nil, err
		}
		changes = append(changes, Change{Name: name, Status: "removed"})
	}
	if len(stale) > 0 {
		slices.Sort(stale)
		return changes, fmt.Errorf("skills out of date in %s: %s; run skills:install", dir, strings.Join(stale, ", "))
	}
	return changes, nil
}

type state int

const (
	missing state = iota
	outdated
	current
	own
)

var errDiffers = errors.New("skill differs")

func skillState(target string, from fs.FS) (state, error) {
	if _, err := os.Stat(target); errors.Is(err, fs.ErrNotExist) {
		return missing, nil
	} else if err != nil {
		return 0, err
	}
	if _, err := os.Stat(filepath.Join(target, marker)); err != nil {
		return own, nil
	}
	want, err := skillFiles(from)
	if err != nil {
		return 0, err
	}
	have := 0
	err = filepath.WalkDir(target, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(target, p)
		rel = filepath.ToSlash(rel)
		if rel == marker {
			return nil
		}
		body, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if w, ok := want[rel]; !ok || !bytes.Equal(w, body) {
			return errDiffers
		}
		if path.Ext(rel) == ".sh" && runtime.GOOS != "windows" {
			if info, err := d.Info(); err != nil || info.Mode()&0o100 == 0 {
				return errDiffers
			}
		}
		have++
		return nil
	})
	if errors.Is(err, errDiffers) || (err == nil && have != len(want)) {
		return outdated, nil
	}
	if err != nil {
		return 0, err
	}
	return current, nil
}

func skillFiles(from fs.FS) (map[string][]byte, error) {
	files := map[string][]byte{}
	err := fs.WalkDir(from, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		files[p], err = fs.ReadFile(from, p)
		return err
	})
	return files, err
}

func writeSkill(target string, from fs.FS) error {
	if err := os.RemoveAll(target); err != nil {
		return err
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(target, marker), []byte(markerText), 0o644); err != nil {
		return err
	}
	return fs.WalkDir(from, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		dst := filepath.Join(target, filepath.FromSlash(p))
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		body, err := fs.ReadFile(from, p)
		if err != nil {
			return err
		}
		mode := os.FileMode(0o644)
		if path.Ext(p) == ".sh" {
			mode = 0o755
		}
		return os.WriteFile(dst, body, mode)
	})
}

func staleManagedSkills(dir string, shipped map[string]bool) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, entry := range entries {
		if !entry.IsDir() || shipped[entry.Name()] {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, entry.Name(), marker)); err == nil {
			out = append(out, entry.Name())
		}
	}
	return out, nil
}
