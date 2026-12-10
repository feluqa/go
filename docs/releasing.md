# Releasing Feluqa

Use the pinned toolchain declared by `.nvmrc` and `frontend/package.json`. The release preflight
checks the active versions and prints a mismatch with the required values; select/install them with
your Node version manager, then rerun the recipe. The repository does not install or switch runtimes.

The Go implementation and shared npm frontend package use the same Feluqa release version, while
Laravel for Go is versioned independently. The npm package is language-neutral and can be consumed
by Go, Rust, and other implementations that emit Feluqa's Inertia contract. `go.mod` supplies the
exact Laravel for Go version and `feluqa.json` declares its supported series.

1. Edit `feluqa.json`: set the Feluqa version and supported `laravelGo.series`.
2. Run `make sync` so the published `frontend/package.json` and npm lockfile inherit the release version. Catalog owner manifests do not repeat it.
3. For each `x.y.0`, write `.feluqa/releases/vX.Y.0/release.json` and `notes.md`. Set
   `release.json.version` to `X.Y.0` and `release.json.schemaVersion` to `1`; the version must match
   the directory name.
4. Run `./feluqa-tools.sh recipe release:check`. It checks Node/npm against the project pins, syncs
   the frontend package version, runs the strict npm advisory audit, Go build/vet/tests, frontend
   typecheck/smoke/renderer checks, builds the frontend bundle in a scratch directory, verifies
   SDK output, and creates `.feluqa/manifest.json` and `.feluqa/timeline.json` from the newest
   release notes. It leaves `panel/dist/` untouched. The timeline's top-level `version` identifies
   its format.
5. Commit and tag the Go release as `vX.Y.Z`, then publish the Go module.
6. Run `./feluqa-tools.sh recipe release:publish --dry-run` to repeat the checks and inspect the npm
   tarball. Log in with `npm login` if needed, then run `./feluqa-tools.sh recipe release:publish` to
   publish the scoped package.

The recipe checks `npm whoami` and publishes with public access. Publishing may require browser
authentication or two-factor authentication. If npm requests an OTP, provide the current
authenticator code when prompted:

```sh
npm publish --access public --otp="<current six-digit code>"
```

Do not put an OTP in a shell history or project file. The recipe passes through npm's interactive
authentication prompt.
Each published name/version pair is permanent; increment the version before another publish. The
recipe generates the latest release timeline under `.feluqa/`, but does not push commits or deploy
the website; commit the generated artifacts and use the website's deployment workflow separately.

For an app that was using `file:../feluqa/frontend`, change its dependency to
`@feluqa/frontend@X.Y.Z` and run `npm install`. Remove the local Go workspace/replace when the
Go module version is available from the module proxy.

Use `make sync` to set the npm version from `feluqa.json`; do not bump the npm version separately
with `npm version patch`, since that would create version drift with the Go release. The shared
frontend package is published as `@feluqa/frontend`; backend language implementations use the
same package version when adopting its contract.

Read `WARNINGS.md` before release. An unavailable registry audit is a failed strict check, not a
clean result. A clean advisory audit covers known published advisories, not malicious source code;
review dependency lifecycle scripts and provenance separately.
