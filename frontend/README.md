# @feluqa/frontend

The shared React and Inertia frontend for Feluqa implementations in Go, Rust, and other
languages. It provides a language-neutral page runtime, shared UI SDK components, and one Vite
plugin that compiles declared frontend extensions with application pages.

## Install

```sh
npm install @feluqa/frontend
```

The consuming app supplies React, React DOM, Inertia React, Vite, and Tailwind as peer
dependencies. Feluqa's common UI SDK dependencies are installed with this package. Optional
features are included only when their dependencies are available or when enabled explicitly.

| Feature | Optional dependencies |
|---|---|
| `dates` | `react-day-picker`, `date-fns` |
| `tables` | none |
| `media` | none |
| `richtext` | none |
| `charts` | none |

## Build with Vite

```ts
import { defineConfig } from 'vite'
import feluqa from '@feluqa/frontend/vite'

export default defineConfig({
  plugins: [feluqa({ pages: 'resources/js/pages', inertiaContract: 1 })],
})
```

Run `vite` or `vite build` from the application root. App pages override enabled
module pages with the same component name. Include a module in the source
manifest under an ID such as `modules/crm` before enabling it in Vite.

The plugin uses the source manifest bundled in a published npm package. To
compose a separate release or use additional sources, pass
`sourceManifest: 'frontend-sources.json'` to the Vite plugin. The manifest
contains `inertiaContract` and `extensions`, an array of entries with an `id`
and a source `root` relative to the manifest. Each source root can supply
`pages/`, `features/`, and `styles/index.css`.

For release packaging, set `FELUQA_FRONTEND_SOURCES` to the manifest of the
staged source input before running `npm pack`. The framework checkout ships
a default `sources.json` that lists its checked-in sources. A detached build
can use an artifact with the same manifest and source directories instead.
See [the release warning](WARNING.md).

## Backend contract

Declare `inertiaContract: 1` in the Vite options for apps using Feluqa contract
version 1. Vite rejects a different version without invoking Go. The runtime
consumes Inertia page data and Feluqa's serialized component names and props. A
language implementation can use the shared runtime by emitting that contract and pointing its
asset server at the Vite manifest. React page rendering is independent of how the backend is
implemented.

Simple content sites do not need this package. They can render HTML with their language's native
template system; for example, the Feluqa Go `site` package uses Go's `html/template`.

## Publish

From this directory, inspect the package with `npm pack --dry-run`, then publish a new version:

```sh
npm publish --access public
```

The Inertia contract version is independent of the npm and framework release numbers. For release steps, see
[`../docs/releasing.md`](../docs/releasing.md).
