# Architecture

Feluqa is a set of language implementations around a shared Inertia page contract. This repository
contains the Go implementation on Laravel for Go; `@feluqa/frontend` supplies the shared React
runtime, UI SDK components, feature renderers, and Vite plugin for Go, Rust, and future backends.
Simple content sites can use their language's HTML template engine. The Go `site` package uses
`html/template` and does not depend on React.

## Go package layers

```text
L0  support, platform, sdk, config, i18n, icons, permissions, frontend
L1  schemas, data
L2  forms, tables, actions, notifications, widgets, media, auth
L3  mcp
L4  panel, testkit
L5  modules/common, modules/crm, modules/erp
L6  root feluqa entry point
```

Lower layers define the contracts consumed above them. The exceptions at L2 are `tables -> forms`,
`actions -> forms`, `media -> forms`, and `auth -> forms`. `auth` does not import `panel`; `panel`
adapts auth requests and registers routes. `testkit -> panel` is a declared L4 edge because test
helpers exercise the actual panel HTTP stack. Core packages do not import optional modules. Module
dependencies are declared in each module's `package.json` under `feluqa.dependsOn`.

## Host lifecycle

Feluqa packages own their persistence and runtime contributions. A package that needs Laravel
resources exposes a `Provider() laravel.Package`; its `Register(*laravel.Registrar)` adds owned
migrations, seeders, commands, routes, services, event listeners, handlers, or schedules through
Laravel's registrar. `feluqa.Run` assembles first-party providers with the host's
`laravel.Options.Packages`, so `migrate`, `db:seed`, command discovery, and the application runtime
collect package contributions through Laravel's normal lifecycle. The app does not copy a package's
migration into its own migration directory or list it by hand. `auth` registers its challenge tables
and cleanup schedule; `media` registers its library tables. An app that calls `laravel.Run` directly
can add those providers to `Options.Packages` itself.

Generated extensions register through `sdk` and are appended to the same host package list. The
`testkit/commands` provider exposes `feluqa:build`; it invokes npm-specific checks owned by
`frontend/commands`, runs the host's frontend build when configured, and builds the Go packages.
Strict release mode is enabled with `FELUQA_STRICT_RELEASE=1`. Missing advisory data remains
unknown and blocks that mode.

`internal/e2e/architecture_test.go` checks import direction, package documentation and metadata,
directory names, test placement, and forbidden identifiers. File counts inform review but are not a
success criterion. Keep `panel` focused on panel assembly, its fluent DSL, and request-aware HTTP
adapters. Shared form normalization belongs to `forms`; MCP field-description contracts belong to
`mcp`; media folder persistence and image-variant regeneration belong to `media` and
`media/library`. Panel keeps request dispatch and response delivery; media ingest, item
serialization, and library listing behavior sit in their media owner packages.

## Package ownership

- `schemas` owns layout, condition, rule, entry and shared serialization contracts.
- `platform` reports the running OS and architecture on every supported Go target, plus Linux distribution metadata when available. Desktop and server apps can use the same API.
- `data` owns query drivers, query plans and record path operations.
- `forms` owns field data shapes, schema, validation, field-rule construction, decoding, and generic datetime input normalization.
- `tables` owns table wire data, export formats and model metadata.
- `actions` owns outcomes, effects and action input requirements.
- `notifications`, `widgets`, and `media` own their data contracts and feature logic. `media/library`
  owns listing and folder lifecycle policy; `media` owns ingest, item serialization, and image-variant
  regeneration orchestration.
- `auth` owns flows, steps, verification and reset helpers; `panel` supplies HTTP integration.
- `sdk` owns the extension contract and generated static registry; `frontend/commands` owns npm
  advisory, signature, peer, license and lifecycle-script checks.
- `panel` assembles package APIs, panels, routes, request context and Inertia integration. Its MCP
  adapter maps panel DSL fields to `mcp.FieldDescription`; MCP owns field-description serialization.
- Each catalog owner package may own its frontend beside its Go source in `<package>/frontend/`: pages,
  components, blocks, templates, feature renderers, hooks, and styles belong to the concept that
  uses them. Its root `package.json` declares npm metadata and one nested `feluqa` object for the
  website catalog and internal dependency graph. Nested Go subpackages have `doc.go` and inherit
  their nearest catalog owner's layer and metadata; they do not create extra catalog entries or
  repeat `package.json`. `frontend/` is the shared runtime, UI SDK, Vite plugin, and build
  coordinator; it discovers package-owned sources during build/prepack.
- `modules/crm` and `modules/erp` are plugins. Each owns its frontend source under
  `modules/<name>/frontend/` and each has its own root `package.json`. The Vite plugin discovers
  enabled module pages and follows their imports; npm prepack packages these sources with the
  other Go package extensions.

## Shared frontend

`frontend/` is the shared npm package source and build. Go package frontends are colocated with Go
code and packaged into `@feluqa/frontend` during prepack. Apps run Vite from their own root; the
plugin compiles app, enabled module, package-owned, and shared pages together and writes the
standard Vite manifest. Resolution order is app page, enabled module page, then Feluqa package
page. The package lockstep check applies to Go apps that have `go.mod`; other language
implementations use the same runtime without a Go toolchain.

For Go apps, `panel` detects `APP_BASE_PATH/public/build/.vite/manifest.json` automatically. HMR
uses `FELUQA_DEV=1` and `http://localhost:5173`. With no app build, the Go package serves its
embedded `panel/dist` bundle. See [frontend build](frontend-build.md) and [views](views.md).

## Versioning and discovery

`feluqa.json` is the handwritten Feluqa version and Laravel for Go series source. `make sync`
copies the version only to the published `frontend/package.json` and its npm lockfile. Catalog owner
manifests keep unique npm description/name data and `feluqa` catalog metadata consumed by the
generated website manifest and `PackageCatalog`; the release version and repository license are
inherited during generation. Nested Go subpackages inherit owner metadata. There is no separate
package metadata file. `.feluqa/releases/` is authored source history; the generated
`.feluqa/manifest.json`, `.feluqa/timeline.json`, and `.feluqa/timeline-assets/` live beside it in
the same directory, with no nested `dist/`. `panel/dist/` is the generated Go runtime bundle, and
`frontend/dist/` is ignored npm prepack output.
Release notes live under `.feluqa/releases/`; see
[releasing](releasing.md).
