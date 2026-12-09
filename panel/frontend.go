package panel

import (
	"embed"
	"io/fs"
	"os"
	"path/filepath"

	panelfrontend "go.feluqa.numerimondes.com/panel/frontend"
	laravel "go.laravel.com"
)

//go:embed all:dist
var defaultBundle embed.FS

//go:embed views
var clientViews embed.FS

// EmbeddedBuild creates an app build backed by an embedded Vite output tree.
func EmbeddedBuild(files fs.FS) panelfrontend.Build {
	return panelfrontend.Build{Namespace: "feluqa-panel", Files: files, Entry: "virtual:feluqa/entry"}
}

func defaultFrontend() panelfrontend.Build {
	files, err := fs.Sub(defaultBundle, "dist")
	if err != nil {
		panic(err)
	}
	return EmbeddedBuild(files)
}

func (p *Panel) frontend() panelfrontend.Build {
	if p.frontendBuild != nil {
		return *p.frontendBuild
	}
	return defaultFrontend()
}

// Frontend selects an explicit Vite build. Without one, Feluqa serves
// public/build when its Vite manifest exists, then uses the embedded bundle.
func (p *Panel) Frontend(build panelfrontend.Build) *Panel {
	p.frontendBuild = &build
	return p
}

func (p *Panel) devFrontend(app *laravel.Registrar) {
	env := app.Env()
	base := env.String("APP_BASE_PATH", ".")
	if env.String("FELUQA_DEV", "") == "1" {
		url := env.String("VITE_DEV_SERVER_URL", "http://localhost:5173")
		p.frontendBuild = &panelfrontend.Build{DevURL: url}
		return
	}
	buildDir := filepath.Join(base, "public", "build")
	if _, err := os.Stat(filepath.Join(buildDir, ".vite", "manifest.json")); err == nil {
		p.frontendBuild = &panelfrontend.Build{
			Namespace: "app-build",
			Files:     os.DirFS(buildDir),
			Entry:     "virtual:feluqa/entry",
		}
	}
}
