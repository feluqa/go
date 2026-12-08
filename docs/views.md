# Feluqa views

`feluqa.Run` registers these views automatically. The website shell is a Go `html/template` view at `feluqa::layouts.website`; no app-specific route or relative template path is needed.

A page extends the shell with native Go template blocks:

```gotemplate
{{template "feluqa::layouts.website" .}}
{{define "head"}}
  <title>Services · Numerimondes</title>
  <meta name="description" content="Our services" />
{{end}}
{{define "content"}}
  <h1>Services</h1>
  {{template "feluqa::components.button" (dict "Label" "Contact" "Href" "/contact")}}
{{end}}
```

The built-in named HTML components are `feluqa::components.button`, `feluqa::components.card`, `feluqa::components.field`, and `feluqa::components.separator`. Their shared styles are included by the website shell; another layout can include `feluqa::components.styles` once in its head.

For trusted rich HTML passed into a card's `Content`, use `html/template.HTML` only for markup created by the application. Ordinary strings and attribute values remain escaped by Go's HTML template engine.

## Package configuration

A package declares its own template namespace and frontend entries once in its
config file. `feluqa.Run` collects declarations from linked packages:

```go
package catalog

import (
	"embed"

	"go.feluqa.numerimondes.com/view"
)

//go:embed views
var files embed.FS

func init() {
	if err := view.Expose(view.Config{
		Namespace: "catalog",
		Templates: files,
		Frontend: []view.FrontendSource{{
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
`catalog::view-name`; frontend entries are available from `view.Configurations`
to Feluqa's build pipeline. Framework-specific compilation remains the job of
Vite and its framework plugin. Feluqa keeps the shared TypeScript settings and
Vite library-build defaults under `view/frontend`; packages declare only their
framework plugins and package-specific options.
