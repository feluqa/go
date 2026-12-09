package admin_test

import (
	"encoding/json"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"go.feluqa.numerimondes.com/panels/admin"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// bundleEntry is the entry script of a client's Vite build.
func bundleEntry(t *testing.T, c *admin.Client) string {
	t.Helper()
	raw, err := fs.ReadFile(c.Files, ".vite/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest map[string]struct {
		File string   `json:"file"`
		CSS  []string `json:"css"`
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatal(err)
	}

	return manifest[c.Entry].File
}

func TestAHostWithoutAClientBuildGetsTheDefaultClient(t *testing.T) {
	// No Views, no Vite build: the panel brings its own root view and bundle.
	client := install(t, postsPanel())
	entry := bundleEntry(t, admin.DefaultClient())

	page := client.Get("/admin/posts").AssertOK().
		AssertSee(`<script type="module" src="http://example.com/vendor/feluqa-admin/` + entry + `?id=`).
		AssertSee(`<link rel="stylesheet" href="http://example.com/vendor/feluqa-admin/assets/app-`).
		AssertSee(`<html lang="en">`).
		AssertSee(`data-page="app"`)
	if !strings.Contains(page.Body, `"component":"admin/page"`) {
		t.Fatalf("the page carries no admin/page component:\n%s", page.Body)
	}
	client.Get("/vendor/feluqa-admin/"+entry).AssertOK().AssertHeaderContains("Content-Type", "javascript")
}

func TestAVisitWithAnOlderBundleReloadsThePage(t *testing.T) {
	client := install(t, postsPanel())

	client.WithHeader("X-Inertia", "true").WithHeader("X-Inertia-Version", "stale").Get("/admin/posts").
		AssertConflict().AssertHeader("X-Inertia-Location", "http://example.com/admin/posts")
	inertiaGet(client, "/admin/posts").AssertOK().AssertInertia("admin/page")
}

func TestThePanelSkipsTheHostsInertiaForItsBundle(t *testing.T) {
	panel := postsPanel()
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{admin.New(panel)},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/site", func(*web.Request) *web.Response { return inertia.Render("Site") })
		}},
		Views: fstest.MapFS{"app.html": {Data: []byte(`host root {{.Body}}`)}},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(inertia.Middleware{Version: func(*web.Request) string { return "host" }})
		},
	}, laraveltest.Env(map[string]string{"SESSION_DRIVER": "memory", "INERTIA_SSR": "false"}))

	// The host's version would answer every panel visit with a reload.
	inertiaGet(client, "/admin/posts").AssertOK().AssertInertia("admin/page")
	client.Get("/admin/posts").AssertOK().AssertDontSee("host root")
	client.Get("/site").AssertOK().AssertSee("host root")
}

func TestHostClientKeepsTheHostsBuild(t *testing.T) {
	panel := postsPanel()
	panel.Client = admin.HostClient()
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{admin.New(panel)},
		Views:    fstest.MapFS{"app.html": {Data: []byte(`host root {{.Body}}`)}},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(inertia.Middleware{Version: func(*web.Request) string { return "host" }})
		},
	}, laraveltest.Env(map[string]string{"SESSION_DRIVER": "memory", "INERTIA_SSR": "false"}))

	client.Get("/admin/posts").AssertOK().AssertSee("host root").AssertDontSee("/vendor/feluqa-admin/")
	client.WithHeader("X-Inertia", "true").WithHeader("X-Inertia-Version", "host").Get("/admin/posts").
		AssertOK().AssertInertia("admin/page")
}

// bundlePackage ships its own client, as the cms does.
type bundlePackage struct{ client *admin.Client }

func (b bundlePackage) ExtendPanel(p *admin.Panel) error {
	if p.Client == nil {
		p.Client = b.client
	}

	return nil
}

func ownBundle(namespace string) *admin.Client {
	return &admin.Client{Namespace: namespace, Entry: "main.tsx", Files: fstest.MapFS{
		".vite/manifest.json": {Data: []byte(`{"main.tsx":{"file":"assets/main-1.js","isEntry":true,"css":["assets/main-1.css"]}}`)},
		"assets/main-1.js":    {Data: []byte(`console.log("own")`)},
		"assets/main-1.css":   {Data: []byte(`body{}`)},
	}}
}

func TestAPackageBundleReplacesTheDefaultAndTheHostsWins(t *testing.T) {
	panel := postsPanel()
	panel.Packages = []admin.Package{bundlePackage{client: ownBundle("feluqa-cms")}}
	client := install(t, panel)

	client.Get("/admin/posts").AssertOK().
		AssertSee(`/vendor/feluqa-cms/assets/main-1.css?id=`).
		AssertSee(`/vendor/feluqa-cms/assets/main-1.js?id=`).
		AssertDontSee("/vendor/feluqa-admin/")
	client.Get("/vendor/feluqa-cms/assets/main-1.js").AssertOK().AssertSee(`console.log("own")`)

	hosts := postsPanel()
	hosts.Client = ownBundle("site-admin")
	hosts.Packages = []admin.Package{bundlePackage{client: ownBundle("feluqa-cms")}}
	install(t, hosts).Get("/admin/posts").AssertOK().
		AssertSee("/vendor/site-admin/assets/main-1.js").AssertDontSee("/vendor/feluqa-cms/")
}

func TestABundleThePanelCannotLoadStopsTheStart(t *testing.T) {
	for name, c := range map[string]*admin.Client{
		"no namespace":  {Files: fstest.MapFS{}, Entry: "app.tsx"},
		"dot namespace": {Namespace: "..", Files: ownBundle("x").Files, Entry: "main.tsx"},
		"no files":      {Namespace: "x", Entry: "app.tsx"},
		"no manifest":   {Namespace: "x", Files: fstest.MapFS{}, Entry: "app.tsx"},
		"no entry":      {Namespace: "x", Files: ownBundle("x").Files, Entry: "app.tsx"},
	} {
		panel := postsPanel()
		panel.Client = c
		if err := startErr(panel); err == nil {
			t.Errorf("%s: the panel started", name)
		}
	}
}

func TestPluginsLoadOnTopOfTheDefaultClient(t *testing.T) {
	panel := postsPanel()
	panel.ClientPlugins = []*admin.Client{ownBundle("blog-rating")}
	client := install(t, panel)
	app := bundleEntry(t, admin.DefaultClient())

	page := client.Get("/admin/posts").AssertOK().
		AssertSee(`<script type="importmap">{"imports":{`).
		AssertSee(`"@feluqa/inertia-admin":"http://example.com/vendor/feluqa-admin/assets/shared-feluqa-inertia-admin-`).
		AssertSee(`"react":"http://example.com/vendor/feluqa-admin/assets/shared-react-`).
		AssertSee(`<link rel="stylesheet" href="http://example.com/vendor/blog-rating/assets/main-1.css?id=`).
		AssertSeeInOrder(`type="importmap"`, `/vendor/blog-rating/assets/main-1.js`, `/vendor/feluqa-admin/`+app)
	if strings.Count(page.Body, `<script type="module"`) != 2 {
		t.Fatalf("want the plugin and the client scripts:\n%s", page.Body)
	}
	client.Get("/vendor/blog-rating/assets/main-1.js").AssertOK()

	// A plugin changes the panel's version: a page loaded before it reloads.
	plain := install(t, postsPanel())
	stale := plain.WithHeader("X-Inertia", "true").Get("/admin/posts").Header.Get("X-Inertia-Version")
	client.WithHeader("X-Inertia", "true").WithHeader("X-Inertia-Version", stale).Get("/admin/posts").AssertConflict()
}

func TestPluginsNeedAClientThatSharesItsModules(t *testing.T) {
	host := postsPanel()
	host.Client = admin.HostClient()
	host.ClientPlugins = []*admin.Client{ownBundle("blog-rating")}
	if err := startErr(host); err == nil || !strings.Contains(err.Error(), "HostClient") {
		t.Errorf("a HostClient panel took plugins: %v", err)
	}

	own := postsPanel()
	own.Client = ownBundle("site-admin")
	own.ClientPlugins = []*admin.Client{ownBundle("blog-rating")}
	if err := startErr(own); err == nil || !strings.Contains(err.Error(), "importmap.json") {
		t.Errorf("a client without shared modules took plugins: %v", err)
	}

	broken := postsPanel()
	broken.ClientPlugins = []*admin.Client{{Namespace: "x", Files: fstest.MapFS{}, Entry: "main.tsx"}}
	if err := startErr(broken); err == nil {
		t.Error("a plugin without a manifest started")
	}
}

// pluginPackage adds a client plugin, as the cms does.
type pluginPackage struct{ plugin *admin.Client }

func (pkg pluginPackage) ExtendPanel(p *admin.Panel) error {
	p.ClientPlugins = append(p.ClientPlugins, pkg.plugin)

	return nil
}

func TestAPackagesPluginIsLeftOutOnAHostClientPanel(t *testing.T) {
	panel := postsPanel()
	panel.Client = admin.HostClient()
	panel.Packages = []admin.Package{pluginPackage{plugin: ownBundle("feluqa-cms")}}
	if err := startErr(panel); err != nil {
		t.Fatalf("a HostClient panel with a package's plugin did not start: %v", err)
	}
	if len(panel.ClientPlugins) != 0 {
		t.Errorf("the package's plugin stayed: %v", panel.ClientPlugins)
	}

	withDefault := postsPanel()
	withDefault.Packages = []admin.Package{pluginPackage{plugin: ownBundle("feluqa-cms")}}
	install(t, withDefault).Get("/admin/posts").AssertOK().AssertSee("/vendor/feluqa-cms/assets/main-1.js")
}
