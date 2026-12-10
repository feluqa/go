Resume work in `/home/yassine/Projects/Go/feluqa`. Read `AGENTS.md`, `RULES.md`, `REFACTOR.md`, and `RESTRUCTURE_LOG.md` in full, then check the Git status and existing changes before making any edits.

### OBJECTIVE

Complete the remaining work in `REFACTOR.md` in one pass, quickly, and without claiming any check passes unless it has actually been run. Stay directly on `main`. Do not create a branch, commit, stash, reset, or discard any pre-existing changes. Do not ask questions. Record decisions and blockers in `RESTRUCTURE_LOG.md`.

### DELEGATION

Use multiple subagents to work in parallel. Assign each a distinct file scope and instruct them not to commit:

1. Extraction of Go responsibilities from `panel/` and audit of boundaries between packages.
2. Laravel for Go v0.3.0 auth, integration, and security tests.
3. `feluqa/sdk` and static generation of extensions from `package.json`.
4. Migration and verification of the `numerimondes_feluqa_new` application, preserving all of its existing changes.

You will coordinate the work, prevent concurrent edits, integrate the results, and run the final checks. Before touching the application's panel, read `agents/skills/feluqa-panel/SKILL.md` in full.

### DECISIONS TO RESPECT

* The target architecture is coherent separation of concerns (SoC, SOLID, KISS), not an arbitrary file count. A flat package is acceptable if it is cohesive; do not create micro-packages without a meaningful boundary.
* Each Feluqa package may own its views, components, pages, blocks, templates, commands, migrations, models, routes, policies, handlers, and other relevant resources. The directories `commands/`, `config/`, `database/`, `events/`, `handlers/`, `jobs/`, `listeners/`, `models/`, `panels/`, `policies/`, `public/`, `resources/`, `routes/`, `services/`, `storage/`, and `vite.config.ts` are optional, depending on actual need.
* Cataloged owner packages have one `package.json` with Feluqa metadata under the `feluqa` key. Go implementation sub-packages inherit metadata from their owner and do not need a second `package.json`. Do not repeat the global release version or repository license in every owner manifest.
* Frontend sources stay close to their Go package. CRM/ERP own their own components and pages under `modules/crm` and `modules/erp`. Do not recreate `frontend/src/modules`. The published `@feluqa/frontend` package handles shared discovery and builds. Simple sites use `html/template` and do not need the React/Inertia runtime.
* UI SDK is the chosen UI library. Do not add Radix or TanStack.
* A `go get` alone does not import code into a Go binary. Go dependencies, module paths, and versions belong only in `go.mod`/`go.sum`; never put Go import paths in npm `package.json`. Implement the mechanism defined in `REFACTOR.md`: the `feluqa/sdk` contracts package, feature selection under `package.json`'s `feluqa.<namespace>` key (for example `feluqa.crm: ["billing"]`), and deterministic generation via `go generate`. The generator reads direct modules from Go tooling, matches their root `package.json` Feluqa IDs, derives import paths from each module's `go.mod`, and generates static imports for the conventional module-root `New() sdk.Extension`. Commands, migrations, and other contributions must be available through the Feluqa lifecycle without manual wiring in `main`. Do not use unimported `init` functions or dynamic Go plugins. Do not invent top-level keys like `crmModules` or duplicate Go dependency declarations in npm metadata.
* Treat npm packages as a supply-chain boundary. Read `frontend/npm-report.short.json`, but never interpret missing maintainer data, empty heuristics, or unavailable registry results as proof of safety. Add/maintain `WARNINGS.md` as general contributor guidance, not a report snapshot; implement `npm audit` and signature checks with explicit unavailable/unknown states; block strict release validation when advisory data cannot be verified or critical/high advisories exist. Review lifecycle scripts, peer dependencies in host apps, licenses, deprecations, and maintainer concentration. Keep used packages unless evidence supports a change; do not invent a vulnerability claim from a heuristic.
* Put npm-specific checks in `frontend/commands/frontend_checks.go`; let `testkit/commands` orchestrate the `feluqa:build` validation pipeline through the host package lifecycle. Do not duplicate npm scanner logic in testkit.
* Avoid version/artifact duplication: `feluqa.json` is the hand-edited current Feluqa version; only the published `frontend/package.json` mirrors it via `make sync`. Each `.feluqa/releases/vX.Y.Z/release.json` includes `version: "X.Y.Z"` and `schemaVersion: 1`; its version must match the folder. `.feluqa/` holds both release sources and generated `.feluqa/manifest.json`, `.feluqa/timeline.json`, and `.feluqa/timeline-assets/` directly; never create `.feluqa/dist/`. The timeline's top-level `version` identifies its format. `panel/dist/` is generated embedded runtime assets, and `frontend/dist/` is ignored npm prepack output.
* Laravel for Go is at `v0.3.0`; adapt calls to the APIs actually present in `vendor/`, keep `vendor` synchronized, and document relevant API changes.
* Respect the state in `RESTRUCTURE_LOG.md`. Do not revert user changes, including those in the sister application.

### PACE AND ACCEPTANCE

Run targeted checks while working; avoid re-running the full suite after every small change. At the end, run all checks from Step 14 and the self-review in `REFACTOR.md`. Update the log with progress and blockers. Do not declare the work complete if any step is incomplete, if the self-review fails, or if any blocker remains. If you must pause due to context limits, update the log and end solely with: `CONTINUE`.
