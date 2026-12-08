package simplesite

import (
	"io/fs"

	"go.feluqa.numerimondes.com"
)

const viewNamespace = "simplesite"

func viewsConfig(pages fs.FS) feluqa.ViewConfig {
	return feluqa.ViewConfig{
		Namespace: viewNamespace,
		Templates: pages,
	}
}
