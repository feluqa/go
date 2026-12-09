# @feluqa/frontend

The shared React and Inertia frontend for Feluqa implementations in Go, Rust, and other
languages. It provides a language-neutral page runtime, UI SDK components, feature renderers,
and one Vite plugin for compiling application pages together with Feluqa pages.

## Install

```sh
npm install @feluqa/frontend
```

The consuming app supplies React, React DOM, Inertia React, Vite, and Tailwind as peer
dependencies. Feluqa's common UI SDK dependencies are installed with this package. Optional
features are included only when their dependencies are available or when enabled explicitly.

## Build with Vite

```ts
import { defineConfig } from 'vite'
import feluqa from '@feluqa/frontend/vite'

export default defineConfig({
  plugins: [feluqa({ pages: 'resources/js/pages', modules: ['crm'] })],
})
```

Run `vite` or `vite build` from the application root. App pages override module pages, which
override built-in Feluqa pages with the same component name. Module pages are authored in their
own language package under `modules/<name>/frontend/pages/` and included in the npm package when
Feluqa is packed.

The Vite plugin does not require Go. When the app root contains `go.mod`, it also checks that the
Go module version matches this package version; other language implementations use the same
frontend runtime without a Go toolchain.

## Backend contract

The runtime consumes Inertia page data and Feluqa's serialized component names and props. A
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

The npm package version follows the Feluqa release version. For release steps, see
[`../docs/releasing.md`](../docs/releasing.md).
