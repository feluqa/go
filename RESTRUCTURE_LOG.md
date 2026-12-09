## Progress

- [x] step0 3096dc1
- [x] step1 branch `restructure/v0.3` created and tag `pre-restructure` set (no dirty snapshot was needed)
- [x] step2 5ecaebb single Go module; panels/go.mod and panels/go.sum removed; vendor regenerated
- [x] step3 291c8ec (moves) + pending content commit; monolith moved to `panel/`; frontend/UI, MCP, testkit, skills, enum, bundle and views relocated

## Decisions

- Keep the tracked root `vendor/` directory and regenerate it after module changes, as required by the vendor rule.
- Step 2 retained the existing package directory paths for now; their module-relative imports resolve under the root module until the Step 3 move.
- The shared `internal/agent` boundary package is at module-root `internal/agent`: both `panel` and root `mcp` consume it, and Go's internal import boundary disallows `mcp` importing `panel/internal`.
- Step 3 package rename keeps temporary import aliases (`admin`, `admintest`) in tests; Step 5 removes the forbidden naming throughout.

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
