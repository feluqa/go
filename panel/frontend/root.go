package frontend

import (
	"fmt"
	"html"
	"html/template"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/view"
	"go.laravel.com/vite"
	"go.laravel.com/web"
)

// ViewNamespace is the Laravel view namespace for the panel's Inertia root.
const ViewNamespace = "feluqa-panel-client"

// Root adapts a resolved Vite build to the Inertia middleware contract.
type Root struct {
	assets *Assets
	locale func(*web.Request) string
}

// NewRoot creates the Inertia middleware for one panel frontend.
func NewRoot(assets *Assets, locale func(*web.Request) string) Root {
	return Root{assets: assets, locale: locale}
}

func (m Root) Handle(r *web.Request, next web.Next) *web.Response {
	version := ""
	if m.assets != nil {
		version = m.assets.Hash
	}
	ui := inertia.Middleware{RootView: ViewNamespace + "::app", Version: func(*web.Request) string { return version }}
	return ui.Handle(r, func(r *web.Request) *web.Response {
		inertia.WithoutSSR(r)
		assets, err := m.assetsHTML(r)
		if err != nil {
			return web.Fail(err)
		}
		inertia.ViewData(r, "assets", assets)
		if m.locale != nil {
			inertia.ViewData(r, "lang", m.locale(r))
		}
		inertia.ViewData(r, "nonce", vite.CSPNonce(r.Context()))
		return next(r)
	})
}

func (m Root) assetsHTML(r *web.Request) (template.HTML, error) {
	if m.assets == nil {
		return "", fmt.Errorf("panel: frontend assets were not registered")
	}
	nonce := ""
	if n := vite.CSPNonce(r.Context()); n != "" {
		nonce = ` nonce="` + html.EscapeString(n) + `"`
	}
	var b strings.Builder
	if m.assets.Build.DevURL != "" {
		base := strings.TrimRight(m.assets.Build.DevURL, "/")
		b.WriteString(`<script type="module" src="` + html.EscapeString(base+`/@vite/client`) + `"` + nonce + `></script>`)
		b.WriteString(`<script type="module" src="` + html.EscapeString(base+`/@id/__x00__virtual:feluqa/entry`) + `"` + nonce + `></script>`)
		return template.HTML(b.String()), nil
	}
	url := func(file string) string {
		return html.EscapeString(view.VendorAsset(r, m.assets.Build.Namespace, file))
	}
	for _, file := range m.assets.Styles {
		b.WriteString(`<link rel="stylesheet" href="` + url(file) + `"` + nonce + ">\n")
	}
	for _, file := range m.assets.Preloads {
		b.WriteString(`<link rel="modulepreload" href="` + url(file) + `"` + nonce + ">\n")
	}
	b.WriteString(`<script type="module" src="` + url(m.assets.Script) + `"` + nonce + `></script>`)
	return template.HTML(b.String()), nil
}
