# Releasing Feluqa

The Go implementation and shared npm frontend package use the same Feluqa release version, while
Laravel for Go is versioned independently. The npm package is language-neutral and can be consumed
by Go, Rust, and other implementations that emit Feluqa's Inertia contract. `go.mod` supplies the
exact Laravel for Go version and `feluqa.json` declares its supported series.

1. Edit `feluqa.json` and set `laravelGo.series` to the supported series.
2. Run `make sync` to update the frontend package version from `feluqa.json`.
3. For each `x.y.0`, write `releases/vX.Y.0/release.json` and `notes.md`.
4. Run `make check` and inspect the generated package/manifest outputs.
5. Commit and tag the Go release as `vX.Y.Z`, then publish the Go module.
6. From `frontend/`, verify `npm pack --dry-run`, then publish the scoped package:

   ```sh
   npm login
   npm whoami
   npm publish --access public
   ```

The first publication of `@feluqa/frontend` must request public access explicitly. Direct npm
publishing requires two-factor authentication on the account or an eligible granular access
token. If npm returns E403 for 2FA, publish with the current authenticator code:

```sh
npm publish --access public --otp="<current six-digit code>"
```

Do not put an OTP in a shell history or project file. An eligible granular token with publish and
2FA-bypass permissions can be used instead.
Each published name/version pair is permanent; increment the version before another publish.

For an app that was using `file:../feluqa/frontend`, change its dependency to
`@feluqa/frontend@X.Y.Z` and run `npm install`. Remove the local Go workspace/replace when the
Go module version is available from the module proxy.

Use `make sync` to set the npm version from `feluqa.json`; do not bump the npm version separately
with `npm version patch`, since that would create version drift with the Go release.
