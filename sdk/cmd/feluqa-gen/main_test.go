package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderIsDeterministicAndUsesExplicitImports(t *testing.T) {
	extensions := []extension{{id: "billing", importPath: "example.test/billing"}}
	first, err := render("main", extensions)
	if err != nil {
		t.Fatal(err)
	}
	second, err := render("main", extensions)
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Fatal("render output is not deterministic")
	}
	for _, want := range []string{"package main", `"example.test/billing"`, "feluqaext0.New()", "sdk.Register"} {
		if !strings.Contains(string(first), want) {
			t.Errorf("generated source does not contain %q:\n%s", want, first)
		}
	}
}

func TestGenerateFindsSelectedDirectModuleAndUsesModulePath(t *testing.T) {
	root := t.TempDir()
	extensionDir := filepath.Join(root, "billing-module")
	write := func(path, contents string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(root, "go.mod"), "module example.test/host\n\ngo 1.27\n\nrequire example.test/billing v0.0.0\n\nreplace example.test/billing => ./billing-module\n")
	write(filepath.Join(root, "main.go"), "package main\nfunc main() {}\n")
	write(filepath.Join(root, "package.json"), `{"feluqa":{"id":"host","crm":["billing"]}}`)
	write(filepath.Join(extensionDir, "go.mod"), "module example.test/billing\n\ngo 1.27\n")
	write(filepath.Join(extensionDir, "package.json"), `{"feluqa":{"id":"billing","provides":["crm"]}}`)
	write(filepath.Join(extensionDir, "billing.go"), "package billing\n")
	output := filepath.Join(root, "zz_feluqa_extensions_gen.go")
	if err := generate(root, output); err != nil {
		t.Fatal(err)
	}
	generated, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"example.test/billing"`, "feluqaext0.New()", "sdk.Register"} {
		if !strings.Contains(string(generated), want) {
			t.Errorf("generated source does not contain %q:\n%s", want, generated)
		}
	}
	if err := generate(root, output); err != nil {
		t.Fatalf("repeat generation failed: %v", err)
	}
	again, _ := os.ReadFile(output)
	if string(generated) != string(again) {
		t.Fatal("repeat generation changed output")
	}
	if err := generateMode(root, output, true); err != nil {
		t.Fatalf("check mode rejected current output: %v", err)
	}
	if err := os.WriteFile(output, []byte("package main\n// stale\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := generateMode(root, output, true); err == nil || !strings.Contains(err.Error(), "is stale") {
		t.Fatalf("check mode error = %v, want stale output", err)
	}
}

func TestSelectionsRejectDuplicateAndEmptyIDs(t *testing.T) {
	app := manifest{Feluqa: map[string]json.RawMessage{"crm": json.RawMessage(`["billing","billing"]`)}}
	if _, err := selections(app); err == nil {
		t.Fatal("duplicate selected IDs were accepted")
	}
	app.Feluqa["crm"] = json.RawMessage(`[""]`)
	if _, err := selections(app); err == nil {
		t.Fatal("empty selected ID was accepted")
	}
}

func TestGenerateRejectsSelectedExtensionMissingFromDirectModules(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.test/host\n\ngo 1.27\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "main.go"), []byte("package main\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "package.json"), []byte(`{"feluqa":{"crm":["missing"]}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := generate(root, "zz_feluqa_extensions_gen.go"); err == nil || !strings.Contains(err.Error(), "no direct Go module") {
		t.Fatalf("generate error = %v, want missing direct module", err)
	}
}

func TestGenerateRejectsDuplicateExtensionIDs(t *testing.T) {
	root := t.TempDir()
	write := func(path, contents string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(root, "go.mod"), "module example.test/host\n\ngo 1.27\n\nrequire (\n example.test/billing-one v0.0.0\n example.test/billing-two v0.0.0\n)\n\nreplace example.test/billing-one => ./one\nreplace example.test/billing-two => ./two\n")
	write(filepath.Join(root, "main.go"), "package main\nfunc main() {}\n")
	write(filepath.Join(root, "package.json"), `{"feluqa":{"crm":["billing"]}}`)
	for _, dir := range []string{"one", "two"} {
		write(filepath.Join(root, dir, "go.mod"), "module example.test/"+dir+"\n\ngo 1.27\n")
		write(filepath.Join(root, dir, "package.json"), `{"feluqa":{"id":"billing","provides":["crm"]}}`)
	}
	if err := generate(root, "zz_feluqa_extensions_gen.go"); err == nil || !strings.Contains(err.Error(), "duplicate Feluqa extension ID") {
		t.Fatalf("generate error = %v, want duplicate extension ID", err)
	}
}
