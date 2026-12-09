---
name: feluqa-panel
description: Builds Feluqa panels in Go from the installed module's documentation. Use when changing panel pages, forms, tables, actions, Vite modules, plugins, auth integration, or testkit tests.
---

# Feluqa panel

Before editing the repository, read [`../../../RULES.md`](../../../RULES.md). It is binding.

## Read the installed API

The installed version's Go documentation is the API reference. Read it before using or changing a
panel API:

```sh
go doc go.feluqa.numerimondes.com/panel
go doc go.feluqa.numerimondes.com/panel Panel
go doc -all go.feluqa.numerimondes.com/testkit
```

The module's source and runnable examples are available from its repository directory:

```sh
.agents/skills/feluqa-panel/scripts/source-path.sh
```

| Need | Where |
|---|---|
| Pages, forms, tables, actions | `go doc go.feluqa.numerimondes.com/panel S` and the builder docs |
| Auth flows and verification | `go doc go.feluqa.numerimondes.com/auth` |
| Agent protocol | `go doc go.feluqa.numerimondes.com/mcp` |
| Test helpers | `go doc -all go.feluqa.numerimondes.com/testkit` |
| Shared frontend and Vite | `docs/frontend-build.md` and `@feluqa/frontend` README |
| Simple HTML sites | `docs/views.md` |

## Concepts

- **Panel** assembles pages, routes, plugins, user access and the Inertia integration.
- **S** is the page builder for fields, layouts, forms, tables, actions and widgets.
- **Flow** is an auth package workflow; apps customize it through `.Auth(...)`.
- **Outcome** is a handler result such as effects or a redirect.
- **Plugin** registers module resources before all plugins boot.
- **Frontend** uses the shared Vite runtime. App pages override enabled module pages, which override Feluqa pages.
- **Site** renders simple content through Go `html/template`; it is independent from the React frontend.

## Practices

- Typed forms use the JSON field names declared by their input types.
- Server-side validation remains authoritative; client validation is immediate feedback.
- Scope table queries so rows, counts, tabs, exports and actions share the same data boundary.
- Test pages with `testkit`; tests should exercise the real endpoints, gates and validation.
- Keep module pages, components, hooks and styles inside `modules/<name>/frontend/`.
- This skill is installed by `skills:install`; rerun the installer after upgrading the Go module.
