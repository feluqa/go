package feluqa

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"go.laravel.com/console"
)

type frontendBuildCommand struct{ sources []FrontendSource }

func (*frontendBuildCommand) Name() string { return "frontend:build" }
func (*frontendBuildCommand) Description() string {
	return "Build frontend sources contributed by Feluqa packages"
}

func (command *frontendBuildCommand) Run(ctx context.Context, c *console.Console) error {
	feluqaDir, err := moduleDirectory(ctx, "go.feluqa.numerimondes.com")
	if err != nil {
		return err
	}
	script := filepath.Join(feluqaDir, "frontend", "build.mjs")

	for _, source := range command.sources {
		packageDir, err := packageDirectory(ctx, source.Package)
		if err != nil {
			return err
		}
		c.Infof("Building %s frontend from %s", source.Framework, source.Package)
		build := exec.CommandContext(ctx, "node", script, packageDir, source.Framework, source.Entry)
		build.Stdout = c.Stdout()
		build.Stderr = c.Stderr()
		if err := build.Run(); err != nil {
			return fmt.Errorf("build frontend package %q: %w", source.Package, err)
		}
	}
	return nil
}

func moduleDirectory(ctx context.Context, module string) (string, error) {
	lookup := exec.CommandContext(ctx, "go", "list", "-mod=readonly", "-m", "-f", "{{.Dir}}", module)
	output, err := lookup.Output()
	if err != nil {
		return "", fmt.Errorf("resolve Go module %q: %w", module, err)
	}
	dir := strings.TrimSpace(string(output))
	if dir == "" {
		return "", fmt.Errorf("resolve Go module %q: go list returned no directory", module)
	}
	return dir, nil
}

func packageDirectory(ctx context.Context, importPath string) (string, error) {
	lookup := exec.CommandContext(ctx, "go", "list", "-mod=readonly", "-f", "{{.Dir}}", importPath)
	output, err := lookup.Output()
	if err != nil {
		return "", fmt.Errorf("resolve frontend Go package %q: %w", importPath, err)
	}
	dir := strings.TrimSpace(string(output))
	if dir == "" {
		return "", fmt.Errorf("resolve frontend Go package %q: go list returned no directory", importPath)
	}
	return dir, nil
}
