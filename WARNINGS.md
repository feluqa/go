# Developer warnings

These rules apply to every contribution. Read `AGENTS.md` and `RULES.md` before changing code.

## Dependencies and supply chain

- Treat every new dependency as code that will run in developer machines, build systems, or customer
  applications. Add the smallest set of dependencies that solves the requirement; prefer existing
  Feluqa packages and the selected UI SDK.
- Before adding or upgrading a package, inspect its ownership, maintenance activity, release history,
  license, transitive dependency tree, lifecycle scripts, and provenance. A single maintainer, a
  beta release, or an unusual license is a review signal, not proof of compromise.
- Keep `package-lock.json` and `go.sum` under review with dependency changes. Do not use floating
  Git branches, unpinned archives, or unverified install scripts.
- Run the repository's strict dependency check before release. A failed, stale, offline, or
  unavailable advisory/signature check is **unknown**, never a clean result. An advisory audit only
  detects known advisories; it cannot prove third-party source is harmless.
- Do not add a dependency merely to avoid a small amount of focused code. Do not duplicate React,
  Inertia, renderer, UI SDK, or package lifecycle implementations.

## Secrets and customer data

- Never commit credentials, access tokens, private keys, customer data, database dumps, or
  production configuration. Use environment configuration and approved secret storage.
- Do not log passwords, OTP values, reset tokens, session identifiers, authorization headers, or
  personal data. Redact sensitive values in errors and diagnostics.
- Review file uploads, URL fetches, templates, shell execution, and deserialization as trust
  boundaries. Validate inputs at the owning package boundary and keep authorization server-side.

## Changes and generated files

- Preserve existing user changes. Never use destructive Git commands, reset, clean, or overwrite
  unrelated work.
- Do not hand-edit generated output: `.feluqa/manifest.json`, `.feluqa/timeline.json`,
  `.feluqa/timeline-assets/`, `panel/dist/`, `frontend/dist/`, and generated npm reports. Change the
  source and run its generator.
- Keep hand-written release sources in `.feluqa/releases/vX.Y.Z/`. Their `release.json.version` must
  match the directory version; `timeline.json.version` is the timeline format version.
- Avoid duplicate sources of truth. `feluqa.json` owns the Feluqa version; `go.mod` owns Go module
  dependencies; the npm package manifest owns frontend dependencies. Never put Go import paths in
  npm metadata.

## Go workspace and package lifecycle

- Check whether a parent `go.work` is active before vendoring. In workspace mode use `go work vendor`;
  for one standalone module use `GOWORK=off go mod vendor`. Do not make build scripts silently mix
  these modes.
- Packages own the resources they need, including commands, migrations, routes, views, handlers,
  models, and frontend sources. Register them through Feluqa's package lifecycle; do not hide
  registration in unreferenced `init()` functions.
- Go compiles only imported packages. `go get` alone does not activate an extension: use the
  explicit Feluqa SDK and generated static imports. Keep Go module paths and versions in Go tooling.
