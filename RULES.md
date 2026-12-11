# Feluqa rules (binding)

1. Placement: code goes in the package that owns the concept (docs/architecture.md). Never create a catch-all package or file (utils, helpers, misc, stuff).
2. Layering: L0 support config i18n icons permissions; L1 schemas data; L2 forms tables actions notifications widgets media auth; L3 mcp; L4 panel testkit; L5 modules. Packages import lower layers, plus the L2 edges tables->forms, actions->forms, media->forms, auth->forms, and the declared `testkit -> panel` edge used by HTTP-level test helpers. internal/e2e/architecture_test.go enforces this.
3. Naming: the word "admin" is forbidden in identifiers, paths, routes and component names. Use "panel".
4. File size: aim under 400 lines. One concept per file; the file name is the concept (field_text.go).
5. Every Go package has `doc.go`. Each catalog owner root has one npm-standard `package.json` with a nested `feluqa` object and its layer at `feluqa.type.layer`; nested Go subpackages inherit the nearest owner's metadata and layer and do not repeat `package.json`. Standard fields (name, description, license, version) stay at the owner root.
6. No backward compatibility: no shims, aliases, deprecated wrappers, old-path re-exports. Delete, don't deprecate.
7. Moves and edits should remain mechanically clear. Import rewrites are verified.
8. Every completed change passes: go build ./... && go vet ./... && go test ./...; during a large coordinated refactor, run the full gate at the end and record focused checks.
9. Shared UI/runtime/Vite tooling lives in `frontend/`; package-specific pages, components, blocks, templates, features, hooks, and styles live in the owning Go package's `frontend/` directory (including `modules/<name>/frontend/`). `@feluqa/frontend` discovers and aggregates these sources. `panel/dist` is generated with `make web`. Pages resolve app first, enabled module, then Feluqa package, under `feluqa/<package>/<Page>`. There is one published npm package and one build pipeline.
10. Auth customization goes through auth.Flow / auth.Step / auth.Verifier. Never hard-code an auth page or field in panel/.
11. Core never imports modules/*. Modules never import each other without a declared dependency in their package.json `feluqa.dependsOn`.
12. Versions: edit only `feluqa.json`, then run `make sync`. Never hand-edit `.feluqa/manifest.json`, `.feluqa/timeline.json`, or timeline assets. Minor/major releases require `.feluqa/releases/vX.Y.0/` with `release.json` and notes; the JSON version must match the directory.
13. Tests live next to the code; cross-package tests live in internal/e2e.
14. Import cycle: move the shared type down a layer or define an interface in the lower package. Never duplicate code.
15. Ambiguity: apply the documented default, log the decision, continue. Do not stop to ask.
16. Dependencies stay at the smallest Go package or opt-in frontend feature that needs them. Shared runtime deps (React, Inertia) are deduplicated. Never add a feature-only dependency to the core.
17. Code reused from third parties keeps its license notice in THIRD_PARTY_NOTICES.md and a header comment on the file.


# System Design

SoC (Separation of Concerns): Dividing a system into distinct parts where each part addresses one specific concern or responsibility.

SOLID: Five object-oriented and modular design principles:

S — Single Responsibility Principle (SRP): A module, type, or component should have one clear reason to change.

O — Open/Closed Principle (OCP): Code should be open for extension (such as plugins, fields, or actions) without modifying existing core logic.

L — Liskov Substitution Principle (LSP): Implementations of an interface or contract should be interchangeable without breaking caller expectations.

I — Interface Segregation Principle (ISP): Keep interfaces focused on what a caller actually uses rather than forcing broad, bloated contracts.

D — Dependency Inversion Principle (DIP): High-level logic should depend on abstractions rather than concrete implementations or transport details.

KISS (Keep It Simple, Stupid): Favor straightforward, direct structures and avoid unnecessary indirection, cleverness, or over-fragmentation.
