package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestGeneratedExtensionRunsThroughHost exercises discovery, generated imports,
// static registration, and Feluqa's actual Laravel package lifecycle together.
func TestGeneratedExtensionRunsThroughHost(t *testing.T) {
	repo, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	mod, err := os.ReadFile(filepath.Join(repo, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	mod = []byte(strings.Replace(string(mod), "module go.feluqa.numerimondes.com", "module example.test/host", 1))
	mod = append(mod, []byte("\nrequire (\n go.feluqa.numerimondes.com v0.3.0\n example.com/feluqa/billing v0.0.0\n)\nreplace go.feluqa.numerimondes.com => "+repo+"\nreplace example.com/feluqa/billing => "+filepath.Join(repo, "examples/billing-extension")+"\n")...)
	files := map[string][]byte{
		"go.mod":       mod,
		"package.json": []byte(`{"feluqa":{"crm":["billing"]}}`),
		"main.go":      []byte("package main\nimport (\"go.feluqa.numerimondes.com\"; laravel \"go.laravel.com\")\nfunc main() { feluqa.Run(laravel.Options{}) }\n"),
	}
	sum, err := os.ReadFile(filepath.Join(repo, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	files["go.sum"] = sum
	for name, contents := range files {
		if err := os.WriteFile(filepath.Join(root, name), contents, 0o644); err != nil {
			t.Fatal(err)
		}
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
