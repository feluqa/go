## Progress

## Decisions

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
