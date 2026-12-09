package panel

import (
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"html"
	"html/template"
	"io/fs"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/view"
	"go.laravel.com/vite"
	"go.laravel.com/web"
)

// clientRoot serves a panel's routes with its bundle: Inertia with the
// package's root view, the version of the client and its plugins, and no SSR,
// in place of the host's inertia.Middleware, which the panel's routes skip.
// Its own type, so routing.Without(inertia.Middleware{}) leaves it in place.
const clientViewNamespace = "feluqa-panel-client"

type clientRoot struct {
	panel   *Panel
	client  *Client
	plugins []*Client
	version string
}

func newClientRoot(p *Panel) clientRoot {
	root := clientRoot{panel: p, client: p.client(), plugins: p.ClientPlugins}
	h := fnv.New64a()
	for _, c := range append([]*Client{root.client}, root.plugins...) {
		h.Write([]byte(c.Namespace + ":" + c.Version() + ";"))
	}
	root.version = fmt.Sprintf("%x", h.Sum64())

	return root
}

func (m clientRoot) Handle(r *web.Request, next web.Next) *web.Response {
	ui := inertia.Middleware{
		RootView: clientViewNamespace + "::app",
		Version:  func(*web.Request) string { return m.version },
	}

	return ui.Handle(r, func(r *web.Request) *web.Response {
		inertia.WithoutSSR(r)
		assets, err := m.assets(r)
		if err != nil {
			return web.Fail(err)
		}
		inertia.ViewData(r, "assets", assets)
		inertia.ViewData(r, "lang", m.panel.currentLocale(r, m.panel.user(r)))
		inertia.ViewData(r, "nonce", vite.CSPNonce(r.Context()))

		return next(r)
	})
}

// assets are the head's tags: the import map, every stylesheet, the chunks to
// preload, then the plugins' scripts before the client's, so module order
// runs every plugin's registrations before the app starts.
func (m clientRoot) assets(r *web.Request) (template.HTML, error) {
	nonce := ""
	if n := vite.CSPNonce(r.Context()); n != "" {
		nonce = ` nonce="` + html.EscapeString(n) + `"`
	}
	url := func(c *Client, file string) string {
		return html.EscapeString(view.VendorAsset(r, c.Namespace, file))
	}
	var b strings.Builder
	if len(m.client.importMap) > 0 {
		imports := map[string]string{}
		for name, file := range m.client.importMap {
			imports[name] = view.VendorAsset(r, m.client.Namespace, file)
		}
		raw, err := json.Marshal(map[string]any{"imports": imports})
		if err != nil {
			return "", err
		}
		b.WriteString(`<script type="importmap"` + nonce + ">" + string(raw) + "</script>\n")
	}
	all := append([]*Client{m.client}, m.plugins...)
	for _, c := range all {
		for _, file := range c.styles {
			b.WriteString(`<link rel="stylesheet" href="` + url(c, file) + `"` + nonce + ">\n")
		}
	}
	for _, c := range all {
		for _, file := range c.preloads {
			b.WriteString(`<link rel="modulepreload" href="` + url(c, file) + `"` + nonce + ">\n")
		}
	}
	for _, c := range append(m.plugins[:len(m.plugins):len(m.plugins)], m.client) {
		b.WriteString(`<script type="module" src="` + url(c, c.script) + `"` + nonce + "></script>\n")
	}

	return template.HTML(b.String()), nil
}

// registerClients checks every panel's client and plugins and serves their
// files, and the root view they render through; HostClient panels need neither.
func registerClients(panels []*Panel, assets func(string, fs.FS), registerViews func(fs.FS) error) error {
	byNamespace := map[string]*Client{}
	serve := func(c *Client) error {
		if other, taken := byNamespace[c.Namespace]; taken {
			if other != c {
				return errors.New("admin: two clients share the namespace " + c.Namespace + "; give each its own Namespace")
			}

			return nil
		}
		byNamespace[c.Namespace] = c
		assets(c.Namespace, c.Files)

		return nil
	}
	for _, p := range panels {
		if err := p.checkClient(serve); err != nil {
			return fmt.Errorf("panel %q: %w", p.id(), err)
		}
	}
	if len(byNamespace) > 0 {
		root, err := fs.Sub(clientViews, "views")
		if err != nil {
			return err
		}
		if err := registerViews(root); err != nil {
			return err
		}
	}

	return nil
}

func (p *Panel) checkClient(serve func(*Client) error) error {
	c := p.client()
	if err := c.check(); err != nil {
		return err
	}
	if c.host {
		if len(p.ClientPlugins) > 0 {
			return errors.New("admin: ClientPlugins need the panel's own client, and Client is HostClient(): import the plugins in the host's entry instead")
		}

		return nil
	}
	if len(p.ClientPlugins) > 0 && len(c.importMap) == 0 {
		return fmt.Errorf("admin: Client %q shares no modules (no importmap.json), so it cannot load ClientPlugins", c.Namespace)
	}
	for i, plugin := range p.ClientPlugins {
		if plugin == nil || plugin.host {
			return fmt.Errorf("admin: ClientPlugins[%d] is not a build", i)
		}
		if err := plugin.check(); err != nil {
			return err
		}
	}
	for _, c := range append([]*Client{c}, p.ClientPlugins...) {
		if err := serve(c); err != nil {
			return err
		}
	}

	return nil
}
