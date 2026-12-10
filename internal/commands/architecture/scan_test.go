package architecture

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestScanFindsDependencyAndAPIUsageFromCurrentSource(t *testing.T) {
	root := t.TempDir()
	write := func(name, source string) {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.test/fixture\n\ngo 1.27\n\nrequire example.test/unused v0.0.0\nreplace example.test/unused => ./unused\n")
	write("unused/go.mod", "module example.test/unused\n\ngo 1.27\n")
	write("unused/unused.go", "package unused\n\nfunc Value() string { return \"unused\" }\n")
	write("lib/lib.go", "package lib\n\ntype Box struct { Value string }\nfunc (Box) Read() string { return \"\" }\nfunc Used() {}\nfunc Candidate() {}\n")
	write("main.go", "package fixture\n\nimport \"example.test/fixture/lib\"\n\nfunc use() { lib.Used(); var b lib.Box; _ = b.Read(); _ = b.Value; _ = lib.Box{Value: \"x\"} }\n")

	report, err := Scan(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if report.Module != "example.test/fixture" {
		t.Fatalf("module = %q", report.Module)
	}
	if len(report.Packages) != 2 {
		t.Fatalf("packages = %d, want 2", len(report.Packages))
	}
	if len(report.APICandidates) != 1 || report.APICandidates[0].Name != "Candidate" {
		t.Fatalf("API candidates = %#v, want only Candidate", report.APICandidates)
	}
	var lib Package
	for _, p := range report.Packages {
		if p.ImportPath == "example.test/fixture/lib" {
			lib = p
		}
	}
	if lib.Inbound != 1 || lib.Exported != 5 || lib.UnreferencedAPI != 1 {
		t.Fatalf("lib report = %#v", lib)
	}
	if len(report.DependencyCandidates) != 1 || report.DependencyCandidates[0] != "example.test/unused" {
		t.Fatalf("dependency candidates = %#v, want example.test/unused", report.DependencyCandidates)
	}
}
