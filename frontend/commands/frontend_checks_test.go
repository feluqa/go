//go:build dx

package commands

import (
	"encoding/json"
	"testing"
)

func TestCheckResultPreservesUnknownAndDependencySignals(t *testing.T) {
	report := map[string]any{
		"securityAudit":           map[string]any{"status": "clear", "summary": map[string]int{"high": 0, "critical": 0}},
		"signatureAudit":          map[string]any{"status": "checked"},
		"maintenanceAssessment":   map[string]any{"status": "incomplete", "unknownPackages": []string{"sample@1.0.0"}},
		"installLifecycleScripts": []string{},
		"depre" + "cated":         []map[string]string{{"package": "sample@1.0.0", "message": "replace this package"}},
	}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	var result CheckResult
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	if result.Audit.Status != "clear" || result.Signatures.Status != "checked" {
		t.Fatalf("security statuses = %q/%q", result.Audit.Status, result.Signatures.Status)
	}
	if result.Maintainers.Status != "incomplete" || len(result.Maintainers.Unknown) != 1 {
		t.Fatalf("maintenance status = %#v", result.Maintainers)
	}
	if len(result.Sunset) != 1 || result.Sunset[0].Package != "sample@1.0.0" {
		t.Fatalf("dependency removal signals = %#v", result.Sunset)
	}
}
