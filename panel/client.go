package panel

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io/fs"
	"strings"
)

// FrontendBuild describes the single Vite output a panel serves.
type FrontendBuild struct {
	Namespace string
	Files     fs.FS
	Entry     string
	DevURL    string
}

// EmbeddedBuild creates an app build backed by an embedded Vite output tree.
func EmbeddedBuild(files fs.FS) FrontendBuild {
	return FrontendBuild{Namespace: "feluqa-panel", Files: files, Entry: "virtual:feluqa/entry"}
}

//go:embed all:dist
var defaultBundle embed.FS

//go:embed views
var clientViews embed.FS

func defaultFrontend() FrontendBuild {
	files, err := fs.Sub(defaultBundle, "dist")
	if err != nil {
		panic(err)
	}
	return EmbeddedBuild(files)
}

func (f FrontendBuild) check() error {
	if f.DevURL != "" {
		return nil
	}
	if f.Namespace == "" || strings.HasPrefix(f.Namespace, ".") || strings.ContainsAny(f.Namespace, "/\\ ") {
		return fmt.Errorf("panel: frontend namespace %q must be one path segment", f.Namespace)
	}
	if f.Files == nil {
		return errors.New("panel: frontend build has no files")
	}
	if f.Entry == "" {
		return errors.New("panel: frontend build has no Vite entry")
	}
	return nil
}

type manifestEntry struct {
	File    string   `json:"file"`
	CSS     []string `json:"css"`
	Imports []string `json:"imports"`
}

type frontendAssets struct {
	build    FrontendBuild
	script   string
	styles   []string
	preloads []string
	hash     string
}

func readFrontend(f FrontendBuild) (*frontendAssets, error) {
	if err := f.check(); err != nil {
		return nil, err
	}
	if f.DevURL != "" {
		return &frontendAssets{build: f, script: f.DevURL}, nil
	}
	raw, err := fs.ReadFile(f.Files, ".vite/manifest.json")
	if err != nil {
		return nil, fmt.Errorf("panel: read Vite manifest: %w", err)
	}
	manifest := map[string]manifestEntry{}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return nil, fmt.Errorf("panel: decode Vite manifest: %w", err)
	}
	entry, ok := manifest[f.Entry]
	if !ok || entry.File == "" {
		return nil, fmt.Errorf("panel: Vite manifest has no entry %q", f.Entry)
	}
	a := &frontendAssets{build: f, script: entry.File}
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
				a.preloads = append(a.preloads, file)
			}
			walk(imported)
		}
		for _, css := range chunk.CSS {
			if !seen["css:"+css] {
				seen["css:"+css] = true
				a.styles = append(a.styles, css)
			}
		}
	}
	walk(f.Entry)
	h := fnv.New64a()
	_, _ = h.Write(raw)
	a.hash = fmt.Sprintf("%x", h.Sum64())
	return a, nil
}

func (p *Panel) frontend() FrontendBuild {
	if p.frontendBuild != nil {
		return *p.frontendBuild
	}
	return defaultFrontend()
}
