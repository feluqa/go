package architecture

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
)

// WriteJSON writes the complete machine-readable report.
func WriteJSON(w io.Writer, report Report) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(report)
}

// WriteText writes a compact human-readable summary with candidate findings.
func WriteText(w io.Writer, report Report) error {
	if _, err := fmt.Fprintf(w, "Module: %s (%d packages)\n", report.Module, len(report.Packages)); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, "Packages with highest measured coupling:"); err != nil {
		return err
	}
	packages := append([]Package(nil), report.Packages...)
	sort.Slice(packages, func(i, j int) bool {
		scoreI := packages[i].Inbound + len(packages[i].InternalImports)
		scoreJ := packages[j].Inbound + len(packages[j].InternalImports)
		if scoreI != scoreJ {
			return scoreI > scoreJ
		}
		return packages[i].ImportPath < packages[j].ImportPath
	})
	for _, p := range packages {
		if p.Inbound+p.SourceFiles == 0 {
			continue
		}
		if _, err := fmt.Fprintf(w, "  %s: inbound=%d test-inbound=%d internal-out=%d external-out=%d test-only=%d exported-api=%d unreferenced-candidates=%d\n", p.ImportPath, p.Inbound, p.TestInbound, len(p.InternalImports), len(p.ExternalImports), len(p.TestOnly), p.Exported, p.UnreferencedAPI); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintln(w, "Direct go.mod requirements with no scanned importers:"); err != nil {
		return err
	}
	if len(report.DependencyCandidates) == 0 {
		if _, err := fmt.Fprintln(w, "  none"); err != nil {
			return err
		}
	} else {
		for _, path := range report.DependencyCandidates {
			if _, err := fmt.Fprintf(w, "  %s\n", path); err != nil {
				return err
			}
		}
	}
	if _, err := fmt.Fprintf(w, "Exported declarations with no cross-package references: %d candidates\n", len(report.APICandidates)); err != nil {
		return err
	}
	for _, candidate := range report.APICandidates {
		if _, err := fmt.Fprintf(w, "  %s.%s (%s, %s)\n", candidate.Package, candidate.Name, candidate.Kind, candidate.File); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintln(w, "\nCandidates require review; see interpretationBoundary in JSON output for scope and limits.")
	return err
}
