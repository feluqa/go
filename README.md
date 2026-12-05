# Feluqa for Go

Feluqa is the reusable content and catalog toolkit behind Numerimondes. It is a standalone Go module, intentionally kept separate from its Laravel for Go host so other sites can consume the catalog API and reuse the framework-neutral packages.

## Packages

- `content` discovers, parses, renders, indexes, and serves multilingual Markdown pages.
- `i18n` loads JSON catalogs and provides locale fallback and pluralization.
- `layout` supplies overridable Go templates, slots, tokens, variants, and navigation data.
- `site` defines typed site settings.
- `catalog` contains entry type definitions, validation, publish rules, and the storage boundary.
- `catalogapi` serves the versioned read-only catalog API; `catalogclient` consumes it.
- `admin` provides minimal server-rendered catalog CRUD.
- `laravelgo` is the only package coupled to Laravel for Go and wires the framework-neutral packages into a host application.
- `testing` contains reusable fakes and package test helpers.

The host app uses a local `replace` during development. Feluqa's public package contracts do not depend on the host app, and `simplesite` has been superseded by `content`.

## Develop

From the host application, run `go test ./...` and `go vet ./...`. From this module, run `go test ./...`. Public site files live in the host app's `resources/pages/`; app template overrides live in `resources/views/`.
