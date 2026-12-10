package manifest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"go.feluqa.numerimondes.com/internal/commands/architecture"
)

// Options configures one deterministic manifest build.
type Options struct {
	Root              string
	OutputDir         string
	WithGraph         bool
	PublishedTimeline string
	Output            io.Writer
}

// Build validates the module metadata and writes its manifests under OutputDir.
func Build(ctx context.Context, options Options) error {
	root, err := filepath.Abs(options.Root)
	if err != nil {
		return err
	}
	if options.OutputDir == "" {
		options.OutputDir = ".feluqa"
	}
	if !filepath.IsAbs(options.OutputDir) {
		options.OutputDir = filepath.Join(root, options.OutputDir)
	}
	out := options.OutputDir
	if err := os.MkdirAll(filepath.Join(out, "timeline-assets"), 0o755); err != nil {
		return err
	}

	module, err := output(ctx, root, "go", "list", "-m")
	if err != nil {
		return err
	}
	module = strings.TrimSpace(module)
	allJSON, err := output(ctx, root, "go", "list", "-json", "./...")
	if err != nil {
		return err
	}
	packages, err := decodeStream[goPackage](strings.NewReader(allJSON))
	if err != nil {
		return fmt.Errorf("decode Go package list: %w", err)
	}
	rootConfig, err := readJSON[frameworkConfig](filepath.Join(root, "feluqa.json"))
	if err != nil {
		return err
	}
	frontend, err := readJSON[map[string]any](filepath.Join(root, "frontend", "package.json"))
	if err != nil {
		return err
	}
	version := rootConfig.Version
	license, _ := frontend["license"].(string)
	if version == "" || license == "" {
		return fmt.Errorf("feluqa.json version and frontend/package.json license are required")
	}
	laravelVersion, err := output(ctx, root, "go", "list", "-m", "-f", "{{.Version}}", rootConfig.LaravelGo.Module)
	if err != nil {
		return fmt.Errorf("Laravel for Go module %q is not in go.mod: %w", rootConfig.LaravelGo.Module, err)
	}
	laravelVersion = strings.TrimSpace(laravelVersion)
	if !strings.HasPrefix(laravelVersion, rootConfig.LaravelGo.Series+".") {
		return fmt.Errorf("go.mod resolves Laravel for Go %s but feluqa.json declares series %s", laravelVersion, rootConfig.LaravelGo.Series)
	}
	if isReleaseVersion(version) {
		if _, err := os.Stat(filepath.Join(root, ".feluqa", "releases", "v"+version)); err != nil {
			return fmt.Errorf(".feluqa/releases/v%s/ is required for a minor/major release", version)
		}
	}
	npmName, _ := frontend["name"].(string)
	npmVersion, _ := frontend["version"].(string)
	if npmName != "@feluqa/frontend" {
		return fmt.Errorf("frontend package must be @feluqa/frontend (got %s)", npmName)
	}
	if npmVersion != version {
		return fmt.Errorf("frontend/package.json is %s but feluqa.json is %s (run make sync)", npmVersion, version)
	}

	metadata, err := packageMetadata(root, version, license)
	if err != nil {
		return err
	}
	catalog, err := packageCatalog(root, packages, metadata)
	if err != nil {
		return err
	}
	dependencies, err := goDependencies(ctx, root)
	if err != nil {
		return err
	}
	var graph any
	if options.WithGraph {
		graphText, err := output(ctx, root, "go", "mod", "graph")
		if err != nil {
			return err
		}
		graph = parseGraph(graphText)
	}
	bundleHash := ""
	if _, err := os.Stat(filepath.Join(root, "panel", "dist")); err == nil {
		bundleHash, err = treeHash(filepath.Join(root, "panel", "dist"), root, true)
		if err != nil {
			return err
		}
	}
	frontendMetadata := map[string]any{}
	for _, key := range []string{"dependencies", "peerDependencies", "peerDependenciesMeta", "devDependencies"} {
		frontendMetadata[key] = frontend[key]
	}
	frontendMetadata["bundleSha256"] = bundleHash
	architectureReport, err := architecture.Scan(ctx, root)
	if err != nil {
		return fmt.Errorf("architecture scan: %w", err)
	}
	commit, err := output(ctx, root, "git", "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	committedAt, err := output(ctx, root, "git", "log", "-1", "--format=%cI")
	if err != nil {
		return err
	}
	dirtyOutput, err := output(ctx, root, "git", "status", "--porcelain")
	if err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(out, "architecture.json"), architectureReport); err != nil {
		return err
	}
	goVersion, err := output(ctx, root, "go", "env", "GOVERSION")
	if err != nil {
		return err
	}
	releases, err := buildTimeline(root, out)
	if err != nil {
		return err
	}
	if options.PublishedTimeline != "" {
		published := options.PublishedTimeline
		if !filepath.IsAbs(published) {
			published = filepath.Join(root, published)
		}
		if err := assertTimelineUnchanged(published, releases); err != nil {
			return err
		}
	}
	if err := writeJSON(filepath.Join(out, "timeline.json"), map[string]any{
		"version": 1, "committedAt": strings.TrimSpace(committedAt), "releases": releases,
	}); err != nil {
		return err
	}
	latest := any(nil)
	if len(releases) > 0 {
		latest = releases[0]["version"]
	}
	manifest := map[string]any{
		"schemaVersion": 1,
		"feluqa":        map[string]any{"module": module, "version": version, "commit": strings.TrimSpace(commit), "committedAt": strings.TrimSpace(committedAt), "dirty": strings.TrimSpace(dirtyOutput) != ""},
		"laravelGo":     map[string]any{"module": rootConfig.LaravelGo.Module, "version": laravelVersion, "series": rootConfig.LaravelGo.Series, "resolvedFrom": "go.mod"},
		"npm":           map[string]any{"name": npmName, "version": npmVersion},
		"toolchain":     map[string]any{"go": strings.TrimSpace(goVersion)},
		"packages":      catalog, "dependencies": dependencies, "dependencyGraph": graph, "frontend": frontendMetadata,
		"timeline": map[string]any{"file": "timeline.json", "count": len(releases), "latest": latest},
	}
	if err := writeJSON(filepath.Join(out, "manifest.json"), manifest); err != nil {
		return err
	}
	writer := options.Output
	if writer == nil {
		writer = os.Stdout
	}
	fmt.Fprintf(writer, "wrote %s/manifest.json, %s/timeline.json, and %s/architecture.json\n", displayPath(root, out), displayPath(root, out), displayPath(root, out))
	return nil
}

type frameworkConfig struct {
	Version   string `json:"version"`
	LaravelGo struct {
		Module string `json:"module"`
		Series string `json:"series"`
	} `json:"laravelGo"`
}
type goPackage struct {
	Dir        string
	ImportPath string
	Name       string
	Doc        string
	Imports    []string
	Module     *struct{ Path string }
}
type ownerMetadata struct {
	Dir         string
	ID          string
	Name        string
	NPMName     string
	Description any
	License     any
	Version     any
	Icon        any
	Status      any
	Layer       any
	Since       any
	DependsOn   []string
	Provides    json.RawMessage
}

func output(ctx context.Context, root, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = root
	cmd.Env = toolEnvironment(os.Environ())
	cmd.Env = toolEnvironment(os.Environ())
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

func isReleaseVersion(version string) bool {
	parts := strings.Split(version, ".")
	if len(parts) != 3 || parts[2] != "0" {
		return false
	}
	for _, part := range parts {
		if part == "" {
			return false
		}
		for _, digit := range part {
			if digit < '0' || digit > '9' {
				return false
			}
		}
	}
	return true
}

func displayPath(root, path string) string {
	if rel, err := filepath.Rel(root, path); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return filepath.ToSlash(rel)
	}
	return path
}

func parseGraph(input string) []map[string]string {
	var graph []map[string]string
	for _, line := range strings.Split(strings.TrimSpace(input), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 {
			graph = append(graph, map[string]string{"from": fields[0], "to": fields[1]})
		}
	}
	return graph
}

func digestBytes(data []byte) string { sum := sha256.Sum256(data); return hex.EncodeToString(sum[:]) }
