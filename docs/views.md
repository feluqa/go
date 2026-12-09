# Feluqa views

`feluqa.Run` registers these views automatically. The general application shell is `feluqa::layouts.app-layout`; focused pages such as sign-in and recovery can use `feluqa::layouts.simple-page`. No app-specific route or relative template path is needed.

A page extends the shell with native Go template blocks:

```gotemplate
{{template "feluqa::layouts.app-layout" .}}
{{define "head"}}
  <title>Services · Numerimondes</title>
  <meta name="description" content="Our services" />
{{end}}
{{define "content"}}
  <h1>Services</h1>
  {{template "feluqa::components.button" (dict "Label" "Contact" "Href" "/contact")}}
{{end}}
```

The `feluqa::layouts.app-layout` exposes optional regions without supplying
page controls or visual styling. `header` and `subnav` sit above the frame;
`left-aside` and `right-aside` flank the main column. Inside `app-column`,
`column-header` and `topbar` precede `main`, while `main-topbar`,
`main-left-aside`, `content`, `main-right-aside`, and `main-footer` compose
the main area. `column-footer`, `footer`, `bottom-nav`, and `overlays` provide
the remaining regions. The host puts any controls for popover asides in its
own header or topbar blocks.

`feluqa::layouts.simple-page` composes `feluqa::layouts.app-layout`; it does not
repeat the document shell. It provides a focused content region and an optional
aside for an illustration or supporting information:

```gotemplate
{{template "feluqa::layouts.simple-page" .}}
{{define "head"}}<title>Sign in</title>{{end}}
{{define "simple-page-content"}}<h1>Sign in</h1>{{end}}
{{define "simple-page-aside"}}<aside><img src="/images/sign-in.webp" alt="" /></aside>{{end}}
```

The simple-page layout includes its structural split layout styles. If a page
adds its own `styles` block, include `feluqa::layouts.simple-page.styles` there
to keep them:

```gotemplate
{{define "styles"}}{{template "feluqa::layouts.simple-page.styles" .}}<link rel="stylesheet" href="/page.css" />{{end}}
```

The built-in named HTML components are `feluqa::components.button`, `feluqa::components.card`, `feluqa::components.field`, and `feluqa::components.separator`. Include `feluqa::components.styles` in a layout's `styles` block when that layout uses those components.

For trusted rich HTML passed into a card's `Content`, use `html/template.HTML` only for markup created by the application. Ordinary strings and attribute values remain escaped by Go's HTML template engine.

## Package configuration

A package declares its own template namespace and frontend entries once in its
config file. `feluqa.Run` collects declarations from linked packages:

```go
package catalog

import (
	"embed"
	"go.feluqa.numerimondes.com"
)

//go:embed views
var files embed.FS

func init() {
	if err := feluqa.ExposeViews(feluqa.ViewConfig{
		Namespace: "catalog",
		Templates: files,
		Frontend: []feluqa.FrontendSource{{
			Framework: "react",
			Package:   "example.com/catalog",
			Entry:     "frontend/index.tsx",
		}},
	}); err != nil {
		panic(err)
	}
}
```

Import the extension package (often with a blank import) in the application so
Go links it into the binary. Its views are then available as
`catalog::view-name`; frontend entries are available from `feluqa.ViewConfigs`
to Feluqa's build pipeline. Run `laravel frontend:build` to build each
contributing package from its Go module directory. `Entry` may be omitted when
Feluqa should generate a barrel entry from that package's TypeScript sources.
Feluqa owns the TypeScript settings, framework plugins, Vite defaults, and
build orchestration under `frontend/`. Dependencies must already be installed
in each frontend package.
