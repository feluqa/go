package manifest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func buildTimeline(root, out string) ([]map[string]any, error) {
	paths, err := filepath.Glob(filepath.Join(root, ".feluqa", "releases", "v*"))
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	var releases []map[string]any
	for _, dir := range paths {
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() {
			continue
		}
		version := strings.TrimPrefix(filepath.Base(dir), "v")
		releasePath := filepath.Join(dir, "release.json")
		release, err := readJSON[map[string]any](releasePath)
		if err != nil {
			return nil, fmt.Errorf("release %s needs release.json: %w", version, err)
		}
		notes, err := os.ReadFile(filepath.Join(dir, "notes.md"))
		if err != nil {
			return nil, fmt.Errorf("release %s needs notes.md: %w", version, err)
		}
		if fmt.Sprint(release["version"]) != version {
			return nil, fmt.Errorf("%s version %v does not match directory v%s", releasePath, release["version"], version)
		}
		if fmt.Sprint(release["schemaVersion"]) != "1" {
			return nil, fmt.Errorf("%s has unsupported schemaVersion %v", releasePath, release["schemaVersion"])
		}
		digest, err := treeHash(dir, root, false)
		if err != nil {
			return nil, err
		}
		images, err := releaseImages(release["images"], version)
		if err != nil {
			return nil, fmt.Errorf("%s images: %w", releasePath, err)
		}
		release["id"] = "v" + version
		release["version"] = version
		release["notes"] = string(notes)
		release["digest"] = digest
		release["images"] = images
		releases = append(releases, release)
		assetDir := filepath.Join(dir, "assets")
		if _, err := os.Stat(assetDir); err == nil {
			if err := copyTree(assetDir, filepath.Join(out, "timeline-assets", "v"+version)); err != nil {
				return nil, err
			}
		}
	}
	sort.Slice(releases, func(i, j int) bool { return fmt.Sprint(releases[i]["date"]) > fmt.Sprint(releases[j]["date"]) })
	return releases, nil
}

func releaseImages(value any, version string) ([]map[string]string, error) {
	if value == nil {
		return []map[string]string{}, nil
	}
	items, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf("expected an array")
	}
	out := make([]map[string]string, 0, len(items))
	for _, item := range items {
		src, ok := item.(string)
		if !ok {
			return nil, fmt.Errorf("expected image paths to be strings")
		}
		out = append(out, map[string]string{"src": src, "url": "timeline-assets/v" + version + "/" + strings.TrimPrefix(src, "assets/")})
	}
	return out, nil
}

func assertTimelineUnchanged(path string, current []map[string]any) error {
	published, err := readJSON[struct {
		Releases []map[string]any `json:"releases"`
	}](path)
	if err != nil {
		return err
	}
	for _, publishedRelease := range published.Releases {
		found := false
		for _, now := range current {
			if now["id"] == publishedRelease["id"] && now["digest"] == publishedRelease["digest"] {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("published release %v changed or disappeared", publishedRelease["id"])
		}
	}
	return nil
}

func treeHash(dir, root string, includePaths bool) (string, error) {
	var paths []string
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		paths = append(paths, path)
		return nil
	})
	if err != nil {
		return "", err
	}
	sort.Strings(paths)
	var content bytes.Buffer
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		if includePaths {
			rel, _ := filepath.Rel(root, path)
			fileDigest := digestBytes(data)
			fmt.Fprintf(&content, "%s  %s\n", fileDigest, filepath.ToSlash(rel))
		} else {
			content.Write(data)
		}
	}
	return digestBytes(content.Bytes()), nil
}

func copyTree(source, target string) error {
	return filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		destination := filepath.Join(target, rel)
		if entry.IsDir() {
			return os.MkdirAll(destination, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
			return err
		}
		return os.WriteFile(destination, data, 0o644)
	})
}

func writeJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func decodeStream[T any](reader io.Reader) ([]T, error) {
	decoder := json.NewDecoder(reader)
	var values []T
	for {
		var value T
		if err := decoder.Decode(&value); err != nil {
			if err == io.EOF {
				return values, nil
			}
			return nil, err
		}
		values = append(values, value)
	}
}
