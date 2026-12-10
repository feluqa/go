package manifest

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestBuildWritesSeparatePackageAndArchitectureManifests(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if err := Build(context.Background(), Options{Root: root, OutputDir: out, Output: io.Discard}); err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		SchemaVersion int              `json:"schemaVersion"`
		Packages      []map[string]any `json:"packages"`
		Architecture  json.RawMessage  `json:"architecture"`
	}
	data, err := os.ReadFile(filepath.Join(out, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.SchemaVersion != 1 || len(manifest.Packages) == 0 {
		t.Fatalf("manifest summary: schema=%d packages=%d", manifest.SchemaVersion, len(manifest.Packages))
	}
	if len(manifest.Architecture) != 0 {
		t.Fatal("architecture scan should be a separate sidecar, not part of the package manifest")
	}
	var scan struct {
		Packages []map[string]any `json:"packages"`
	}
	scanData, err := os.ReadFile(filepath.Join(out, "architecture.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(scanData, &scan); err != nil {
		t.Fatal(err)
	}
	if len(scan.Packages) == 0 {
		t.Fatal("architecture scan is empty")
	}
	if _, err := os.Stat(filepath.Join(out, "timeline.json")); err != nil {
		t.Fatal(err)
	}
}
