# Frontend build and npm package

Feluqa's shared frontend package lives in `frontend/` and is published as
`@feluqa/frontend`. It provides the common React/Inertia runtime, UI SDK components, feature
renderers, and a Vite plugin for Feluqa implementations in Go, Rust, and future languages.
React, React DOM, Inertia, Vite, and Tailwind are app peers; Feluqa's UI SDK runtime is installed
with the package.

## App setup

Install the same version as the Go module after the npm release is available:

```sh
npm install @feluqa/frontend@0.3.0
```

Add the plugin to the app's Vite config:

```ts
import { defineConfig } from 'vite'
import feluqa from '@feluqa/frontend/vite'

export default defineConfig({
  plugins: [feluqa({ pages: 'resources/js/pages', modules: [], outDir: 'public/build' })],
})
```

Run `npm run build` from the app root. App pages take precedence over an enabled module page,
which takes precedence over a package-owned Feluqa page with the same component name. In this Go
repository, each catalog owner package owns its extensions under `<package>/frontend/` (for example,
`auth/frontend/pages`, `tables/frontend/features`, and `media/frontend/components`). CRM and ERP
own `modules/<name>/frontend/`. The root `package.json` in each catalog owner package contains standard npm
metadata and one `feluqa` object for catalog fields. Nested Go subpackages inherit their owner's
metadata and do not repeat `package.json`. The shared frontend prepack discovers owner directories
and copies their frontends to generated `dist/packages/`; no package-specific UI is authored in
`frontend/src/pages` or `frontend/src/modules`.

When the app root contains a Go `go.mod`, the plugin checks that its Feluqa Go version matches the
npm package. Other language implementations use the same plugin and runtime without a Go
toolchain. For a local Go checkout, the app may use `file:../feluqa/frontend` while the Go
workspace resolves `../feluqa`; replace those local links with the released Go module and npm
package for a standalone install.

## Backend language contract

The runtime is shared at the Inertia boundary: the backend returns the Inertia page component name
and serialized props, and Vite serves the manifest assets for that page. A Go, Rust, or other
Feluqa implementation can use this package when it emits the same component names, schema values,
validation errors, and effect payloads. The frontend does not inspect backend language or require a
Go embed file. Go's `panel` package is one asset-serving adapter; other implementations can serve
the same Vite manifest from their own HTTP runtime.

This shared protocol contract does not mean every language adapter has already been implemented
in this repository.

## Optional frontend features

The plugin scans package-owned `frontend/features/` directories and lazy-loads their chunks. By
default it enables available features; pass `features` to select a set explicitly. A feature with missing
optional peers fails with an install message when explicitly selected.

| Feature | Optional dependencies | Notes |
|---|---|---|
| `dates` | `react-day-picker`, `date-fns` | Calendar/date-picker UI. |
| `tables` | none | Sorting, search, pagination, row and bulk actions, and reorder use Feluqa's table renderer and UI SDK controls. |
| `media` | none | Media browser and upload field. |
| `richtext` | none | Rich-text display and editor for the serialized Feluqa shape. |
| `charts` | none | Native SVG renderer for the supported chart shapes. |

React, React DOM, Inertia React, Vite and Tailwind are required peers shared by the app and Feluqa;
UI SDK and small shell dependencies ship with `@feluqa/frontend`.

## Go asset handling

Feluqa checks `APP_BASE_PATH/public/build/.vite/manifest.json` at startup. If it exists, the panel
serves that Vite build directly; the application does not need a `go:embed` file or a `frontendBuild`
argument in `main` or bootstrap code. Without an app build, Feluqa serves its embedded default
bundle.

For HMR, run the app's `npm run dev`. The app's Go dev process receives `FELUQA_DEV=1` and Vite
uses `http://localhost:5173`. The dev server address is not written to a marker file. In a standalone production
deployment, publish `public/build` alongside the app binary and set `APP_BASE_PATH` to the app root
if the process starts from another working directory.

The shared React frontend serves Inertia-based Feluqa application surfaces across backend
languages. Simple content sites are a separate concern: the Go `site` package renders HTML with
`html/template`, so simple sites do not need this React package.

## Publish `@feluqa/frontend`

From the repository root, set the release version in `feluqa.json`, add the release notes, and run
the release recipe:

```sh
npm login
./feluqa-tools.sh recipe release:check
git tag vX.Y.Z
./feluqa-tools.sh recipe release:publish --dry-run
./feluqa-tools.sh recipe release:publish
```

The npm account must own or be a member of the `@feluqa` scope. npm requires public access
to be explicit on the first publication of a scoped package; direct publishing also requires
account two-factor authentication or an eligible granular token. The package `prepack` builds the
Vite plugin and includes canonical package-owned frontend files. Inspect the dry-run package contents
before publishing. Published name/version pairs cannot be reused, so use a new version for each
release. The recipe generates `.feluqa/timeline.json`; commit that file and deploy the website
through its hosting workflow after the Go release is tagged.
