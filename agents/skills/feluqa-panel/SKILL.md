---
name: feluqa-panel
description: Designs and builds multi-panel Feluqa applications in Go with panel providers, shared resources, clusters, standalone pages, widgets, policies, actions, and schemas. Use when changing panel architecture or scaffolding a resource.
---

# Feluqa Panels

Before editing Feluqa, read [`../../../RULES.md`](../../../RULES.md). It is binding. In host applications, read their `AGENTS.md` and follow their local conventions too.

## Read the installed API

The installed module documentation is authoritative. Inspect it before writing panel code:

```sh
go doc go.feluqa.numerimondes.com/panel
go doc go.feluqa.numerimondes.com/panel Panel
go doc go.feluqa.numerimondes.com/panel PageBuilder
go doc -all go.feluqa.numerimondes.com/testkit
```

The Feluqa source module and runnable examples can be located with:

```sh
.agents/skills/feluqa-panel/scripts/source-path.sh
```

Feluqa has its own Go API. The current panel package centers on `Panel`, `Page`, and `PageBuilder`; verify every proposed `Resource`, `Cluster`, action, or schema API against the installed version before using it.

## Directory convention

Keep application panel code under `panels/`. Never add a vague top-level `panel/` directory or a generic `panel.go` provider. Use explicit provider names and keep reusable resources independent of a specific panel:

```text
panels/
├── registry.go
├── providers/
│   └── <panel_id>_panel.go
├── clusters/
│   └── <cluster>/
│       ├── <cluster>_cluster.go
│       └── pages/
├── pages/
├── widgets/
└── resources/
    └── <plural_entity>/
        ├── <singular>_resource.go
        ├── policy.go
        ├── actions/
        ├── pages/
        ├── relation_managers/
        ├── schemas/
        ├── tables/
        └── widgets/
```

A resource may be registered by multiple providers. Keep panel identity, URL prefix, and panel-specific access policy in the provider's registration/configuration. Do not bake a panel ID or prefix into shared resource code. If the installed API has no resource abstraction, compose reusable `Page` values and builders using the actual API rather than inventing one.

## Responsibilities

- Providers wire the panel ID, prefix, brand, driver, caller resolution, auth, gates, clusters, standalone pages, and resources supported by the installed API.
- Schemas define typed inputs and form or read-only display builders.
- Tables define columns, sorting, search, filters, empty states, and row or bulk actions. Scope queries so rows, counts, tabs, exports, and actions share one data boundary.
- Actions own normalization, validation, authorization, and persistence. Keep raw mutations out of page and table composition.
- Policies centralize access checks against the authenticated caller. UI visibility is not authorization.
- Pages compose schemas, tables, and actions into routes and remain thin.
- Clusters group related pages and navigation when supported by the host application's routing model.

## Scaffolding

Run `scripts/scaffold-resource.sh <singular_snake> <plural_snake> [panel_id]` from the host application's module root. Review every generated file against the installed Feluqa API and the host's model and authorization conventions before implementing behavior. This script generates package skeletons only; it does not guess application-specific model fields or framework APIs.

## Code and verification

Use ASCII English in Go identifiers, strings, and comments. Test resource endpoints, gates, and validation with `go.feluqa.numerimondes.com/testkit`. Follow host repository test and build instructions.
