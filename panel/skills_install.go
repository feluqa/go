package panel

import (
	"fmt"
	"io/fs"

	"go.feluqa.numerimondes.com/agents/skills"
)

// SkillsPackage is a [Package] that ships agent skills in an fs.FS.
type SkillsPackage interface {
	Package
	Skills() fs.FS
}

func (a *Host) packageSkills() ([]skills.Source, error) {
	out, err := skills.Sources(skills.FS)
	if err != nil {
		return nil, err
	}
	for _, p := range a.panels {
		for _, pkg := range p.Packages {
			if sp, ok := pkg.(SkillsPackage); ok {
				sources, err := skills.Sources(sp.Skills())
				if err != nil {
					return nil, fmt.Errorf("skills of %T: %w", pkg, err)
				}
				out = append(out, sources...)
			}
		}
	}
	return out, nil
}
