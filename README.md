# Feluqa for Go

Feluqa is the reusable content and catalog toolkit behind Numerimondes. It is a standalone Go module, intentionally kept separate from its Laravel for Go host so other sites can consume the catalog API and reuse the framework-neutral packages.

## Packages

- `content` discovers physical `.html` pages, excludes `*.disabled.html`, renders Go templates, and parses Markdown collection records without creating routes.
- `i18n` loads JSON catalogs and provides locale fallback and pluralization.
- `config` provides a framework-neutral immutable dotted-key configuration tree.
- `components` discovers `.go.html` component views, derives their props from template fields, and supplies attribute bags, slots, and stable component helpers.
- `layout` supplies overridable Go templates, slots, tokens, variants, and navigation data.
- `catalog` contains entry type definitions, validation, publish rules, and the storage boundary.
- Numerimondes-specific catalog HTTP packages live in the host app's `packages/` tree.
- `admin` provides minimal server-rendered catalog CRUD.
- `laravelgo` is the only package coupled to Laravel for Go and wires the framework-neutral packages into a host application.
- `testing` contains reusable fakes and package test helpers.

The host app owns its settings in `config/*.go` and passes the dotted-key tree to Feluqa. Go-template components live in `.go.html` files and are registered by the host under view namespaces. A component tag's declared props are inferred from its template fields; other attributes go into `.Attrs` and its children become `.Slot`. Templates read values with `{{config "site.site.contact.phone"}}`. The host app uses a local `replace` during development. Feluqa's public package contracts do not depend on the host app.

## Develop

From the host application, run `go test ./...` and `go vet ./...`. From this module, run `go test ./...`. Public site files live in the host app's `resources/content/pages/`, collection Markdown in `resources/content/collections/`, and Go-template views in `resources/app/html/`.
