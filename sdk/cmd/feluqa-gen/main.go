package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/format"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

const metadataFile = "package.json"

type manifest struct {
	Feluqa map[string]json.RawMessage `json:"feluqa"`
}

type moduleRecord struct {
	Path  string
	Dir   string
	Main  bool
	GoMod string
}

type goModJSON struct {
	Module  struct{ Path string }
	Require []struct {
		Path     string
		Indirect bool
	}
}

type extension struct {
	id, importPath string
}

func main() {
	dir := flag.String("dir", ".", "application module directory")
	output := flag.String("output", "zz_feluqa_extensions_gen.go", "generated Go file")
	check := flag.Bool("check", false, "fail if generated output is missing or stale")
	flag.Parse()
	if err := generateMode(*dir, *output, *check); err != nil {
		fmt.Fprintln(os.Stderr, "feluqa-gen:", err)
		os.Exit(1)
	}
}

func generate(dir, output string) error {
	return generateMode(dir, output, false)
}

func generateMode(dir, output string, check bool) error {
	root, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	pkgName, err := command(root, "go", "list", "-buildvcs=false", "-mod=readonly", "-f={{.Name}}", ".")
	if err != nil {
		return fmt.Errorf("read host package name: %w", err)
	}
	pkgName = strings.TrimSpace(pkgName)
	if pkgName == "" {
		return errors.New("host directory has no Go package")
	}
	appManifest, err := readManifest(filepath.Join(root, metadataFile))
	if err != nil {
		return err
	}
	selected, err := selections(appManifest)
	if err != nil {
		return err
	}
	extensions, err := resolveExtensions(root, selected)
	if err != nil {
		return err
	}
	source, err := render(pkgName, extensions)
	if err != nil {
		return err
	}
	path := output
	if !filepath.IsAbs(path) {
		path = filepath.Join(root, path)
	}
	if filepath.Ext(path) != ".go" {
		return fmt.Errorf("output must be a .go file: %s", path)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if old, err := os.ReadFile(path); err == nil {
		if bytes.Equal(old, source) {
			return nil
		}
		if check {
			return fmt.Errorf("generated file %s is stale; run go generate", path)
		}
	} else if check && !errors.Is(err, os.ErrNotExist) {
		return err
	} else if check {
		return fmt.Errorf("generated file %s is missing; run go generate", path)
	}
	return os.WriteFile(path, source, 0o644)
}

func command(dir, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, strings.TrimSpace(output.String()))
	}
	return output.String(), nil
}

func readManifest(path string) (manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return manifest{}, fmt.Errorf("read %s: %w", path, err)
	}
	var result manifest
	if err := json.Unmarshal(data, &result); err != nil {
		return manifest{}, fmt.Errorf("parse %s: %w", path, err)
	}
	if result.Feluqa == nil {
		return manifest{}, fmt.Errorf("%s has no nested feluqa object", path)
	}
	return result, nil
}

func selections(app manifest) (map[string]map[string]bool, error) {
	selected := make(map[string]map[string]bool)
	for namespace, raw := range app.Feluqa {
		trimmed := bytes.TrimSpace(raw)
		var values []json.RawMessage
		if len(trimmed) == 0 || trimmed[0] != '[' {
			// Catalog metadata values are objects/scalars, while extension
			// selections are arrays of IDs.
			continue
		}
		if err := json.Unmarshal(raw, &values); err != nil {
			return nil, fmt.Errorf("parse feluqa.%s selection: %w", namespace, err)
		}
		ids := make([]string, 0, len(values))
		for _, value := range values {
			var id string
			if err := json.Unmarshal(value, &id); err != nil {
				return nil, fmt.Errorf("feluqa.%s entries must be extension IDs: %w", namespace, err)
			}
			ids = append(ids, id)
		}
		if len(ids) == 0 {
			continue
		}
		set := make(map[string]bool, len(ids))
		for _, id := range ids {
			if strings.TrimSpace(id) == "" {
				return nil, fmt.Errorf("feluqa.%s contains an empty extension ID", namespace)
			}
			if set[id] {
				return nil, fmt.Errorf("duplicate extension %q in feluqa.%s", id, namespace)
			}
			set[id] = true
		}
		selected[namespace] = set
	}
	return selected, nil
}

func resolveExtensions(root string, selected map[string]map[string]bool) ([]extension, error) {
	if len(selected) == 0 {
		return nil, nil
	}
	modOutput, err := command(root, "go", "mod", "edit", "-json")
	if err != nil {
		return nil, fmt.Errorf("read direct Go dependencies: %w", err)
	}
	var mod goModJSON
	if err := json.Unmarshal([]byte(modOutput), &mod); err != nil {
		return nil, fmt.Errorf("parse go.mod: %w", err)
	}
	direct := make(map[string]bool)
	for _, requirement := range mod.Require {
		if !requirement.Indirect {
			direct[requirement.Path] = true
		}
	}
	listOutput, err := command(root, "go", "list", "-buildvcs=false", "-mod=readonly", "-m", "-json", "all")
	if err != nil {
		return nil, fmt.Errorf("resolve direct Go modules: %w", err)
	}
	decoder := json.NewDecoder(strings.NewReader(listOutput))
	modules := make(map[string]moduleRecord)
	for {
		var module moduleRecord
		if err := decoder.Decode(&module); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, fmt.Errorf("decode go list module output: %w", err)
		}
		modules[module.Path] = module
	}

	modulePaths := make([]string, 0, len(direct))
	for modulePath := range direct {
		modulePaths = append(modulePaths, modulePath)
	}
	sort.Strings(modulePaths)
	resolved := make(map[string]extension)
	satisfied := make(map[string]map[string]bool)
	for _, modulePath := range modulePaths {
		module, ok := modules[modulePath]
		if !ok || module.Main || module.Dir == "" {
			continue
		}
		metadataPath := filepath.Join(module.Dir, metadataFile)
		moduleManifest, err := readManifest(metadataPath)
		if err != nil {
			// Ordinary Go dependencies need no Feluqa manifest.
			continue
		}
		var id string
		if err := json.Unmarshal(moduleManifest.Feluqa["id"], &id); err != nil || id == "" {
			continue
		}
		var provides []string
		_ = json.Unmarshal(moduleManifest.Feluqa["provides"], &provides)
		if len(provides) == 0 {
			continue
		}
		providesSelected := false
		for _, namespace := range provides {
			if selected[namespace][id] {
				providesSelected = true
			}
		}
		if !providesSelected {
			continue
		}
		goModPath := filepath.Join(module.Dir, "go.mod")
		goModOutput, err := command(module.Dir, "go", "mod", "edit", "-json")
		if err != nil {
			return nil, fmt.Errorf("read extension module %s: %w", modulePath, err)
		}
		var extensionMod goModJSON
		if err := json.Unmarshal([]byte(goModOutput), &extensionMod); err != nil {
			return nil, fmt.Errorf("parse %s: %w", goModPath, err)
		}
		importPath := extensionMod.Module.Path
		if importPath == "" {
			return nil, fmt.Errorf("extension %q has no module path in %s", id, goModPath)
		}
		if prior, exists := resolved[id]; exists {
			return nil, fmt.Errorf("duplicate Feluqa extension ID %q in %s and %s", id, prior.importPath, importPath)
		}
		resolved[id] = extension{id: id, importPath: importPath}
		for _, namespace := range provides {
			if selected[namespace][id] {
				if satisfied[namespace] == nil {
					satisfied[namespace] = make(map[string]bool)
				}
				satisfied[namespace][id] = true
			}
		}
	}
	for namespace, ids := range selected {
		for id := range ids {
			if !satisfied[namespace][id] {
				return nil, fmt.Errorf("feluqa.%s selects %q, but no direct Go module provides that ID", namespace, id)
			}
		}
	}
	result := make([]extension, 0, len(resolved))
	for _, extension := range resolved {
		result = append(result, extension)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].id < result[j].id })
	return result, nil
}

func render(packageName string, extensions []extension) ([]byte, error) {
	var source strings.Builder
	source.WriteString("// Code generated by feluqa-gen; DO NOT EDIT.\n\npackage ")
	source.WriteString(packageName)
	source.WriteString("\n")
	if len(extensions) > 0 {
		source.WriteString("\nimport (\n\t\"go.feluqa.numerimondes.com/sdk\"\n")
		for i, extension := range extensions {
			fmt.Fprintf(&source, "\tfeluqaext%d %q\n", i, extension.importPath)
		}
		source.WriteString(")\n\nfunc init() {\n")
		for i, extension := range extensions {
			fmt.Fprintf(&source, "\tif err := sdk.Register(feluqaext%d.New()); err != nil { panic(err) } // %s\n", i, extension.id)
		}
		source.WriteString("}\n")
	}
	return format.Source([]byte(source.String()))
}
