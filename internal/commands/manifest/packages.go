package manifest

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type packageManifest struct {
	Name                 string `json:"name"`
	Description          any    `json:"description"`
	License              any    `json:"license"`
	Version              any    `json:"version"`
	Dependencies         any    `json:"dependencies"`
	PeerDependencies     any    `json:"peerDependencies"`
	PeerDependenciesMeta any    `json:"peerDependenciesMeta"`
	DevDependencies      any    `json:"devDependencies"`
	Feluqa               struct {
		ID        string          `json:"id"`
		Name      any             `json:"name"`
		Icon      any             `json:"icon"`
		Status    any             `json:"status"`
		Layer     any             `json:"layer"`
		Since     any             `json:"since"`
		DependsOn []string        `json:"dependsOn"`
		Provides  json.RawMessage `json:"provides"`
	} `json:"feluqa"`
}

func packageMetadata(root, version, license string) (map[string]ownerMetadata, error) {
	owners := map[string]ownerMetadata{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			rel, _ := filepath.Rel(root, path)
			rel = filepath.ToSlash(rel)
			if entry.Name() == ".git" || entry.Name() == "vendor" || entry.Name() == "node_modules" || rel == "frontend/dist" {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.Name() != "package.json" {
			return nil
		}
		var raw packageManifest
		if err := readInto(path, &raw); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if raw.Feluqa.ID == "" || len(raw.Feluqa.Provides) > 0 && string(raw.Feluqa.Provides) != "null" {
			return nil
		}
		rel, err := filepath.Rel(root, filepath.Dir(path))
		if err != nil {
			return err
		}
		dir := filepath.ToSlash(rel)
		if dir == "" {
			dir = "."
		}
		ownerName, _ := raw.Feluqa.Name.(string)
		owners[dir] = ownerMetadata{
			Dir: dir, ID: raw.Feluqa.ID, Name: ownerName, NPMName: raw.Name,
			Description: raw.Description, License: license, Version: version,
			Icon: raw.Feluqa.Icon, Status: raw.Feluqa.Status, Layer: raw.Feluqa.Layer,
			Since: raw.Feluqa.Since, DependsOn: raw.Feluqa.DependsOn, Provides: raw.Feluqa.Provides,
		}
		return nil
	})
	return owners, err
}

func packageCatalog(root string, packages []goPackage, owners map[string]ownerMetadata) ([]map[string]any, error) {
	byDir := make(map[string]goPackage, len(packages))
	for _, pkg := range packages {
		rel, _ := filepath.Rel(root, pkg.Dir)
		byDir[filepath.ToSlash(rel)] = pkg
	}
	for _, pkg := range packages {
		rel, _ := filepath.Rel(root, pkg.Dir)
		dir := filepath.ToSlash(rel)
		owner := ownerFor(dir, owners)
		if owner.ID == "" && !isInternalPackage(dir) {
			return nil, fmt.Errorf("Go package %s has no catalog owner", pkg.ImportPath)
		}
	}

	dirs := make([]string, 0, len(owners))
	for dir := range owners {
		dirs = append(dirs, dir)
	}
	sort.Strings(dirs)
	var catalog []map[string]any
	for _, dir := range dirs {
		meta := owners[dir]
		if dir == "frontend" {
			continue
		}
		primary, ok := byDir[dir]
		if !ok {
			return nil, fmt.Errorf("catalog root %s has no Go package", dir)
		}
		depends := meta.DependsOn
		if depends == nil {
			depends = []string{}
		}
		entry := map[string]any{
			"id": meta.ID, "name": meta.Name, "npmName": meta.NPMName,
			"description": meta.Description, "license": meta.License, "version": meta.Version,
			"icon": meta.Icon, "status": meta.Status, "layer": meta.Layer, "since": meta.Since,
			"importPath": primary.ImportPath, "dir": dir, "goName": primary.Name,
			"doc": primary.Doc, "dependsOn": depends,
		}
		if meta.Name == "" || meta.NPMName == "" || meta.Description == nil || meta.License == nil || meta.Icon == nil || meta.Status == nil || meta.Layer == nil || meta.Since == nil {
			return nil, fmt.Errorf("Go package catalog owner %s lacks required npm/Feluqa metadata", primary.ImportPath)
		}
		catalog = append(catalog, entry)
	}
	sort.Slice(catalog, func(i, j int) bool { return catalog[i]["importPath"].(string) < catalog[j]["importPath"].(string) })
	return catalog, nil
}

func ownerFor(dir string, owners map[string]ownerMetadata) ownerMetadata {
	if dir == "" {
		dir = "."
	}
	var best ownerMetadata
	for candidate, owner := range owners {
		if dir == candidate || candidate == "." || strings.HasPrefix(dir, candidate+"/") {
			if len(candidate) > len(best.Dir) {
				best = owner
			}
		}
	}
	return best
}

func isInternalPackage(dir string) bool {
	return dir == "internal" || strings.HasPrefix(dir, "internal/") || strings.Contains(dir, "/internal/")
}

func goDependencies(ctx context.Context, root string) ([]map[string]any, error) {
	text, err := output(ctx, root, "go", "list", "-m", "-json", "all")
	if err != nil {
		return nil, err
	}
	modules, err := decodeStream[listedModule](strings.NewReader(text))
	if err != nil {
		return nil, err
	}
	var dependencies []map[string]any
	for _, module := range modules {
		if module.Main {
			continue
		}
		dependencies = append(dependencies, map[string]any{"path": module.Path, "version": module.Version, "indirect": module.Indirect})
	}
	return dependencies, nil
}

type listedModule struct {
	Path     string
	Version  string
	Main     bool
	Indirect bool
}

func readJSON[T any](path string) (T, error) {
	var result T
	if err := readInto(path, &result); err != nil {
		return result, err
	}
	return result, nil
}

func readInto(path string, result any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, result); err != nil {
		return fmt.Errorf("decode %s: %w", path, err)
	}
	return nil
}
