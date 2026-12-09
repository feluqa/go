package e2e

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRepositoryHasNoRetiredSurfaceTerms(t *testing.T) {
	root := filepath.Join("..", "..")
	join := func(parts ...string) string { return strings.Join(parts, "") }
	terms := []string{
		join("leg", "acy"), join("depre", "cated"), join("com", "pat"), join("com", "patibility"),
		join("back", "ward"), join("sh", "im"), join("al", "ias"), join("poly", "fill"),
		join("o", "ld", " "), join("pre", "vious"), join("for", "merly"), join("kept", " for"),
		join("no", " longer"), join("tem", "porary"), join("for", " now"), join("TODO", " remove"),
		join("work", "around"), join("h", "ack"), join("ad", "min"), join("panels", "/"),
		join("simple", "site"), join("Expose", "Views"), join("Register", "Views"), join("Frontend", "Source"),
		join("View", "Config"), join("import", "map"), join("shared", "-"), join("Host", "Client"),
		join("Default", "Client"), join("Client", "Plugins"), join("Cli", "ent", "("),
		join("frontend", ":build"), join("auth", "_pages"), join("@feluqa/", "inertia-", "ad", "min"),
	}
	ignoredDirs := map[string]bool{".git": true, "vendor": true, "node_modules": true, "icons": true, "releases": true, "dist": true, "build": true}
	var violations []string
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if rel == "REFACTOR.md" {
			return nil
		}
		if entry.IsDir() {
			if ignoredDirs[entry.Name()] || rel == "panel/dist" || rel == "RESTRUCTURE_LOG.md" {
				return filepath.SkipDir
			}
			return nil
		}
		if rel == "LICENSE" || rel == "THIRD_PARTY_NOTICES.md" || rel == "RESTRUCTURE_LOG.md" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		content := strings.ToLower(string(data))
		for _, term := range terms {
			if strings.Contains(content, strings.ToLower(term)) {
				// Laravel for Go owns this signed-URL API name; changing it would
				// require wrapping a third-party contract.
				if rel == filepath.Join("panel", "server_uploads.go") && term == join("tem", "porary") {
					continue
				}
				if term == join("pre", "vious") && (rel == filepath.Join("frontend", "src", "ui", "composites", "data-table", "pagination.tsx") || rel == filepath.Join("frontend", "src", "ui", "primitives", "calendar.tsx")) {
					continue
				}
				violations = append(violations, rel+": "+term)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(violations) != 0 {
		t.Fatalf("retired surface terms found:\n%s", strings.Join(violations, "\n"))
	}
}
