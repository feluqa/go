package panel_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	panelpkg "go.feluqa.numerimondes.com/panel"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/laraveltest"
)

func TestEmbeddedFrontendUsesTheViteManifest(t *testing.T) {
	client := install(t, postsPanel())
	page := client.Get("/panel/posts").AssertOK().AssertSee(`<script type="module" src="http://example.com/vendor/feluqa-panel/assets/entry-`)
	page.AssertSee(`<link rel="stylesheet" href="http://example.com/vendor/feluqa-panel/assets/entry-`)
	page.AssertSee(`"component":"feluqa/panel/Page"`)
}

func TestPanelCanUseAnAppBuild(t *testing.T) {
	files := fstest.MapFS{
		".vite/manifest.json": {Data: []byte(`{"virtual:feluqa/entry":{"file":"assets/custom.js","css":["assets/custom.css"],"isEntry":true}}`)},
		"assets/custom.js":    {Data: []byte("console.log('custom')")},
		"assets/custom.css":   {Data: []byte("body{color:green}")},
	}
	p := postsPanel().Frontend(panelpkg.FrontendBuild{Namespace: "app-build", Files: files, Entry: "virtual:feluqa/entry"})
	client := install(t, p)
	client.Get("/panel/posts").AssertOK().AssertSee("/vendor/app-build/assets/custom.js").AssertSee("/vendor/app-build/assets/custom.css")
	client.Get("/vendor/app-build/assets/custom.js").AssertOK().AssertSee("custom")
}

func TestPanelReadsTheViteDevelopmentMarker(t *testing.T) {
	base := t.TempDir()
	if err := os.WriteFile(filepath.Join(base, ".feluqa-dev"), []byte(`{"url":"http://localhost:5180"}`), 0600); err != nil {
		t.Fatal(err)
	}
	client := laraveltest.New(t, laravel.Options{
		Packages:   []laravel.Package{panelpkg.New(postsPanel())},
		Middleware: func(m *laravel.Middleware, _ *config.Config) { m.Web.Append(inertia.Middleware{}) },
	}, laraveltest.Env(map[string]string{"SESSION_DRIVER": "memory", "INERTIA_SSR": "false", "APP_BASE_PATH": base}))
	page := client.Get("/panel/posts").AssertOK().AssertSee("http://localhost:5180/@vite/client").AssertSee("http://localhost:5180/@id/__x00__virtual:feluqa/entry")
	if strings.Count(page.Body, `<script type="module"`) != 2 {
		t.Fatalf("dev mode should load Vite and the Feluqa entry: %s", page.Body)
	}
}
