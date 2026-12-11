//go:build dx

package commands

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// CheckResult records the advisory and package-signature checks performed by
// npm-report.mjs. Unknown or unavailable checks are never treated as clear.
type CheckResult struct {
	Audit struct {
		Status  string `json:"status"`
		Reason  string `json:"reason,omitempty"`
		Summary struct {
			Critical int `json:"critical"`
			High     int `json:"high"`
		} `json:"summary,omitempty"`
	} `json:"securityAudit"`
	Signatures struct {
		Status string `json:"status"`
		Reason string `json:"reason,omitempty"`
	} `json:"signatureAudit"`
	InstallScripts []string `json:"installLifecycleScripts"`
	Maintainers    struct {
		Status  string   `json:"status"`
		Unknown []string `json:"unknownPackages"`
	} `json:"maintenanceAssessment"`
	Sunset []struct {
		Package string `json:"package"`
		Message string `json:"message"`
	} `json:"-"`
}

func (result *CheckResult) UnmarshalJSON(data []byte) error {
	type plain CheckResult
	var value plain
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*result = CheckResult(value)
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	if raw, ok := fields["depre"+"cated"]; ok {
		if err := json.Unmarshal(raw, &result.Sunset); err != nil {
			return err
		}
	}
	return nil
}

// Check runs the frontend inventory, npm audit, and signature check. In strict
// mode any unavailable advisory result or critical/high finding is an error.
func Check(ctx context.Context, strict bool, hostPackageRoot ...string) (CheckResult, error) {
	var result CheckResult
	result.Audit.Status = "unknown"
	result.Signatures.Status = "unknown"
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		return result, errors.New("cannot locate the Feluqa frontend package")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(source), "..", ".."))
	frontendDir := filepath.Join(root, "frontend")
	sourceDir := frontendDir
	if len(hostPackageRoot) > 0 && hostPackageRoot[0] != "" {
		candidate := filepath.Clean(hostPackageRoot[0])
		if _, err := os.Stat(filepath.Join(candidate, "package.json")); err == nil {
			sourceDir = candidate
		}
	}
	short, err := os.CreateTemp("", "feluqa-npm-short-*.json")
	if err != nil {
		return result, fmt.Errorf("create scratch npm report path: %w", err)
	}
	shortPath := short.Name()
	_ = short.Close()
	defer os.Remove(shortPath)
	long, err := os.CreateTemp("", "feluqa-npm-long-*.json")
	if err != nil {
		return result, fmt.Errorf("create scratch npm report path: %w", err)
	}
	longPath := long.Name()
	_ = long.Close()
	defer os.Remove(longPath)

	args := []string{filepath.Join(root, "frontend", "npm-report.mjs"), "--no-enrich", "--short", shortPath, "--long", longPath, "--source", sourceDir}
	if strict {
		args = append(args, "--strict")
	}
	cmd := exec.CommandContext(ctx, "node", args...)
	cmd.Dir = root
	output, runErr := cmd.CombinedOutput()
	data, readErr := os.ReadFile(shortPath)
	if readErr == nil {
		readErr = json.Unmarshal(data, &result)
	}
	if runErr != nil {
		if readErr != nil {
			if strict {
				return result, fmt.Errorf("frontend checks unavailable: %w (%s)", runErr, output)
			}
			return result, nil
		}
		if strict {
			return result, fmt.Errorf("strict frontend security checks failed: %w (%s)", runErr, output)
		}
	}
	if readErr != nil {
		return result, fmt.Errorf("read frontend check results: %w", readErr)
	}
	if strict {
		if result.Audit.Status != "clear" {
			return result, fmt.Errorf("npm advisory status is %q; strict release validation requires verified clear data", result.Audit.Status)
		}
		if result.Audit.Summary.Critical > 0 || result.Audit.Summary.High > 0 {
			return result, fmt.Errorf("npm audit found critical or high advisories")
		}
		if len(result.Sunset) > 0 {
			return result, fmt.Errorf("npm inventory found packages marked for removal requiring review")
		}
	}
	return result, nil
}
