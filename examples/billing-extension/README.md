# Billing extension example

This is a minimal third-party Go module that contributes a Laravel command. Its Feluqa identity
and CRM capability live under `package.json`'s `feluqa` key; its Go module path and version live
only in `go.mod`.

In a consuming app, add the module with `go get`, select `billing` in `feluqa.crm`, add the
`feluqa-gen` `go:generate` directive to the app package, then run `go generate ./...`. The generated
static import registers the extension through `sdk` so `feluqa.Run` adds its `billing:status`
command to Laravel's package lifecycle.
