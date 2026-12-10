package panel_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	panelpkg "go.feluqa.numerimondes.com/panel"
	panelfrontend "go.feluqa.numerimondes.com/panel/frontend"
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
	p := postsPanel().Frontend(panelfrontend.Build{Namespace: "app-build", Files: files, Entry: "virtual:feluqa/entry"})
	client := install(t, p)
	client.Get("/panel/posts").AssertOK().AssertSee("/vendor/app-build/assets/custom.js").AssertSee("/vendor/app-build/assets/custom.css")
	client.Get("/vendor/app-build/assets/custom.js").AssertOK().AssertSee("custom")
}

func TestPanelUsesTheViteDevelopmentServerWhenEnabled(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Packages:   []laravel.Package{panelpkg.New(postsPanel())},
		Middleware: func(m *laravel.Middleware, _ *config.Config) { m.Web.Append(inertia.Middleware{}) },
	}, laraveltest.Env(map[string]string{"SESSION_DRIVER": "memory", "INERTIA_SSR": "false", "FELUQA_DEV": "1", "VITE_DEV_SERVER_URL": "http://localhost:5180"}))
	page := client.Get("/panel/posts").AssertOK().AssertSee("http://localhost:5180/@vite/client").AssertSee("http://localhost:5180/@id/__x00__virtual:feluqa/entry")
	if strings.Count(page.Body, `<script type="module"`) != 2 {
		t.Fatalf("dev mode should load Vite and the Feluqa entry: %s", page.Body)
	}
}

func TestPanelAutomaticallyServesTheAppPublicBuild(t *testing.T) {
	base := t.TempDir()
	build := filepath.Join(base, "public", "build")
	if err := os.MkdirAll(filepath.Join(build, ".vite"), 0700); err != nil {
		t.Fatal(err)
	}
	manifest := `{"virtual:feluqa/entry":{"file":"assets/app.js","css":["assets/app.css"],"isEntry":true}}`
	if err := os.WriteFile(filepath.Join(build, ".vite", "manifest.json"), []byte(manifest), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(build, "assets"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(build, "assets", "app.js"), []byte("console.log('app build')"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(build, "assets", "app.css"), []byte("body{color:blue}"), 0600); err != nil {
		t.Fatal(err)
	}

	client := laraveltest.New(t, laravel.Options{
		Packages:   []laravel.Package{panelpkg.New(postsPanel())},
		Middleware: func(m *laravel.Middleware, _ *config.Config) { m.Web.Append(inertia.Middleware{}) },
	}, laraveltest.Env(map[string]string{"SESSION_DRIVER": "memory", "INERTIA_SSR": "false", "APP_BASE_PATH": base}))
	client.Get("/panel/posts").AssertOK().AssertSee("/vendor/app-build/assets/app.js").AssertSee("/vendor/app-build/assets/app.css")
	client.Get("/vendor/app-build/assets/app.js").AssertOK().AssertSee("app build")
}
