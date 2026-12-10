// Package panel installs and configures panels in a Laravel for Go host.
//
// A Panel owns its prefix, packages, authentication, locales, and shell settings.
// New registers one or more panels with the host application. Request handling
// is implemented by private packages under panel/internal through injected host
// services.
//
// Pages and PageBuilder live in panel/page. Request context lives in
// panel/request. Concrete authoring builders live in panel/dsl/actions,
// panel/dsl/forms, panel/dsl/tables, panel/dsl/widgets, panel/dsl/layout,
// and panel/dsl/display; panel/dsl/wire owns the node contract and serialization.
// PageBuilder composes these builders and registers their named operations.
//
// Reusable schemas and algorithms belong to the top-level forms, tables,
// actions, schemas, widgets, and media packages. The DSL packages bind those
// concepts to a panel request. The frontend discovery path is panel/frontend.
package panel
