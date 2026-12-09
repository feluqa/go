## Progress

- [x] step0 3096dc1
- [x] step1 branch `restructure/v0.3` created and tag `pre-restructure` set (no dirty snapshot was needed)
- [x] step2 5ecaebb single Go module; panels/go.mod and panels/go.sum removed; vendor regenerated
- [x] step3 291c8ec (moves) + b2df177 (package/import updates); monolith moved to `panel/`; frontend/UI, MCP, testkit, skills, enum, bundle and views relocated
- [x] step4 c9ba15a (site moves) + 70f4dd3 (root shims/views); root wrappers/registries removed; panel view registration is direct; full Go gate passes
- [x] step5 80298a8; admin naming removed from code, paths, routes, and strings (excluding generated dist until Step 8)
- [x] step6-support 764989b; metadata and package docs added for support, enum, and netguard
- [x] step8a 71d9c42; root frontend package metadata, dependency split and TypeScript configuration created
- [x] step8b pending commit; Vite plugin, runtime bootstrap, fallback page, standalone config and Make targets implemented

## Decisions

- Keep the tracked root `vendor/` directory and regenerate it after module changes, as required by the vendor rule.
- Step 2 retained the existing package directory paths for now; their module-relative imports resolve under the root module until the Step 3 move.
- The shared `internal/agent` boundary package is at module-root `internal/agent`: both `panel` and root `mcp` consume it, and Go's internal import boundary disallows `mcp` importing `panel/internal`.
- Public API mapping: `admin.New`/`Admin` -> `panel.New`/`panel.Host`; test helper package `admintest` -> `testkit`; constructors remain with current owners until Step 6. Default URL prefix is `/panel`.
- The pre-existing kitchen sink tests referenced absent `contracts/` files. Added a generated fixture from the retained test encoder and a minimal object schema so both retained checks execute; tighten the schema during frontend parity work if the serialized contract becomes available.
- Step 6 extraction is being staged bottom-up; support packages already separated in the tree receive metadata first. Types coupled to panel request/context remain in `panel` until their lower-layer interfaces are introduced.
- Frontend dependency decision: `react-hook-form` remains a regular dependency because the existing `ui/primitives/form.tsx` imports it; `@tanstack/react-table`, date libraries, and Radix icons are optional peers for feature-scoped imports.
- TypeScript 6 rejects deprecated `baseUrl`; package aliases use relative `paths` targets instead.
- The first unified standalone build emitted manifest entry `virtual:feluqa/entry`; the embedded default client now resolves that entry. Its output is awaiting the Step 8f final bundle commit.

## Blockers

## Notes

- Baseline (2026-12-09): root `go build ./...`, `go vet ./...`, and `go test ./...` pass.
- Baseline (panels module): build/vet pass; tests fail with the documented missing `feluqa::layouts.simple-page` template contract. Failing test names:
  - `TestAHostWithoutAClientBuildGetsTheDefaultClient`
  - `TestThePanelSkipsTheHostsInertiaForItsBundle`
  - `TestAPackageBundleReplacesTheDefaultAndTheHostsWins`
  - `TestPluginsLoadOnTopOfTheDefaultClient`
  - `TestAPackagesPluginIsLeftOutOnAHostClientPanel`
  - `TestKitchenSinkMatchesSchema`
  - `TestKitchenSinkMatchesFixture`
  - `TestAMissingRecordIsTheNotFoundPage`

## tbtop parity map

| tbtop source area | Feluqa file | status | notes |
|---|---|---|---|
- [x] step8b f793a89
- [x] step8c-f 7646f34
- [x] step8e e81ba8e

## Decisions

- Renderer rebuild currently covers the Go wire kinds with simple native React controls and visible fallback cards for chart, rich-text display, media library, and table kinds. No tbtop code was copied, so no MIT attribution header is required; tbtop remains a parity reference.
- Optional frontend features currently cover dates and tables; all other advanced renderer capabilities remain visible fallbacks pending parity work.

## Blockers

- Steps 6–7, 9–14 remain incomplete. The current monolith still contains most concepts; auth has not been redesigned; architecture enforcement, module skeletons, release tooling, and docs remain.

## tbtop parity map

| tbtop source area | Feluqa file | status | notes |
|---|---|---|---|
| App shell/auth user | frontend/src/runtime/Renderer.tsx | rebuilt | Shell primitives and common panel shell rebuilt; account/nav pieces are basic. |
| Render/block registry | frontend/src/runtime/Renderer.tsx | rebuilt | 55 Go wire kinds checked; unsupported nodes have visible fallback. |
| Structure/table | frontend/src/runtime/Renderer.tsx | rebuilt | Structure/layouts rendered; table uses visible fallback. |
| Field renderers | frontend/src/runtime/Renderer.tsx | rebuilt | Common input fields render; advanced controls fall back to text or visible unsupported UI. |
| Inertia form/effect/data helpers | frontend/src/runtime/index.ts, frontend/src/runtime/Renderer.tsx | rebuilt | Inertia app and basic form posting; advanced effects incomplete. |
| Media | frontend/src/runtime/Renderer.tsx | missing | Upload uses native file input; media library has fallback. |
| UI | frontend/src/ui/ | rebuilt | Existing checked-in UI primitives retained and assembled. |
| Theme styles | frontend/src/ui/styles/ | rebuilt | Existing styles plus runtime theme rules. |
