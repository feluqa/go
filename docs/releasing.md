# Releasing Feluqa

Use the pinned toolchain: install Node.js `26.15.0` from `.nvmrc`, then install npm
`12.2.3` with `npm install --global npm@12.2.3`. The `engines` and `devEngines` fields enforce it.

The Go implementation and shared npm frontend package use the same Feluqa release version, while
Laravel for Go is versioned independently. The npm package is language-neutral and can be consumed
by Go, Rust, and other implementations that emit Feluqa's Inertia contract. `go.mod` supplies the
exact Laravel for Go version and `feluqa.json` declares its supported series.

1. Edit `feluqa.json`: set the Feluqa version and supported `laravelGo.series`.
2. Run `make sync` so the published `frontend/package.json` and npm lockfile inherit the release version. Catalog owner manifests do not repeat it.
3. For each `x.y.0`, write `.feluqa/releases/vX.Y.0/release.json` and `notes.md`. Set
   `release.json.version` to `X.Y.0` and `release.json.schemaVersion` to `1`; the version must match
   the directory name.
4. Run `make check`; it performs strict npm advisory validation, Go and frontend checks, builds `panel/dist`, checks that the
   generated bundle is current, and creates `.feluqa/manifest.json` and `.feluqa/timeline.json`
   directly inside `.feluqa/` (there is no nested `dist/`). The timeline's top-level `version`
   identifies its format.
5. Commit and tag the Go release as `vX.Y.Z`, then publish the Go module.
6. From `frontend/`, verify `npm pack --dry-run`, then publish the scoped package:

   ```sh
   npm login
   npm whoami
   npm publish --access public
   ```

The first publication of `@feluqa/frontend` must request public access explicitly. Publishing
may require browser authentication or two-factor authentication on the account. If npm requests
an OTP, provide the current authenticator code:

```sh
npm publish --access public --otp="<current six-digit code>"
```

Do not put an OTP in a shell history or project file.
Each published name/version pair is permanent; increment the version before another publish.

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
