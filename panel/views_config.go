package panel

import (
	"io/fs"

	"go.feluqa.numerimondes.com"
)

const clientViewNamespace = "feluqa-admin-client"

func clientViewsConfig(files fs.FS) feluqa.ViewConfig {
	return feluqa.ViewConfig{
		Namespace: clientViewNamespace,
		Templates: files,
	}
}
