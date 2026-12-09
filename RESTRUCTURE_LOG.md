## Progress

- [x] step0 3096dc1
- [x] step1 branch restructure/v0.3; no dirty snapshot was needed
- [x] step2 8d07f68
- [x] step3 291c8ec (moves) + b2df177 (package/import updates)
- [x] step4 c9ba15a (site moves) + 70f4dd3 (root shims/views)
- [x] step5 621d755
- [x] step6-support 764989b
- [x] step8a 71d9c42
- [x] step8b f793a89
- [x] step8c-f 7646f34
- [x] step8e e81ba8e
- [x] step8 gate record 270e4c3
- [x] retrofit R0 8a7b29d
- [x] retrofit R1 dependency/vendor/API gate passed; commit recorded next

## Decisions

- Keep the tracked root `vendor/` directory and regenerate it after module changes, as required by the vendor rule.
- Step 2 retained the existing package directory paths for now; their module-relative imports resolve under the root module until the Step 3 move.
- The shared `internal/agent` boundary package remains at module-root `internal/agent`: Go's `internal` boundary prevents root `mcp` importing `panel/internal`.
- Public API mapping: `admin.New`/`Admin` -> `panel.New`/`panel.Host`; `admintest` -> `testkit`; default URL prefix is `/panel`.
- The initial renderer rebuild used visible fallback cards for advanced table, chart, rich-text, and media kinds. R4 now requires feature implementations before accepting parity.
- `react-hook-form` remains a regular dependency because `ui/primitives/form.tsx` imports it. Date and table feature dependencies are optional peers.
- TypeScript 6 rejects deprecated `baseUrl`; aliases use relative `paths` targets.
- The standalone build emits `virtual:feluqa/entry`; the embedded default client resolves that entry.
- The initial schema fixture was minimal and is explicitly superseded by R2's generated strict schema.
- Laravel for Go v0.3.0 tightens auth generics: `auth.Users`, `auth.Session`, login, and reset helpers now require `auth.Authenticatable`; email verification requires `auth.MustVerifyEmail`. Existing Feluqa callers compiled unchanged, and the auth package will target these contracts. v0.3 adds the built-in email verification link/mail APIs; reset APIs now use the current user/cache/signing contracts. Hash remains bcrypt via `hash.Make`/`Check`/`NeedsRehash`, and rate uses `rate.Attempt`/`Check`/`Hit`/`Clear`. The current view and Inertia call sites compile against v0.3 without source changes.

## Blockers

- R2-R5 and Steps 6-7, 9-14 remain incomplete; progress must continue before the work can be reported complete.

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
| App shell/auth user | frontend/src/runtime/Renderer.tsx | rebuilt | Shell primitives and common panel shell; account/nav pieces are basic. |
| Render/block registry | frontend/src/runtime/Renderer.tsx | rebuilt | Go wire kinds covered, with fallback cards for advanced kinds. |
| Structure/table | frontend/src/runtime/Renderer.tsx | rebuilt | Structure/layouts render; table interactions are not yet implemented. |
| Field renderers | frontend/src/runtime/Renderer.tsx | rebuilt | Common input fields render; rich text and upload need full feature work. |
| Inertia form/effect/data helpers | frontend/src/runtime/index.ts, frontend/src/runtime/Renderer.tsx | rebuilt | Basic Inertia posting; advanced effects incomplete. |
| Media | frontend/src/runtime/Renderer.tsx | missing | Upload/library implementation required in R4. |
| UI | frontend/src/ui/ | rebuilt | Existing checked-in UI primitives retained and assembled. |
| Theme styles | frontend/src/ui/styles/ | rebuilt | Existing styles plus runtime theme rules. |
| Charts | frontend/src/runtime/Renderer.tsx | missing | Feature implementation required in R4. |
| Drag reorder | frontend/src/runtime/Renderer.tsx | missing | Feature implementation required in R4. |

