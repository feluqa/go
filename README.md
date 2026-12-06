# Feluqa

Feluqa is a set of Go packages for applications built with Laravel for Go. The `feluqa` root package provides a small application entry point, while `components`, `config`, and `i18n` contain the implementations and remain importable on their own.

Feluqa `v0.2.x` targets Laravel for Go `v0.2.x`.

## Install

```sh
go get go.feluqa.numerimondes.com@v0.2.0
```

## Start an application

Keep the application's Laravel options in its own `bootstrap` package, then start it from `main.go`:

```go
package main

import (
	"app/bootstrap"
	feluqa "go.feluqa.numerimondes.com"
)

func main() {
	feluqa.Run(bootstrap.Options())
}
```

`Run` delegates to Laravel for Go's application runner. Application routes, middleware, database drivers, migrations, and services remain configured by the application.

## Packages

- `go.feluqa.numerimondes.com` — application runner and root-level helpers.
- `go.feluqa.numerimondes.com/components` — Go template component discovery and rendering helpers.
- `go.feluqa.numerimondes.com/config` — typed configuration tree and source merging.
- `go.feluqa.numerimondes.com/i18n` — locale context, translation helpers, and catalogs.

## License

Feluqa is licensed under the Eclipse Public License 2.0. See [LICENSE](LICENSE). Bundled icon assets may carry their own upstream terms.
