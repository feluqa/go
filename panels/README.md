# Feluqa Panels

Admin panels for Laravel for Go. Go code defines panels, pages, tables, forms, actions and access rules. The panel serves its bundled React client over Inertia, so an application can use it without adding a separate frontend build.

## Module

```sh
go get go.feluqa.numerimondes.com/panels@latest
```

| Import | Purpose |
|---|---|
| `go.feluqa.numerimondes.com/panels/admin` | Panel DSL, forms, tables, actions and package registration |
| `go.feluqa.numerimondes.com/panels/admin/mcp` | MCP interface for panel capabilities |
| `go.feluqa.numerimondes.com/panels/admin/admintest` | Helpers for panel feature tests |
| `go.feluqa.numerimondes.com/panels/enum` | Enum labels and colors |

## Register a panel

```go
import (
    laravel "go.laravel.com"
    "go.feluqa.numerimondes.com/panels/admin"
)

return laravel.Options{
    Packages: []laravel.Package{
        admin.New(panel.Admin()),
    },
}
```

A panel defines its prefix, pages, signed-in user, login path, logout handler and gates. The host application remains responsible for authentication and authorization.

## Client

The module embeds a prebuilt React client and serves it under `/vendor/tbtop-admin/`. The app does not need to configure Vite for the panel. The client bundle and its `tbtop` wire identifiers are retained from the upstream implementation; the Go API is exposed under Feluqa's module namespace.

## Source and API

The Go doc comments are the API reference:

```sh
go doc go.feluqa.numerimondes.com/panels/admin
go doc go.feluqa.numerimondes.com/panels/admin Panel
go doc -all go.feluqa.numerimondes.com/panels/admin/admintest
```

The `skills/feluqa-admin` skill can be installed into a host app with `laravel skills:install`.
