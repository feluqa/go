package panel

import (
	"fmt"
	"html"
	"html/template"
	"io/fs"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/view"
	"go.laravel.com/vite"
	"go.laravel.com/web"
)

const clientViewNamespace = "feluqa-panel-client"

type clientRoot struct {
	panel   *Panel
	assets  *frontendAssets
	version string
}

func newClientRoot(p *Panel) clientRoot {
	a := p.frontendAssets
	version := ""
	if a != nil {
		version = a.hash
	}
	return clientRoot{panel: p, assets: a, version: version}
}

func (m clientRoot) Handle(r *web.Request, next web.Next) *web.Response {
	ui := inertia.Middleware{RootView: clientViewNamespace + "::app", Version: func(*web.Request) string { return m.version }}
	return ui.Handle(r, func(r *web.Request) *web.Response {
		inertia.WithoutSSR(r)
		assets, err := m.assetsHTML(r)
		if err != nil {
			return web.Fail(err)
		}
		inertia.ViewData(r, "assets", assets)
		inertia.ViewData(r, "lang", m.panel.currentLocale(r, m.panel.user(r)))
		inertia.ViewData(r, "nonce", vite.CSPNonce(r.Context()))
		return next(r)
	})
}

func (m clientRoot) assetsHTML(r *web.Request) (template.HTML, error) {
	if m.assets == nil {
		return "", fmt.Errorf("panel: frontend assets were not registered")
	}
	nonce := ""
	if n := vite.CSPNonce(r.Context()); n != "" {
		nonce = ` nonce="` + html.EscapeString(n) + `"`
	}
	var b strings.Builder
	if m.assets.build.DevURL != "" {
		base := strings.TrimRight(m.assets.build.DevURL, "/")
		b.WriteString(`<script type="module" src="` + html.EscapeString(base+`/@vite/client`) + `"` + nonce + `></script>`)
		b.WriteString(`<script type="module" src="` + html.EscapeString(base+`/@id/__x00__virtual:feluqa/entry`) + `"` + nonce + `></script>`)
		return template.HTML(b.String()), nil
	}
	url := func(file string) string {
		return html.EscapeString(view.VendorAsset(r, m.assets.build.Namespace, file))
	}
	for _, file := range m.assets.styles {
		b.WriteString(`<link rel="stylesheet" href="` + url(file) + `"` + nonce + ">\n")
	}
	for _, file := range m.assets.preloads {
		b.WriteString(`<link rel="modulepreload" href="` + url(file) + `"` + nonce + ">\n")
	}
	b.WriteString(`<script type="module" src="` + url(m.assets.script) + `"` + nonce + `></script>`)
	return template.HTML(b.String()), nil
}

func registerFrontends(panels []*Panel, appAssets func(string, fs.FS)) error {
	seen := map[string]string{}
	for _, p := range panels {
		build := p.frontend()
		assets, err := readFrontend(build)
		if err != nil {
			return fmt.Errorf("panel %q frontend: %w", p.id(), err)
		}
		if build.DevURL == "" {
			if prior, ok := seen[build.Namespace]; ok {
				if prior != assets.hash {
					return fmt.Errorf("panel: panels use different builds with frontend namespace %q", build.Namespace)
				}
			} else {
				seen[build.Namespace] = assets.hash
				appAssets(build.Namespace, build.Files)
			}
		}
		p.frontendAssets = assets
	}
	return nil
}
