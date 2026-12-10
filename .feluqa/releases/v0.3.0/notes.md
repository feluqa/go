# Feluqa Go 0.3.0

Feluqa Go 0.3.0 is a breaking restructuring release built against Laravel for Go series
`v0.3`. The exact Laravel for Go version remains independently controlled by `go.mod`.

The Go code is organized into focused packages for schemas, data, forms, tables, actions,
notifications, widgets, media, authentication, and panel assembly. The former `panels` module
and `admin` package are removed; applications use the single module
`go.feluqa.numerimondes.com` and import `go.feluqa.numerimondes.com/panel`.

The shared frontend is published as [`@feluqa/frontend`](https://www.npmjs.com/package/@feluqa/frontend).
Its Vite plugin resolves app pages before module pages and Feluqa pages. Apps can use the same
frontend contract from Go, Rust, and future language implementations. Simple Go content sites
continue to use the `site` package and native `html/template` rendering.

Authentication pages are schema-driven and configured through the `auth` package and
`Panel.Auth(...)`. The old client plugin and frontend build APIs (`Client`, `ClientPlugins`,
`ExposeViews`, and `frontend:build`) have been removed without compatibility wrappers.

CRM and ERP are plugin extension points only; this release adds no business logic for either.
