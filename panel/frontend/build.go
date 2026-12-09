package frontend

import (
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io/fs"
	"strings"
)

// Build describes one Vite output served by a panel.
type Build struct {
	Namespace string
	Files     fs.FS
	Entry     string
	DevURL    string
}

// Assets is the resolved entrypoint and static assets from a Vite manifest.
type Assets struct {
	Build    Build
	Script   string
	Styles   []string
	Preloads []string
	Hash     string
}

type manifestEntry struct {
	File    string   `json:"file"`
	CSS     []string `json:"css"`
	Imports []string `json:"imports"`
}

// Read resolves the entry and its imported CSS/preloads from a Vite manifest.
func Read(build Build) (*Assets, error) {
	if build.DevURL != "" {
		return &Assets{Build: build, Script: build.DevURL}, nil
	}
	if build.Namespace == "" || strings.HasPrefix(build.Namespace, ".") || strings.ContainsAny(build.Namespace, "/\\ ") {
		return nil, fmt.Errorf("panel: frontend namespace %q must be one path segment", build.Namespace)
	}
	if build.Files == nil {
		return nil, errors.New("panel: frontend build has no files")
	}
	if build.Entry == "" {
		return nil, errors.New("panel: frontend build has no Vite entry")
	}
	raw, err := fs.ReadFile(build.Files, ".vite/manifest.json")
	if err != nil {
		return nil, fmt.Errorf("panel: read Vite manifest: %w", err)
	}
	manifest := map[string]manifestEntry{}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return nil, fmt.Errorf("panel: decode Vite manifest: %w", err)
	}
	entry, ok := manifest[build.Entry]
	if !ok || entry.File == "" {
		return nil, fmt.Errorf("panel: Vite manifest has no entry %q", build.Entry)
	}
	assets := &Assets{Build: build, Script: entry.File}
	seen := map[string]bool{}
	var walk func(string)
	walk = func(key string) {
		if seen[key] {
			return
		}
		seen[key] = true
		chunk := manifest[key]
		for _, imported := range chunk.Imports {
			if file := manifest[imported].File; file != "" && !seen["js:"+file] {
				seen["js:"+file] = true
				assets.Preloads = append(assets.Preloads, file)
			}
			walk(imported)
		}
		for _, css := range chunk.CSS {
			if !seen["css:"+css] {
				seen["css:"+css] = true
				assets.Styles = append(assets.Styles, css)
			}
		}
	}
	walk(build.Entry)
	h := fnv.New64a()
	_, _ = h.Write(raw)
	assets.Hash = fmt.Sprintf("%x", h.Sum64())
	return assets, nil
}

// Register resolves builds and registers each unique production namespace.
func Register(names []string, builds []Build, registerAsset func(string, fs.FS)) ([]*Assets, error) {
	seen := map[string]string{}
	assets := make([]*Assets, len(builds))
	for i, build := range builds {
		resolved, err := Read(build)
		if err != nil {
			return nil, fmt.Errorf("panel %q frontend: %w", names[i], err)
		}
		if build.DevURL == "" {
			if prior, ok := seen[build.Namespace]; ok {
				if prior != resolved.Hash {
					return nil, fmt.Errorf("panel: panels use different builds with frontend namespace %q", build.Namespace)
				}
			} else {
				seen[build.Namespace] = resolved.Hash
				registerAsset(build.Namespace, build.Files)
			}
		}
		assets[i] = resolved
	}
	return assets, nil
}
