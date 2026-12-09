package skills

import (
	"fmt"
	"io/fs"
)

// SourceProvider supplies the embedded skills shipped by a package.
type SourceProvider interface {
	Skills() fs.FS
}

// PackageSources returns Feluqa's skills and those supplied by packages.
// Values that do not implement SourceProvider are ignored.
func PackageSources(packages []any) ([]Source, error) {
	out, err := Sources(FS)
	if err != nil {
		return nil, err
	}
	for _, pkg := range packages {
		provider, ok := pkg.(SourceProvider)
		if !ok {
			continue
		}
		sources, err := Sources(provider.Skills())
		if err != nil {
			return nil, fmt.Errorf("skills of %T: %w", pkg, err)
		}
		out = append(out, sources...)
	}
	return out, nil
}
