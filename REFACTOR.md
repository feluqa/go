# Feluqa Framework: Remaining Work

This is the active follow-up plan for the framework as of 2026-12-11. It is based on
[`ABOUT.en.md`](ABOUT.en.md), which is the product direction and the authority for product
boundaries. It lists work still to do; completed restructuring steps are intentionally omitted.

## Working rules for the remaining work

- Give each Go package one cohesive owner and reason to change. Follow dependency direction and
  avoid packages created only to reduce file counts or directories.
- Break cycles by moving behavior to its lower-level owner or defining a narrow contract there.
  Never copy implementations, add compatibility aliases, or add façade shims to simulate ownership.
- Let package roots own their optional commands, routes, migrations, models, and frontend sources.
  Add subdirectories only when they make a real boundary clearer. Catalogued package roots own
  their npm `package.json` and nested `feluqa` metadata; nested Go packages inherit that metadata.
- Keep `go.mod` and `go.sum` as the only source of Go module identity and versions. Extension
  selection belongs in Feluqa metadata; generated, explicit Go imports provide compile-time
  registration. Do not use package `init()` side effects or imply that `go get` activates code.
- Keep shared frontend runtime/build code in `@feluqa/frontend` and feature UI beside its owning
  Go package or product module. Build inputs and the Inertia contract must be explicit and
  versioned; do not depend on scanning an unrelated framework checkout at release time.
- Keep tests beside the behavior they verify; put full host/HTTP acceptance tests under
  `internal/e2e`. Enforce ownership and import direction with architecture checks, not arbitrary
  source-file limits.

## 1. Correct application feature registration

The root `feluqa.Run` currently imports and registers `auth`, `media`, and `permissions` itself.
That conflicts with `ABOUT.en.md`: the root runner should not pull every concrete feature into every
application, and authentication, media, permissions, site, and panel have independent lifecycles.

- Keep `feluqa.Run` focused on framework-wide setup and delegation to Laravel for Go.
- Make applications opt into feature providers through the named `feluqa.Options` package list.
- Ensure each provider owns its migrations, services, routes, commands, and other lifecycle
  contributions. Do not make a `Panel` switch silently enable auth, media, or permissions.
- Update the web and console starters, examples, and application documentation to show explicit,
  readable provider selection in the application entry point.
- Add host-level acceptance coverage for site-only, panel-only, and combined configurations, plus
  the absence of feature-owned routes and migrations when the provider is omitted.

**Acceptance:** `feluqa.Run` has no imports of optional feature packages; each supported starter
configuration builds and starts with only the providers it selected; package and architecture gates
pass.

## 2. Enforce the production and tooling boundary

The framework CLI is a contributor tool. It must remain outside application builds and the framework
runtime dependency graph, as required by the DX isolation rule in the project direction.

- Implement and maintain BuildGuard in the standalone `feluqa.com/framework-cli` module.
- Check the dependency graph of each designated production host target for `dx`, `devtools`,
  `tooling`, and `setup` packages, including tagged DX-only packages.
- Reject reachable runtime code that invokes local package managers or installs development
  toolchains.
- Check that DX-only dependencies do not enter the framework's `go.mod` and that files in tagged
  DX directories carry the required build constraint.
- Run BuildGuard as a named step in contributor verification and release preflight recipes.
- Keep the checker and its dependencies out of framework production packages and binaries.

**Acceptance:** a clean host graph passes; fixtures for each prohibited boundary fail; building the
framework does not compile or import framework-cli code.

## 3. Complete the v0.4.0 release line

The framework and npm metadata are prepared for v0.4.0, but the release must be verified and
published as a coordinated, reviewable release.

- Run the current Go build, vet, full tests, architecture checks, generator freshness checks,
  frontend checks, renderer coverage, bundle checks, manifest generation, and strict security
  preflight against the current worktree.
- Confirm the `@feluqa/frontend` v0.4.0 artifact is built from declared sources and agrees with the
  Inertia contract; do not rely on framework checkout discovery during a detached package build.
- Publish the framework module and frontend package only after their release checks pass. Record
  the resulting versions and source tags in the release timeline.
- Update the web starter, console starter, application CLI, framework CLI, and extension demo to
  consume the published framework/frontend versions, then verify them without local `replace`
  directives.
- Keep unverified registry or maintainer metadata explicitly reported; do not represent unknown
  supply-chain data as a clean result.

**Acceptance:** a fresh checkout can resolve and build each released module from its public version;
release manifests, tags, npm package metadata, and the timeline agree.

## 4. Add the optional standard-library tracing package

`ABOUT.en.md` calls for a small `feluqa.com/trace` package around `runtime/trace`.

- Expose explicit wrappers for tasks, regions, structured logs, and starting/stopping a trace to a
  caller-provided writer.
- Provide a `runtime/trace.FlightRecorder` wrapper where the supported Go version permits it.
- Keep tracing opt-in: no recording, file creation, or environment probing from `init()` or normal
  framework startup.
- Use only the Go standard library and document concurrency and lifecycle requirements.
- Add tests for wrapper behavior and error paths without making framework startup depend on tracing.

**Acceptance:** consumers can add tracing explicitly and inspect captured data with `go tool trace`;
normal applications incur no automatic trace recording or third-party dependency.

## 5. Establish one versioned documentation source

Product documentation belongs to the separate `feluqa/docs` repository. The framework source and
starter must link to that documentation rather than create competing copies.

- Make `feluqa/docs` the canonical source for versioned framework and package guides.
- Publish framework guides at `feluqa.com/<package>/docs`, including the matching API/release
  version and the `@feluqa/frontend` contract where relevant.
- Replace stale `v0.3` examples and release assumptions with the v0.4 API where v0.4 is the target;
  retain old version guides only when they describe an actually supported release.
- Update framework and starter links to the canonical site routes, and verify those routes resolve
  to the corresponding versioned docs.
- Keep `ABOUT.en.md` as the product-wide source for repository names, product boundaries, and
  roadmap claims. Describe ERP, database creator, and Studio capabilities as future work until their
  own repositories ship them.

**Acceptance:** there is one authoritative versioned guide per supported release; framework, CLI,
frontend, and starter docs link to the correct package and version pages; roadmap text does not claim
unshipped product capabilities.

## 6. Keep framework contracts ready for separate products

The framework is the shared foundation. ERP (including CRM), the database/schema creator, and Studio
have separate product responsibilities in `ABOUT.en.md`; their business logic does not belong in the
framework merely because it could reuse a framework package.

- Document and stabilize only the framework contracts those products actually need: package
  lifecycle registration, typed schemas, data access, authorization, audit context, and frontend
  component/page contracts.
- Validate each proposed contract with a concrete consumer in its owning product repository before
  adding generic abstractions to the framework.
- Keep ERP tenancy, business entities, accounting workflows, database compilation, and Studio's
  visual editor in their respective product plans until a demonstrated shared framework requirement
  exists.
- Preserve the supported dependency direction: products depend on framework contracts; framework
  packages do not import product modules.

**Acceptance:** every new shared API has a real product consumer and tests at the package boundary;
no product-specific implementation leaks into the framework dependency graph.

## 7. Final review for this plan

- Run the verification required by the release and BuildGuard sections after all code changes.
- Re-scan package ownership, import direction, exported APIs, generated files, and production/tooling
  separation.
- Update `RESTRUCTURE_LOG.md` with completed work and concrete remaining blockers. Keep this file
  focused on actionable work and the working rules above.
