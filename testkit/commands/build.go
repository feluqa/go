package commands

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	frontendchecks "go.feluqa.numerimondes.com/frontend/commands"
	"go.laravel.com"
	"go.laravel.com/console"
)

// Provider registers the Feluqa build validation command with Laravel.
func Provider() laravel.Package { return buildProvider{} }

type buildProvider struct{}

func (buildProvider) Register(app *laravel.Registrar) error {
	app.Commands(Build{})
	return nil
}

// Build validates frontend supply-chain status and builds the Go application.
type Build struct{}

func (Build) Name() string { return "feluqa:build" }
func (Build) Description() string {
	return "Validate frontend dependencies and build the Go application."
}

func (Build) Run(ctx context.Context, c *console.Console) error {
	strict := os.Getenv("FELUQA_STRICT_RELEASE") == "1"
	root, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get application directory: %w", err)
	}
	result, err := frontendchecks.Check(ctx, strict, root)
	if err != nil {
		return err
	}
	c.Infof("npm audit: %s; signatures: %s; lifecycle scripts: %d; unknown maintainer records: %d", result.Audit.Status, result.Signatures.Status, len(result.InstallScripts), len(result.Maintainers.Unknown))
	if result.Audit.Status != "clear" || result.Signatures.Status != "checked" {
		c.Warnf("frontend security metadata is incomplete (audit=%s, signatures=%s)", result.Audit.Status, result.Signatures.Status)
	}
	if _, err := os.Stat(filepath.Join(root, "package.json")); err == nil {
		if err := run(ctx, root, c, "npm", "run", "build", "--if-present"); err != nil {
			return err
		}
	}
	return run(ctx, root, c, "go", "build", "./...")
}

func run(ctx context.Context, root string, c *console.Console, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = filepath.Clean(root)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %v failed: %w\n%s", name, args, err, output)
	}
	c.Successf("%s completed.", name)
	return nil
}
