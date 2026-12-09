package panel

import (
	"os"
	"path/filepath"

	laravel "go.laravel.com"
)

// Frontend selects an explicit Vite build. Without one, Feluqa serves
// public/build when its Vite manifest exists, then uses the embedded bundle.
func (p *Panel) Frontend(build FrontendBuild) *Panel {
	p.frontendBuild = &build
	return p
}

func (p *Panel) devFrontend(app *laravel.Registrar) {
	env := app.Env()
	base := env.String("APP_BASE_PATH", ".")
	if env.String("FELUQA_DEV", "") == "1" {
		url := env.String("VITE_DEV_SERVER_URL", "http://localhost:5173")
		p.frontendBuild = &FrontendBuild{DevURL: url}
		return
	}
	buildDir := filepath.Join(base, "public", "build")
	if _, err := os.Stat(filepath.Join(buildDir, ".vite", "manifest.json")); err == nil {
		p.frontendBuild = &FrontendBuild{
			Namespace: "app-build",
			Files:     os.DirFS(buildDir),
			Entry:     "virtual:feluqa/entry",
		}
	}
}
