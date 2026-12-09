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

A panel defines its prefix, pages, signed-in user, login path, logout handler and gates. The host application remains responsible for authentication and authorization. Set `Registration` to a handler to add a built-in `/admin/register` page; the handler creates the host application's user using its model and password hasher. Feluqa validates the form and signs the new user in through Laravel's configured auth provider.

The same auth pages use `feluqa::layouts.simple-page`. Configure a centered or split layout and optional image/copy through `AuthPage`:

```go
AuthPage: &admin.AuthPageLayout{
    Layout:      "split",
    Image:       "/images/sign-in.webp",
    ImageAlt:    "A quiet workspace",
    Title:       "Welcome back",
    Description: "Sign in to continue to your workspace.",
},
```

```go
admin.New(&admin.Panel{
    Prefix:   "/admin",
    LoginPath: "/admin/login",
    Registration: func(r *web.Request, input admin.RegistrationInput) error {
        // Persist input.Name and input.Email; hash input.Password with the
        // application's configured hasher. Return validation errors as needed.
        return users.Create(r, input)
    },
})
```

Feluqa installs a default `/admin/dashboard` with a responsive stat-card row,
a chart of registered pages by navigation section, and a list of those pages.
It becomes the panel home unless `Home` is set. This overview uses real panel
configuration; it does not invent application revenue or user metrics. Set
`Dashboard` to replace it with a dashboard based on the host's own data. Compose
`Stat`, `Chart`, `Grid`, and `Section` nodes; the admin client renders them with
the panel's shadcn component system.

## Client

The module embeds its React client and serves it under `/vendor/feluqa-admin/`. The host app does not need to configure Vite for the panel. The client and Go package share Feluqa's Inertia page data and component protocol.

## Source and API

The Go doc comments are the API reference:

```sh
go doc go.feluqa.numerimondes.com/panels/admin
go doc go.feluqa.numerimondes.com/panels/admin Panel
go doc -all go.feluqa.numerimondes.com/panels/admin/admintest
```

The `skills/feluqa-admin` skill can be installed into a host app with `laravel skills:install`.
