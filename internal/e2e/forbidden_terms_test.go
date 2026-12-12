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
	ignoredDirs := map[string]bool{".git": true, ".cache": true, "vendor": true, "node_modules": true, "icons": true, "releases": true, "dist": true, "build": true}
	var violations []string
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		// The prompt copy is task input, and the generated timeline necessarily
		// preserves the exact wording of historical release notes.
		if rel == "REFACTOR.md" || rel == "RULES.md" || rel == "NEXT_PROMPT.en.md" || rel == filepath.Join(".feluqa", "timeline.json") || rel == filepath.Join(".feluqa", "architecture.json") || rel == filepath.Join("internal", "e2e", "forbidden_terms_test.go") || rel == filepath.Join("internal", "e2e", "architecture_test.go") {
			return nil
		}
		if entry.IsDir() {
			if ignoredDirs[entry.Name()] || rel == "panel/dist" || rel == "RESTRUCTURE_LOG.md" {
				return filepath.SkipDir
			}
			return nil
		}
		if rel == "LICENSE" || rel == "THIRD_PARTY_NOTICES.md" || rel == "RESTRUCTURE_LOG.md" || strings.HasPrefix(filepath.Base(rel), "npm-report.") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		content := strings.ToLower(string(data))
		for _, term := range terms {
			if strings.Contains(content, strings.ToLower(term)) {
				if rel == filepath.Join("frontend", "scripts", "wire-schema.mjs") && term == join("al", "ias") {
					continue // TypeScript's AST names this node a type alias.
				}
				if (rel == filepath.Join("platform", "linux.go") || rel == filepath.Join("platform", "machine.go")) && term == join("leg", "acy") {
					continue // BIOS mode is reported with a standard firmware term.
				}
				if rel == filepath.Join("platform", "collect_windows.go") && (term == join("com", "pat") || term == join("com", "patibility")) {
					continue // The Windows API names its compatibility structures.
				}
				if (rel == filepath.Join("console", "console.go") || rel == filepath.Join("console", "doc.go")) && term == join("al", "ias") {
					continue // The console package exposes Laravel console types under the Feluqa API.
				}
				// Laravel for Go owns this signed-URL API name; changing it would
				// require wrapping a third-party contract.
				if rel == filepath.Join("panel", "internal", "delivery", "server_uploads.go") && term == join("tem", "porary") {
					continue
				}
				if rel == filepath.Join("frontend", "src", "ui", "primitives", "sheet.tsx") && term == join("o", "ld", " ") {
					continue // The required UI weight utility "font-semibold" contains this substring.
				}
				if (rel == filepath.Join("agents", "skills", "feluqa-panel", "SKILL.md") || rel == filepath.Join("agents", "skills", "feluqa-panel", "scripts", "scaffold-resource.sh")) && term == join("panels", "/") {
					continue // This skill scaffolds application packages under the current plural panels/ convention.
				}
				if term == join("pre", "vious") && (rel == filepath.Join("frontend", "src", "ui", "composites", "data-table", "pagination.tsx") || rel == filepath.Join("frontend", "src", "ui", "primitives", "calendar.tsx") || rel == filepath.Join("forms", "frontend", "features", "dates", "calendar.tsx")) {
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
