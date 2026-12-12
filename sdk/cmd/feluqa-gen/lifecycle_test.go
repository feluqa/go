package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestGeneratedExtensionRunsThroughHost exercises discovery, generated imports,
// static registration, and Feluqa's package lifecycle with an isolated fixture module.
func TestGeneratedExtensionRunsThroughHost(t *testing.T) {
	repo, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	extensionRoot := filepath.Join(root, "extensions", "billing")
	if err := os.MkdirAll(extensionRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(dir, name, contents string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(contents), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(root, "go.mod", `module example.test/host

go 1.27.5

require (
    feluqa.com v0.4.0
    example.com/feluqa/billing v0.0.0
)

replace feluqa.com => `+repo+`
replace example.com/feluqa/billing => `+extensionRoot+"\n")
	write(root, "package.json", `{"feluqa":{"crm":["billing"]}}`)
	write(root, "main.go", `package main

import "feluqa.com"

func main() { feluqa.Run(feluqa.Options{}) }
`)
	write(extensionRoot, "go.mod", `module example.com/feluqa/billing

go 1.27.5

require feluqa.com v0.4.0

replace feluqa.com => `+repo+"\n")
	write(extensionRoot, "package.json", `{"feluqa":{"id":"billing","provides":["crm"]}}`)
	write(extensionRoot, "extension.go", `package billing

import (
    "context"
    "feluqa.com"
    "feluqa.com/console"
    "feluqa.com/sdk"
)

type extension struct{}
func New() sdk.Extension { return extension{} }
func (extension) ID() string { return "billing" }
func (extension) Register(app *feluqa.Registrar) error {
    app.Commands(statusCommand{})
    return nil
}
type statusCommand struct{}
func (statusCommand) Name() string { return "billing:status" }
func (statusCommand) Description() string { return "Check extension registration." }
func (statusCommand) Run(_ context.Context, out *console.Console) error {
    out.Success("Billing extension is registered.")
    return nil
}
`)

	sum, err := os.ReadFile(filepath.Join(repo, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.sum"), sum, 0o644); err != nil {
		t.Fatal(err)
	}
	prepare := exec.Command("go", "list", "-mod=mod", "-deps", ".")
	prepare.Dir = root
	prepare.Env = append(os.Environ(), "GOWORK=off")
	if output, err := prepare.CombinedOutput(); err != nil {
		t.Fatalf("prepare fixture module: %v\n%s", err, output)
	}
	if err := generate(root, "zz_feluqa_extensions_gen.go"); err != nil {
		t.Fatal(err)
	}
	if err := generateMode(root, "zz_feluqa_extensions_gen.go", true); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "run", "-mod=mod", ".", "billing:status")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GOWORK=off")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("host command failed: %v\n%s", err, output)
	}
	if !strings.Contains(string(output), "Billing extension is registered.") {
		t.Fatalf("extension command output missing: %s", output)
	}
}
