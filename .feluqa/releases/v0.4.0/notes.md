# Feluqa Go 0.4.0

Feluqa Go 0.4.0 makes Feluqa the application-facing API for host options,
commands, arguments, package registration, routes, and console facilities.
The public names preserve Laravel Go type identity, while the framework keeps
Laravel Go as its runtime foundation.

The web and console starter kits, framework CLI, application CLI, and billing
extension example use `feluqa.Options`, `feluqa.Command`, and
`feluqa.com/console`. Applications should update framework dependencies to
`feluqa.com v0.4.0` before adopting these names.

This is a breaking release for application code that referred directly to
Laravel Go types for Feluqa boot and command registration. The compatible
Laravel Go series remains `v0.3`.
