# About Feluqa

Feluqa is an open-source project for building, operating, and extending business
software. Its long-term direction is a coherent family of self-hostable
products: a framework, an ERP with CRM capabilities, a database and schema
builder, and a visual application builder for internal tools.

The goal is to make serious business software easier to shape around the way an
organization works, while keeping its data and deployment under that
organization's control. Feluqa should remain useful to developers who build
custom applications and approachable to teams who need to compose their own
tools. The products are intended to be free and open source. The current Go
repository is licensed under the Eclipse Public License 2.0; see [LICENSE](LICENSE).

This document separates the current implementation from the product direction.
The product vision is broader than what the code currently ships.

## The Feluqa name and domain

Feluqa is the project and product-family name. The one public website is
[feluqa.com](https://feluqa.com/). It is the canonical home for product
information, documentation, downloads, and links to source repositories.
Use the apex domain as the canonical URL; `www.feluqa.com` should redirect to
it. A future Go vanity-import endpoint is a technical resolver, not a second
website.

The Go implementation currently lives in the GitHub repository `feluqa/go` and
uses the Go module path `go.feluqa.numerimondes.com`. These are current
implementation identifiers, not a requirement for the future repository
layout. Renaming the GitHub repository or changing a Go module path is a
breaking migration: import paths, release tags, documentation, package
metadata, and downstream applications must move together. The website domain
does not change those identifiers by itself.

## Product direction

### Feluqa Framework

The framework provides the foundations for back offices, internal tools, and
business applications: application wiring, authentication integration, forms,
tables, actions, notifications, media, permissions, page composition, and a
shared frontend contract. Packages should have clear ownership and dependency
direction so applications can use the capabilities they need without making
the framework a collection of unrelated features.

The current Go framework is the primary implementation. It is built on Laravel
for Go and uses Go's package and module system. The frontend is distributed as
the separate npm package `@feluqa/frontend` and is designed to be shared by Go,
Rust, and future Feluqa implementations that honor the same page and component
contract.

### Feluqa ERP

The ERP is the business application product. CRM belongs inside the ERP as its
customer and relationship-management capability; the intended product map does
not treat CRM as a separate top-level product or repository. Other ERP areas
can be added as cohesive modules when their workflows and data contracts are
understood.

The ERP should be suitable for self-hosting and should let organizations keep
control of their business data. It should support modular business workflows
without requiring every installation to adopt one fixed, all-or-nothing
application shape.

### Feluqa Database

The database product direction is a visual database and schema creator. A user
should be able to describe entities, fields, relationships, validation, and
access rules, inspect the resulting model, and evolve it through reviewable
schema changes. The database product should use the framework's contracts
where that creates real reuse, while remaining a distinct product concern from
the ERP user interface.

### Feluqa Studio

The visual application-builder direction is a tool for creating internal
applications from data, forms, views, and workflows. It is in the broad family
of tools such as Budibase and Retool, with self-hosting, source ownership, and
the ability to extend applications in code as core design goals. The name
"Studio" is a working product name, not a finalized repository or legal
trademark decision.

## Repository and package naming

Repositories should represent products or independently released foundations,
not individual features. Go packages inside a repository should represent
cohesive concepts and obey clear import boundaries. A proposed GitHub
organization layout is:

| Repository | Responsibility | Status |
| --- | --- | --- |
| `feluqa/framework` | Framework source, Go packages, and framework documentation | Proposed successor name for the current `feluqa/go` repository |
| `feluqa/cli` | The installable `feluqa` developer command | Proposed; must be isolated from the production Go module |
| `feluqa/feluqa` | Versioned application scaffold downloaded by `feluqa new <project-name>` | Proposed starter repository |
| `feluqa/erp` | ERP application and its CRM and other business modules | Product direction; currently only an experimental module skeleton exists in this repository |
| `feluqa/database` | Visual schema and database-design product, if it becomes independently releasable | Future proposal |
| `feluqa/studio` | Visual internal-application builder, if it becomes independently releasable | Future proposal |
| `@feluqa/frontend` | Shared React, Inertia, UI SDK, and Vite tooling | Existing published npm package |

The first two repository names match the intended framework/product boundary.
They are a naming proposal, not a claim that those repositories already exist.
The framework should be split from a product only when the product has its own
release lifecycle, documentation, deployment needs, and contributor workflow.
Until then, a well-bounded module in the framework repository is simpler than
prematurely distributing code across repositories.

CRM remains an ERP capability even if its source is organized in an ERP module
or its own package. A package boundary is not automatically a separate product
or repository. Likewise, the database creator and Studio should share
framework contracts where useful without being forced into the ERP repository
if their product and release cycles differ.

If the framework repository is renamed, a clean Go import namespace could use
the feluqa.com domain, for example `feluqa.com/go/framework`, after Go
vanity-import metadata, redirects, releases, and a migration plan are ready.
That technical endpoint would resolve Go imports; it would not create another
public website. Until the migration is deliberately completed, the current
module path remains authoritative for Go consumers.

## Developer experience and tooling

Feluqa should have one CLI named `feluqa`, used by application developers and
Feluqa contributors. It replaces the need for a separate permanent
`feluqa-tools.sh` interface. Its first application workflow is
`feluqa new <project-name>`, which downloads a tagged scaffold from
`feluqa/feluqa`, then gives the developer a clear next step. Other commands can
cover `doctor`, `dev`, generators, schema checks, build workflows, architecture
scans, manifests, verification, and release publishing.

The CLI should resolve a published scaffold version, avoid cloning an
unreviewed moving branch by default, and leave the generated application under
the developer's control. `doctor` can detect OS and toolchain requirements and
offer exact remediation commands. Tool installation should be an explicit
user action; a diagnostic must not silently download runtimes or alter shell
configuration.

Developer tooling, scaffolding, local environment setup, code generation, and
maintenance utilities must stay out of production host dependencies and
binaries. The preferred boundary is a dedicated Go module and repository for
the installable CLI, with its own dependency file. `feluqa-tools.sh` currently
launches repository maintenance commands, but is transitional and should be
retired once those workflows are available through `feluqa`. Its current Go
implementation lives in the framework root module under
`internal/commands`; that is existing structure, not proof that the tooling
isolation rule has been fully applied. Migrate the implementation and its
maintenance workflows into the isolated CLI module before removing the shell
launcher. Do not add DX-only third-party modules to the framework's root
`go.mod`, do not use side-effectful `init` functions, and keep a BuildGuard
check on the actual host dependency targets.

## Runtime tracing

The framework should provide a small optional `trace` package that wraps the
Go standard library's `runtime/trace` APIs. Its purpose is to make tasks,
regions, and structured trace logs easy to add to framework and application
operations, with a FlightRecorder wrapper available on supported Go versions.
It should not introduce third-party dependencies, start recording during
package initialization, or enable tracing automatically in production. The
application explicitly controls recording and where trace data is written;
the standard `go tool trace` can inspect the resulting trace. This is a
framework observability package, not a developer-tooling package.

## Application boot configuration

An application should be able to see its enabled top-level features in its
`main.go`. A named Go configuration is clearer than positional booleans, and
keeping this decision out of `bootstrap/app.go` avoids scattering activation
across bootstrap and configuration files.

There is an important boundary: if the root `feluqa.Run` implementation imports
concrete `site`, `panel`, `auth`, `media`, and `permissions` packages and
constructs them behind boolean flags, those packages remain compile-time
dependencies of the framework. A false flag can prevent registration, but
cannot make those imports disappear from the dependency graph or binary.
Likewise, `Panel` is a presentation and routing feature, not the same thing as
CRM or ERP. Authentication, media, and permissions can be useful outside a
panel and should not be unconditionally enabled or disabled by one panel flag.

The preferred design is one explicit boot call in `main.go` that combines
framework options with the feature providers the application chose. The root
`Run` function should assemble generic Laravel package providers, not import
and instantiate every concrete product feature. Site and panel providers can
be included independently; providers own their migrations and services.
Business modules such as CRM/ERP remain a separate explicit choice. If
`Features{Site, Panel bool}` is retained for readability, its contract must say
that flags govern registration only and must not imply compile-time removal or
automatically pull in unrelated business packages.

## ERP technical direction

The ERP should begin with the data and transaction contract rather than with a
large set of screens or an ORM that decides the model for every product.
These are architectural goals to validate incrementally; they are not all
implemented in the current repository.

### Identity, tenancy, and authorization

The system needs explicit actors and scopes: people, service accounts, and
agents acting in a tenant or workspace. Authorization should combine
role-based access with contextual policy checks where required. Every
operation should have a clear actor, tenant, requested capability, and audit
context.

### Declarative schema registry

A canonical schema format should describe entities, fields, relations,
validation, indexes, access policies, and lifecycle hooks. The registry should
be versioned, validated, and checksummed. Compilers can then derive database
DDL, runtime types and validators, policy inputs, and audit behavior from the
same source rather than maintaining competing definitions.

Schema evolution should produce a reviewable migration plan. Applying a
generated migration must be explicit, observable, and recoverable where the
underlying database permits it.

### Transactional writes and event delivery

Business changes should be committed transactionally with the records that
describe them. An outbox should record events in the same transaction, then
publish them for integrations, synchronization, live updates, and analytics.
An append-only audit history should identify the actor and tenant, operation,
entity, correlation context, and relevant before/after digests. Idempotency
keys should make retried requests safe, especially for automation and agents.

### Storage backends

The intended backend choices include SQLite, PostgreSQL, and MySQL for
transactional application data, with ClickHouse as an analytical destination
for event-derived data, telemetry, and reporting. Backend support should be
implemented and tested per capability rather than advertised as a universal
SQL abstraction.

SQLite is a useful option for local, edge, single-organization, and
file-oriented deployments. PostgreSQL and MySQL provide server database
options for concurrent deployments. ClickHouse is an analytical store, not a
drop-in transactional replacement for those databases: feed it through the
outbox or another explicit replication path instead of assuming ordinary
relational update and constraint behavior.

Storage routing should distinguish transactional workloads (OLTP) from
analytical workloads (OLAP). Tenant-level isolation and storage placement
should be explicit, configurable, and exportable.

SQLite is a strong fit for local, edge, and smaller self-hosted installations.
One deployment option is a database file per tenant or module, with foreign
keys enabled and WAL mode where appropriate; SQLite still has a single-writer
concurrency model that the application must respect. PostgreSQL and MySQL are
server database options for higher-concurrency deployments. The design should
not promise that all three have identical behavior just because they share a
driver interface.

### Candidate foundational records

The following record families are a starting point for design discussions,
not a frozen schema or implemented migration set:

| Record | Purpose | Example data |
| --- | --- | --- |
| `tenants` | Organization, workspace, or cabinet boundary | ID, slug, storage driver reference, status |
| `principals` | Human, service, or agent identity within a tenant | ID, tenant, actor kind, scopes |
| `schema_versions` | Declared and compiled schema history | Tenant, module, version, checksum, DDL digest |
| `entities` or generated tables | Business records defined by the schema registry | Tenant, schema version, data, selected indexed fields |
| `audit_log` | Append-only record of sensitive and business changes | Tenant, actor, action, entity, before/after digests, timestamp |
| `outbox_events` | Durable events to publish after commit | Tenant, topic, payload, publication state |
| `idempotency_keys` | Safe retries for HTTP, integrations, and agents | Tenant, key, request digest, response, expiry |
| `journal_entries` | ERP accounting or commitment journal header | Tenant, posting date, status, reference |
| `journal_lines` | Debit and credit lines belonging to an entry | Entry, account code, debit, credit, currency |

These concepts may become generated domain tables or internal framework
records after the schema and tenancy model are validated. The choice between
JSON-backed records and generated relational tables should be made per query,
integrity, indexing, and migration requirements rather than by a universal
rule.

### Incremental prototype

A practical first vertical slice is one CRM deals workflow and one simplified
billing invoice workflow inside the ERP boundary. Compile the declarative
schema to SQLite and PostgreSQL first, and produce a reviewable migration diff.
Add audit records and idempotency before enabling agent writes. Start the agent
with read and draft operations; require a person to review and validate a
draft before posting an accounting or other sensitive change. This sequence
tests the core data contract before investing in a broad set of screens.

### Agentic-first operations

Agents should use typed operations derived from the same schema and policy
contracts as the application. They should not receive unrestricted SQL or
implicit access to every tenant. Operations should support dry runs,
idempotency, actor attribution, correlation IDs, and human approval for
sensitive writes. Read, draft, and commit permissions should be separable so an
agent can prepare work for review without silently posting it.

## Architecture principles

Feluqa's architecture is guided by separation of concerns, SOLID, and KISS:

- **Single Responsibility:** each package, module, and service has a focused
  reason to change.
- **Open for extension:** new fields, actions, renderers, drivers, and product
  modules use deliberate extension points.
- **Substitutability:** implementations of a documented contract can be
  exchanged without surprising callers.
- **Interface segregation:** contracts expose only the operations a consumer
  needs.
- **Dependency inversion:** high-level product behavior depends on stable
  contracts rather than transport or storage details.
- **Keep it simple:** use direct ownership and avoid both god packages and
  packages that exist only to reduce file counts.

Dependency direction matters more than the number of directories. Lower-level
contracts should not import application assembly or optional products. The
framework assembles its packages; products build on framework APIs; shared
frontend components follow a stable page and component contract. A package can
have subdirectories when they clarify separate responsibilities, but a folder
layout alone does not create a software boundary.

## Current implementation

This repository is the Go implementation, currently at version `0.3.0` and
using Go `1.27.5`. It targets Laravel for Go series `v0.3`. The exact Go
requirements and Laravel compatibility are declared in `go.mod` and
`feluqa.json`.

The catalogued Go package areas are:

| Layer | Packages and role |
| --- | --- |
| 0 | `support` (shared low-level types and safety policies), `platform` (runtime OS and hardware inspection), `sdk` (extension contracts), `config` (configuration), `i18n` (localization), `permissions` (permission services), `frontend` (shared frontend build/runtime contract), `agents/skills` (embedded agent skills), `site` (simple HTML content sites) |
| 1 | `schemas` (shared schema and condition values), `data` (queries and persistence drivers) |
| 2 | `forms` (field schemas and validation), `tables` (table contracts), `actions` (action outcomes and handlers), `notifications` (notification contracts), `widgets` (dashboard values), `media` (uploads and library), `auth` (authentication flows) |
| 3 | `mcp` (Model Context Protocol access to application resources) |
| 4 | `panel` (application panel assembly and HTTP integration), `testkit` (application testing helpers) |
| 5 | `modules/common` (shared optional-module foundations), `modules/crm` (experimental CRM module), `modules/erp` (experimental ERP module) |
| 6 | Root `feluqa` package (application entry point and framework wiring) |

There are also an example billing extension and internal end-to-end test
application; they are not product packages. The root package catalog and
package manifests remain the source for the exact package list and metadata.

The CRM and ERP packages are experimental skeletons, not complete business
applications. The product direction described above is a roadmap, not a claim
that multi-tenant ERP, database compilation, multi-backend routing, or agentic
write workflows already ship.

### Frontend and application rendering

`@feluqa/frontend` is the shared npm package. It provides the React and Inertia
runtime integration, UI SDK integration, package-owned frontend discovery,
Vite tooling, and shared components. Package and module frontend sources live
with the Go concept that owns them and are assembled during the frontend
package build. React is not mandatory for every Feluqa application: simple
content sites can use their language's native templates. The Go `site` package
uses `html/template`.

The current frontend toolchain is defined by the repository manifests and
version files. At the time this document was written, the repository pins
Node.js `26.15.0` and npm `12.2.3`; React, TypeScript, Inertia, Vite, and
Tailwind versions are maintained in `frontend/package.json` and its lockfile.
These pins are implementation details and may change independently from Go
module releases.

The current public technology summary identifies Go `1.27`, React `19`,
TypeScript `6`, Inertia.js `3`, Vite `8`, Tailwind CSS `4`, and npm `12.2.3`.
The repository's Go modules currently declare Go `1.27.5`; the website's
rounded Go version and the module's exact minimum are different forms of
version display. Rust is under consideration for selected CRM-related
components when measured performance or memory-safety needs justify it. Rust
is not a required contributor skill and is not currently integrated into the
Go application.

### Current public positioning

The existing project website describes Feluqa as a Go-first framework with a
shared React frontend and lists CRM as an optional module and ERP as a possible
future product. That copy reflects the current early implementation, where
the CRM and ERP modules are skeletons. As the ERP direction is implemented,
public product language should make clear that CRM is part of ERP, while the
framework remains the shared foundation. The product roadmap must not be
presented as shipped capability.

## Contributors and development

Feluqa is in active development and breaking changes are expected. Go is the
primary implementation language. React and TypeScript are used for the shared
frontend. Rust is exploratory for selected components only; it is not a
currently integrated backend and is not required for contribution.

Before changing a package, read its `README.md`, `package.json`, and relevant
architecture documentation. Keep imports within the documented layer rules,
add focused tests for behavior changes, and describe breaking changes. The
current repository uses `feluqa-tools.sh` for contributor and release checks;
the unified CLI is intended to replace it. See [README.md](README.md), [package
development](docs/package-development.md), and [release documentation](docs/releasing.md).

The public Go source repository is currently `feluqa/go`. Contributions are
made as GitHub pull requests against that repository's `main` branch. The
project site and repository may evolve toward the product layout proposed
above, but contributors should use the current repository and module paths
until an announced migration is complete.

### Getting started with the current Go implementation

Install the current published Go module with:

```sh
go get go.feluqa.numerimondes.com@v0.3.0
```

The application entry point is `feluqa.Run`, with application options supplied
by the host application's bootstrap package:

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

Applications using the shared frontend install `@feluqa/frontend` and use its
Vite plugin. The app's page directory remains app-owned:

```sh
npm install @feluqa/frontend
```

```ts
import { defineConfig } from 'vite'
import feluqa from '@feluqa/frontend/vite'

export default defineConfig({
  plugins: [feluqa({ pages: 'resources/js/pages' })],
})
```

The frontend build guide describes page discovery and backend asset serving.
Simple sites can instead use the Go `site` package and `html/template` without
React, Inertia, or the shared frontend runtime.

### Contributor workflow and release checks

Contributors should read the repository README and package instructions, check
issues for related work, make a focused change, and explain behavior changes
and breaking changes in their pull request. The current repository accepts
pull requests against `main`. Go tests, frontend type checking, and frontend
smoke checks are part of the documented review gate.

The current repository workflow launcher is `feluqa-tools.sh`:

```sh
./feluqa-tools.sh
./feluqa-tools.sh recipe
./feluqa-tools.sh recipe verify
./feluqa-tools.sh recipe release:check
./feluqa-tools.sh recipe release:publish --dry-run
```

The release check validates Go and frontend code, checks npm security data and
the pinned Node/npm versions, builds the frontend in a scratch location, and
regenerates the release timeline. Publishing also inspects the npm tarball and
publishes `@feluqa/frontend`; `--dry-run` stops before publication. Generated
timeline files live under `.feluqa/`. This repository does not have a website
deployment command. These workflows are intended to move into the unified
`feluqa` CLI, after which the launcher can be removed. Review `WARNINGS.md` and
run `make security` before
publishing; an unavailable advisory audit is treated as unverified and fails
strict release mode. A clean audit is not proof that third-party code is
benign.

## Founder and maintainer

Feluqa is founder-led by Yassine El Moumen, Founder and Managing Director in
Casablanca, Morocco. His work brings together operations, project delivery,
training, consulting, and software engineering. Operational experience
includes call-center project management, quality monitoring, training,
recruitment, crisis management, and debt recovery with Club Med and Thomas
Cook. He has implemented online training programs and worked on digital
transformation, SEO, and web development.

Other work includes structuring training programs and public tender responses
for Sidi Bou Othmane projects, preparing fundraising pitch decks in
hospitality and green hydrogen, and business intelligence projects for
real-time fraud detection in external BPO training centers and mission
dispatch optimization for a fleet of more than 150 trainers. His engineering
background includes software engineering training, design of the Webkernel
sovereign application platform, and server administration.

He studied law at Universite Ibn Zohr without completing a bachelor's degree
and received First Prize in Oratory at HEM Casablanca in 2018. He works in
French, English, Arabic, and Darija, and reads and writes Spanish and Italian.
Outside work, he writes short stories and essays, reads poetry and books,
cycles alone, and enjoys meaningful conversations, discovering how things
work, and solving problems. Numerimondes is linked to his professional work.

His technical skills span Rust, PHP, Go, Bash, SQL, HTML, XML, CSS, Markdown,
LaTeX, SVG, Git, VitePress, rsync, automation CLI tools, and CI/CD. Database
experience includes SQLite, PostgreSQL, ClickHouse, MySQL, MariaDB, and
MongoDB. His working environments include Debian and Arch Linux, Node.js,
self-hosted systems, and air-gapped architectures.

## License and availability

The current Go repository is licensed under the Eclipse Public License 2.0.
Review the repository license and any notices shipped with bundled assets.
Feluqa's product intent is free and open source, with self-hosting as a core
goal. This does not imply that a hosted service, support plan, or commercial
offering is currently available; those would be separate product decisions.
