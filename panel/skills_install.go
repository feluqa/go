package panel

import (
	"go.feluqa.numerimondes.com/agents/skills"
)

func (a *Host) packageSkills() ([]skills.Source, error) {
	packages := make([]any, 0)
	for _, p := range a.panels {
		for _, pkg := range p.Packages {
			packages = append(packages, pkg)
		}
	}
	return skills.PackageSources(packages)
}
