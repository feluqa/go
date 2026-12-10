package architecture

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"go/ast"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// Report is a deterministic snapshot of package and dependency structure.
type Report struct {
	Module                 string         `json:"module"`
	Packages               []Package      `json:"packages"`
	Requirements           []Requirement  `json:"requirements"`
	APICandidates          []APICandidate `json:"apiCandidates"`
	DependencyCandidates   []string       `json:"dependencyCandidates"`
	InterpretationBoundary string         `json:"interpretationBoundary"`
}

// Package describes direct imports, coupling, source size, and declared API.
type Package struct {
	ImportPath      string   `json:"importPath"`
	Name            string   `json:"name"`
	SourceFiles     int      `json:"sourceFiles"`
	SourceLines     int      `json:"sourceLines"`
	Inbound         int      `json:"inbound"`
	TestInbound     int      `json:"testInbound"`
	Production      []string `json:"productionImports"`
	InternalImports []string `json:"internalImports"`
	ExternalImports []string `json:"externalImports"`
	TestOnly        []string `json:"testOnlyImports"`
	Exported        int      `json:"exportedAPIItems"`
	UnreferencedAPI int      `json:"unreferencedAPICandidates"`
}

// Requirement reports how direct go.mod requirements are used in source.
type Requirement struct {
	Path             string   `json:"path"`
	Version          string   `json:"version"`
	Direct           bool     `json:"direct"`
	ImportedPackages int      `json:"importedPackages"`
	Importers        []string `json:"importers"`
}

// APICandidate is an exported declaration not referenced by another package
// in this module. It may still be part of the intended external API.
type APICandidate struct {
	Package string `json:"package"`
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	File    string `json:"file"`
}

type listedPackage struct {
	Dir          string
	ImportPath   string
	Name         string
	Imports      []string
	TestImports  []string
	XTestImports []string
	GoFiles      []string
	CgoFiles     []string
	TestGoFiles  []string
	XTestGoFiles []string
	Module       *struct{ Path string }
}

type listedModule struct {
	Path     string
	Version  string
	Main     bool
	Indirect bool
}

type apiKey struct {
	path string
	name string
}

type fileInfo struct {
	path    string
	owner   string
	imports map[string]string
	ast     *ast.File
}

// Scan inspects all packages currently selected by `go list ./...` at root.
func Scan(ctx context.Context, root string) (Report, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return Report{}, err
	}
	module, err := run(ctx, root, "go", "list", "-m")
	if err != nil {
		return Report{}, err
	}
	module = strings.TrimSpace(module)
	packageJSON, err := run(ctx, root, "go", "list", "-json", "./...")
	if err != nil {
		return Report{}, err
	}
	packages, err := decodePackages(strings.NewReader(packageJSON))
	if err != nil {
		return Report{}, err
	}
	depsJSON, err := run(ctx, root, "go", "list", "-deps", "-test", "-json", "./...")
	if err != nil {
		return Report{}, err
	}
	depPackages, err := decodePackages(strings.NewReader(depsJSON))
	if err != nil {
		return Report{}, err
	}
	moduleJSON, err := run(ctx, root, "go", "list", "-m", "-json", "all")
	if err != nil {
		return Report{}, err
	}
	modules, err := decodeModules(strings.NewReader(moduleJSON))
	if err != nil {
		return Report{}, err
	}

	moduleByPackage := map[string]string{}
	for _, p := range depPackages {
		if strings.HasPrefix(p.ImportPath, module+"/") {
			continue
		}
		if path, ok := packageModulePath(p); ok {
			moduleByPackage[p.ImportPath] = path
		}
	}
	byPath := map[string]listedPackage{}
	for _, p := range packages {
		byPath[p.ImportPath] = p
	}
	apiRefs, apis, packageFiles, err := inspectSources(module, packages, byPath)
	if err != nil {
		return Report{}, err
	}

	report := Report{
		Packages:               []Package{},
		Requirements:           []Requirement{},
		APICandidates:          []APICandidate{},
		DependencyCandidates:   []string{},
		Module:                 module,
		InterpretationBoundary: "Imports and top-level package references are resolved from the current go list selection. Exported method/field references are matched by member name because the scan does not type-check selectors; reflection, dot imports, generated consumers, non-default build tags, and downstream applications may change results. Unreferenced declarations and direct requirements are review candidates, never automatic removals.",
	}
	inbound := map[string]int{}
	testInbound := map[string]int{}
	usedModules := map[string]map[string]bool{}
	importedPackages := map[string]map[string]bool{}
	for _, p := range packages {
		prod := unique(p.Imports)
		internal, external := partitionImports(prod, module)
		tests := difference(unique(append(append([]string{}, p.TestImports...), p.XTestImports...)), prod)
		for _, imported := range prod {
			if strings.HasPrefix(imported, module+"/") {
				inbound[imported]++
			}
			trackModuleUse(depModulePath(moduleByPackage, imported), imported, p.ImportPath, usedModules, importedPackages)
		}
		for _, imported := range tests {
			if imported == module || strings.HasPrefix(imported, module+"/") {
				testInbound[imported]++
			}
			trackModuleUse(depModulePath(moduleByPackage, imported), imported, p.ImportPath, usedModules, importedPackages)
		}
		pkgReport := Package{
			ImportPath: p.ImportPath, Name: p.Name,
			Production: prod, InternalImports: internal, ExternalImports: external, TestOnly: tests, Inbound: inbound[p.ImportPath],
			TestInbound: testInbound[p.ImportPath],
			SourceFiles: len(packageFiles[p.ImportPath]),
		}
		for _, path := range packageFiles[p.ImportPath] {
			if content, readErr := os.ReadFile(path); readErr == nil {
				pkgReport.SourceLines += bytes.Count(content, []byte{'\n'}) + 1
			}
		}
		for key, api := range apis {
			if key.path == p.ImportPath {
				pkgReport.Exported++
				if apiRefs[key] == 0 {
					pkgReport.UnreferencedAPI++
					rel, _ := filepath.Rel(root, api.File)
					report.APICandidates = append(report.APICandidates, APICandidate{Package: key.path, Name: key.name, Kind: api.Kind, File: filepath.ToSlash(rel)})
				}
			}
		}
		report.Packages = append(report.Packages, pkgReport)
	}

	for _, m := range modules {
		if m.Main {
			continue
		}
		importers := keys(usedModules[m.Path])
		report.Requirements = append(report.Requirements, Requirement{
			Path: m.Path, Version: m.Version, Direct: !m.Indirect,
			ImportedPackages: len(importedPackages[m.Path]), Importers: importers,
		})
		if !m.Indirect && len(importers) == 0 {
			report.DependencyCandidates = append(report.DependencyCandidates, m.Path)
		}
	}
	for i := range report.Packages {
		report.Packages[i].Inbound = inbound[report.Packages[i].ImportPath]
		report.Packages[i].TestInbound = testInbound[report.Packages[i].ImportPath]
	}
	sort.Slice(report.Packages, func(i, j int) bool { return report.Packages[i].ImportPath < report.Packages[j].ImportPath })
	sort.Slice(report.APICandidates, func(i, j int) bool {
		a, b := report.APICandidates[i], report.APICandidates[j]
		if a.Package != b.Package {
			return a.Package < b.Package
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.Kind < b.Kind
	})
	sort.Slice(report.Requirements, func(i, j int) bool { return report.Requirements[i].Path < report.Requirements[j].Path })
	sort.Strings(report.DependencyCandidates)
	return report, nil
}

func run(ctx context.Context, root, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = root
	goFlags := os.Getenv("GOFLAGS")
	if goFlags == "" {
		goFlags = "-mod=mod"
	}
	cmd.Env = overrideEnv(os.Environ(), map[string]string{"GOWORK": "off", "GOFLAGS": goFlags})
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

func overrideEnv(environment []string, overrides map[string]string) []string {
	out := make([]string, 0, len(environment)+len(overrides))
	for _, entry := range environment {
		key, _, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		if _, replaced := overrides[key]; !replaced {
			out = append(out, entry)
		}
	}
	for key, value := range overrides {
		out = append(out, key+"="+value)
	}
	return out
}

func trackModuleUse(module, imported, importer string, used, packages map[string]map[string]bool) {
	if module == "" {
		return
	}
	if used[module] == nil {
		used[module] = map[string]bool{}
	}
	if packages[module] == nil {
		packages[module] = map[string]bool{}
	}
	used[module][importer] = true
	packages[module][imported] = true
}

func depModulePath(modules map[string]string, imported string) string { return modules[imported] }

func decodePackages(r io.Reader) ([]listedPackage, error) {
	decoder := json.NewDecoder(r)
	var out []listedPackage
	for {
		var p listedPackage
		if err := decoder.Decode(&p); err == io.EOF {
			return out, nil
		} else if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
}

func decodeModules(r io.Reader) ([]listedModule, error) {
	decoder := json.NewDecoder(r)
	var out []listedModule
	for {
		var m listedModule
		if err := decoder.Decode(&m); err == io.EOF {
			return out, nil
		} else if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
}

func packageModulePath(p listedPackage) (string, bool) {
	if p.Module == nil || p.Module.Path == "" {
		return "", false
	}
	return p.Module.Path, true
}

func unique(values []string) []string {
	seen := map[string]bool{}
	for _, value := range values {
		if value != "" {
			seen[value] = true
		}
	}
	return keys(seen)
}

func partitionImports(values []string, module string) (internal, external []string) {
	for _, value := range values {
		if value == module || strings.HasPrefix(value, module+"/") {
			internal = append(internal, value)
		} else {
			external = append(external, value)
		}
	}
	return internal, external
}

func difference(values, excluded []string) []string {
	remove := map[string]bool{}
	for _, value := range excluded {
		remove[value] = true
	}
	var out []string
	for _, value := range values {
		if !remove[value] {
			out = append(out, value)
		}
	}
	return out
}

func keys(values map[string]bool) []string {
	out := make([]string, 0, len(values))
	for value := range values {
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}
