# Package development

Feluqa packages own code and resources for one concept. A package may keep views, frontend pages,
components, templates, commands, routes, handlers, models, migrations, or policies beside its Go
implementation. Add subdirectories only when they clarify a real ownership boundary. Keep frontend
extensions under the owning package's `frontend/`; `@feluqa/frontend` discovers and packages them.
The separate ERP module owns its CRM and other business features. Simple sites can use `html/template`
through `site` without installing the React runtime.

Catalogued package roots have one npm-standard `package.json`. npm fields such as `name` and
`description` stay at the top level; Feluqa catalog data lives under `feluqa`:

```json
{
  "name": "@feluqa/billing",
  "description": "Billing capabilities for Feluqa.",
  "feluqa": {
    "id": "billing",
    "name": "Billing",
    "description": "Billing capabilities.",
    "icon": "lucide:receipt",
    "status": "experimental",
    "type": {
      "kind": "package",
      "target": "server",
      "category": "erp",
      "layer": 5
    },
    "dependsOn": []
  }
}
```

Do not repeat the repository release version or license in owner manifests. Nested Go implementation
packages inherit their nearest catalog owner's metadata and need a `doc.go`, not another manifest.
Module-to-module imports require the imported module ID in `feluqa.dependsOn`.

## Lifecycle resources

A Go package that contributes application resources exposes a `Provider() feluqa.Package`. Its
`Register(*feluqa.Registrar)` method registers only the resources that package owns, such as
commands, migrations, routes, services, events, handlers, or schedules. Feluqa's host includes
first-party providers automatically. Feluqa applications use `feluqa.Options.Packages`. Applications that start Laravel directly use
Laravel options instead.

## Go extensions

`go.mod` and `go.sum` are the only source of Go module paths and versions. An extension module's root
`package.json` declares a Feluqa ID and capabilities, while the consuming app opts into an ID under
the relevant nested Feluqa key:

```json
{
  "feluqa": {
    "crm": ["billing"]
  }
}
```

The extension root exports the conventional `New() sdk.Extension`. The extension implements
`ID()` and `Register(*feluqa.Registrar)` to satisfy Feluqa's `Package` contract. Its provider can then add package-owned
commands, migrations, routes, services, and other lifecycle contributions.

Adding a Go requirement alone does not compile the extension into an application. Add the module
with `go get`, select its Feluqa ID in the app's package metadata, and add a generator directive to
an application Go file:

```go
//go:generate go run feluqa.com/sdk/cmd/feluqa-gen -output zz_feluqa_extensions_gen.go
```

Then run `go generate ./...` and build. The generator reads direct modules and module directories
from Go tooling, matches their root `package.json` Feluqa IDs, derives import paths from each
module's `go.mod`, and emits deterministic static imports and registrations for selected IDs. It
rejects missing modules and duplicate IDs. Its `-check` mode rejects missing or stale generated
output. Those imports place extensions
in the compile graph; no Go import path or duplicate Go dependency list belongs in npm metadata.
Do not use dynamic Go plugins or extension-owned `init` functions for discovery.

`make check` verifies the generated registry with the generator's `-check` mode. Run
`go generate ./...` after changing the selected extension set.


## Reference extension

The standalone [Feluqa Extension Demo](https://github.com/feluqa/extension-demo) shows a complete module manifest, static SDK registration, and a Feluqa console command. It is maintained outside this framework repository so application authors can consume it as a normal Go module.
