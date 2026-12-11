# Feluqa

Feluqa is an open-source framework for building back offices, internal tools, and business
applications. Go is the primary implementation. A shared Inertia and React frontend package is
designed to support this and future Feluqa implementations while each backend keeps its own
runtime and integration.

See [ABOUT.en.md](ABOUT.en.md) for the unified project vision, current implementation status,
product boundaries, and proposed repository naming. It distinguishes the shipped framework and
experimental CRM/ERP skeletons from the longer-term ERP, database creator, and visual app builder
direction.

This repository contains the Go implementation, built on Laravel for Go. Feluqa's frontend is
published separately as [`@feluqa/frontend`](https://www.npmjs.com/package/@feluqa/frontend). It
provides the shared Inertia page and component contract; Rust and other backend implementations
remain future or exploratory work until they are integrated.

Feluqa Go `v0.4.x` targets Laravel for Go `v0.3.x`. Their exact versions are tracked independently
in Go modules; `feluqa.json` declares the supported Laravel for Go series.

Package documentation is published at `feluqa.com/<package>/docs`, such as
[Feluqa Forms](https://feluqa.com/forms/docs).

## Install the Go implementation

```sh
go get feluqa.com@v0.4.0
```

```go
package main

import (
	"app/bootstrap"
	feluqa "feluqa.com"
)

func main() {
	feluqa.Run(bootstrap.Options())
}
```

## Shared frontend

Install [`@feluqa/frontend`](https://www.npmjs.com/package/@feluqa/frontend) in an application
that uses Feluqa's Inertia UI:

```sh
npm install @feluqa/frontend
```

```ts
import { defineConfig } from 'vite'
import feluqa from '@feluqa/frontend/vite'

export default defineConfig({
  plugins: [feluqa({ pages: 'resources/js/pages' })],
})
```

See [the frontend build guide](docs/frontend-build.md) for Vite, module page discovery, and
backend asset serving.

For an independently versioned extension example, see the [Feluqa Extension Demo](https://github.com/feluqa/extension-demo).

## Simple sites

Simple content sites can render HTML with their language's native template system. The Go `site`
package uses `html/template` and does not require React or the shared frontend package.

## Packages

The Go implementation is organized by concept: `panel`, `auth`, `forms`, `tables`, `actions`,
`schemas`, `data`, `notifications`, `widgets`, `media`, `mcp`, `platform`, and `support` packages.
`platform` detects runtime and hardware details for server and desktop apps. ERP is maintained separately and owns the experimental CRM plugin.

## License

Feluqa is licensed under the Eclipse Public License 2.0. See [LICENSE](LICENSE). Bundled icon
assets may carry their own upstream terms.

## Dependency security

For frontend work, use Node.js `26.15.0` from `.nvmrc` and npm `12.2.3`. Install Node with your
preferred version manager, then run `npm install --global npm@12.2.3`.

Review [WARNINGS.md](WARNINGS.md) and run `make security` before publishing. The release check needs
current npm registry advisory data; an unavailable audit is reported as unverified and fails the
strict check. A clean advisory audit does not prove that third-party code is benign.

## Contributor recipes

Install the separate `feluqa-framework` contributor CLI and run these commands from the framework root:

```sh
feluqa-framework
feluqa-framework recipe
feluqa-framework recipe verify
feluqa-framework recipe release:check
feluqa-framework recipe release:publish --dry-run
```

`recipe release:check` validates the Go and frontend code, checks the npm security report,
checks the active Node/npm versions against the project pins, builds the frontend into a scratch
directory, and regenerates the release timeline. If versions differ, it reports the required and
active versions and exits; select the required versions with your Node version manager, then rerun.
`recipe release:publish` repeats those checks, inspects the npm tarball, then publishes
`@feluqa/frontend`. Use `recipe release:publish --dry-run` to stop before publication. Generated timeline
files are written to `.feluqa/`; this repository has no website deployment command.
