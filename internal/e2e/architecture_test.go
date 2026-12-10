package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// panelFlatFileLimit is a deliberate exception: methods on the public panel
// DSL receivers (S, Ctx, Page, FieldBuilder, TableBuilder and endpointCtx)
// cannot move to another Go package without moving/changing those public types
// or creating an import cycle. Independent contracts and frontend middleware
// have already moved to their owner packages. Any new panel files require
// reviewing this boundary and will exceed this fixed ceiling.
const panelFlatFileLimit = 61

type goPackage struct {
	Dir          string
	ImportPath   string
	Name         string
	Imports      []string
	GoFiles      []string
	CgoFiles     []string
	TestGoFiles  []string
	XTestGoFiles []string
}

type packageMetadata struct {
	Name        string          `json:"name"`
	ID          string          `json:"id"`
	Layer       int             `json:"layer"`
	DependsOn   []string        `json:"dependsOn"`
	Description json.RawMessage `json:"description"`
	License     json.RawMessage `json:"license"`
	Version     json.RawMessage `json:"version"`
}

type packageManifest struct {
	Name        string          `json:"name"`
	Version     string          `json:"version"`
	Description string          `json:"description"`
	License     string          `json:"license"`
	Feluqa      packageMetadata `json:"feluqa"`
}

func TestArchitectureRules(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	moduleCmd := exec.Command("go", "list", "-m")
	moduleCmd.Dir = root
	moduleOut, err := moduleCmd.Output()
	if err != nil {
		t.Fatalf("go list -m: %v", err)
	}
	module := strings.TrimSpace(string(moduleOut))

	list := exec.Command("go", "list", "-json", "./...")
	list.Dir = root
	list.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod")
	output, err := list.Output()
	if err != nil {
		t.Fatalf("go list -json ./...: %v", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(output))
	var packages []goPackage
	for decoder.More() {
		var p goPackage
		if err := decoder.Decode(&p); err != nil {
			t.Fatalf("decode go list package: %v", err)
		}
		packages = append(packages, p)
	}

	metadataByDir := map[string]packageMetadata{}
	if err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && excludedDir(entry.Name()) {
			return filepath.SkipDir
		}
		if entry.IsDir() || entry.Name() != "package.json" {
			return nil
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var manifest packageManifest
		if err := json.Unmarshal(body, &manifest); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		meta := manifest.Feluqa
		if meta.ID == "" {
			return nil
		}
		if manifest.Name == "" || manifest.Version == "" || manifest.Description == "" || manifest.License == "" || meta.Name == "" {
			return fmt.Errorf("%s: package.json requires standard name, version, description, license and feluqa.name", path)
		}
		if len(meta.Description) != 0 || len(meta.License) != 0 || len(meta.Version) != 0 {
			return fmt.Errorf("%s: keep description, license and version in the npm-standard package.json fields", path)
		}
		rel, _ := filepath.Rel(root, filepath.Dir(path))
		metadataByDir[filepath.ToSlash(rel)] = meta
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	var violations []string
	packageLayers := map[string]int{}
	packageDirs := map[string]string{}
	packageOwners := map[string]string{}
	packageOwnerMetadata := map[string]packageMetadata{}
	for _, p := range packages {
		rel, err := filepath.Rel(root, p.Dir)
		if err != nil {
			t.Fatal(err)
		}
		rel = filepath.ToSlash(rel)
		packageDirs[p.ImportPath] = rel
		meta, ownerDir, hasOwner := metadataForDir(rel, metadataByDir)
		layer, ok := packageLayer(rel, metadataByDir)
		if !ok && !strings.Contains(rel, "/internal/") && !strings.HasPrefix(rel, "internal/") {
			violations = append(violations, rel+": missing architecture layer")
		}
		packageLayers[p.ImportPath] = layer
		if hasOwner {
			packageOwners[p.ImportPath] = ownerDir
			packageOwnerMetadata[p.ImportPath] = meta
		}

		internal := rel == "internal" || strings.HasPrefix(rel, "internal/") || strings.Contains(rel, "/internal/")
		if !internal {
			if !hasNamedFile(p.GoFiles, "doc.go") && !hasNamedFile(p.CgoFiles, "doc.go") {
				violations = append(violations, rel+": missing doc.go")
			}
			if !hasOwner {
				violations = append(violations, rel+": missing catalog owner package.json with feluqa metadata")
			}
			if rel != "." {
				parent := filepath.ToSlash(filepath.Dir(rel))
				if parent != "." {
					if _, parentOwner, ok := metadataForDir(parent, metadataByDir); ok {
						if _, err := os.Stat(filepath.Join(p.Dir, "package.json")); err == nil {
							violations = append(violations, rel+": nested Go subpackage must inherit package metadata from "+parentOwner)
						}
					}
				}
			}
		}

		fileLimit := 30
		if rel == "panel" {
			fileLimit = panelFlatFileLimit
		}
		if len(p.GoFiles)+len(p.CgoFiles) > fileLimit {
			violations = append(violations, fmt.Sprintf("%s: %d non-test Go files (limit %d)", rel, len(p.GoFiles)+len(p.CgoFiles), fileLimit))
		}
		for _, name := range append(append([]string{}, p.TestGoFiles...), p.XTestGoFiles...) {
			file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(p.Dir, name), nil, parser.PackageClauseOnly)
			if err != nil {
				violations = append(violations, fmt.Sprintf("%s/%s: parse package clause: %v", rel, name, err))
				continue
			}
			if file.Name.Name != p.Name && file.Name.Name != p.Name+"_test" {
				violations = append(violations, fmt.Sprintf("%s/%s: package %s tests package %s from another directory", rel, name, file.Name.Name, file.Name.Name))
			}
		}
	}

	for _, p := range packages {
		fromLayer := packageLayers[p.ImportPath]
		fromDir := packageDirs[p.ImportPath]
		meta := packageOwnerMetadata[p.ImportPath]
		for _, imported := range p.Imports {
			if imported != module && !strings.HasPrefix(imported, module+"/") {
				continue
			}
			if strings.HasPrefix(imported, module+"/modules/") && fromLayer < 5 {
				violations = append(violations, p.ImportPath+" imports module package "+imported)
			}
			toLayer, exists := packageLayers[imported]
			if !exists {
				continue
			}
			if fromLayer == 6 || strings.Contains(fromDir, "/internal/") || strings.HasPrefix(fromDir, "internal/") {
				continue
			}
			if toLayer > fromLayer {
				violations = append(violations, fmt.Sprintf("%s (L%d) imports upward to %s (L%d)", p.ImportPath, fromLayer, imported, toLayer))
				continue
			}
			if toLayer == fromLayer {
				if packageOwners[p.ImportPath] != packageOwners[imported] {
					fromID := meta.ID
					toID := packageOwnerMetadata[imported].ID
					if !allowedSameLayerEdge(fromID, toID, meta.DependsOn, imported) {
						violations = append(violations, fmt.Sprintf("%s (L%d) has forbidden same-layer import of %s", p.ImportPath, fromLayer, imported))
					}
				}
			}
			fromOwner := packageOwners[p.ImportPath]
			toOwner := packageOwners[imported]
			if strings.HasPrefix(fromOwner, "modules/") && strings.HasPrefix(toOwner, "modules/") && fromOwner != toOwner {
				toID := packageOwnerMetadata[imported].ID
				if !allowedModuleDependency(meta.DependsOn, toID, imported) {
					violations = append(violations, p.ImportPath+" imports module "+imported+" without a declared dependency")
				}
			}
		}
	}

	if err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if excludedDir(entry.Name()) {
				return filepath.SkipDir
			}
			if isCatchAll(entry.Name()) && filepath.ToSlash(path) != filepath.Join(root, "modules", "common") {
				violations = append(violations, filepath.ToSlash(path)+": catch-all directory name")
			}
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		if strings.Contains(strings.ToLower(rel), "admin") {
			violations = append(violations, rel+": forbidden path fragment")
		}
		if filepath.Ext(path) != ".go" {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return nil
		}
		ast.Inspect(file, func(node ast.Node) bool {
			id, ok := node.(*ast.Ident)
			if ok && strings.Contains(strings.ToLower(id.Name), "admin") {
				violations = append(violations, rel+": identifier "+id.Name+" contains forbidden word")
			}
			return true
		})
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	if len(violations) != 0 {
		t.Fatalf("architecture violations (%d):\n%s", len(violations), strings.Join(violations, "\n"))
	}
}

func packageLayer(dir string, metadata map[string]packageMetadata) (int, bool) {
	if meta, _, ok := metadataForDir(dir, metadata); ok {
		return meta.Layer, true
	}
	switch {
	case dir == ".":
		return 6, true
	case dir == "site":
		return 0, true
	case dir == "config", dir == "i18n", dir == "icons", dir == "permissions", dir == "support":
		return 0, true
	case dir == "schemas", dir == "data":
		return 1, true
	case dir == "forms", dir == "tables", dir == "actions", dir == "notifications", dir == "widgets", dir == "media", dir == "auth":
		return 2, true
	case dir == "mcp":
		return 3, true
	case dir == "panel", dir == "testkit":
		return 4, true
	case strings.HasPrefix(dir, "modules/"):
		return 5, true
	case dir == "agents/skills":
		return 0, true
	case strings.HasPrefix(dir, "internal/") || strings.Contains(dir, "/internal/"):
		return 6, true
	default:
		return 0, false
	}
}

// metadataForDir returns the nearest catalog owner for a Go package directory.
// Nested Go packages inherit their owner's layer and declared dependencies.
func metadataForDir(dir string, metadata map[string]packageMetadata) (packageMetadata, string, bool) {
	for candidate := dir; ; {
		if meta, ok := metadata[candidate]; ok {
			return meta, candidate, true
		}
		if candidate == "." || candidate == "" {
			break
		}
		parent := filepath.ToSlash(filepath.Dir(candidate))
		if parent == candidate || parent == "." {
			break
		}
		candidate = parent
	}
	return packageMetadata{}, "", false
}

func allowedSameLayerEdge(from, to string, declared []string, importPath string) bool {
	if (from == "tables" && to == "forms") || (from == "actions" && to == "forms") || (from == "media" && to == "forms") || (from == "auth" && to == "forms") {
		return true
	}
	return allowedModuleDependency(declared, to, importPath)
}

func allowedModuleDependency(declared []string, id, importPath string) bool {
	for _, dep := range declared {
		if dep == id || dep == importPath || strings.HasSuffix(importPath, "/modules/"+dep) {
			return true
		}
	}
	return false
}

func hasNamedFile(files []string, name string) bool {
	for _, file := range files {
		if file == name {
			return true
		}
	}
	return false
}

func excludedDir(name string) bool {
	switch name {
	case ".git", "vendor", "node_modules", "icons", "dist", "build":
		return true
	default:
		return false
	}
}

func isCatchAll(name string) bool {
	switch strings.ToLower(name) {
	case "utils", "helpers", "misc", "common":
		return true
	default:
		return false
	}
}
