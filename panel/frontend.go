package panel

import (
	"encoding/json"
	"os"
	"path/filepath"

	laravel "go.laravel.com"
)

// Frontend selects the panel's Vite build. Without an explicit build the
// panel serves its embedded default bundle.
func (p *Panel) Frontend(build FrontendBuild) *Panel {
	p.frontendBuild = &build
	return p
}

func (p *Panel) devFrontend(app *laravel.Registrar) {
	env := app.Env()
	base := env.String("APP_BASE_PATH", ".")
	if raw, err := os.ReadFile(filepath.Join(base, ".feluqa-dev")); err == nil {
		var marker struct {
			URL string `json:"url"`
		}
		if json.Unmarshal(raw, &marker) == nil && marker.URL != "" {
			p.frontendBuild = &FrontendBuild{DevURL: marker.URL}
			return
		}
	}
	if env.String("FELUQA_DEV", "") == "1" {
		url := env.String("VITE_DEV_SERVER_URL", "http://localhost:5173")
		p.frontendBuild = &FrontendBuild{DevURL: url}
	}
}
