# Warning: frontend release inputs

`@feluqa/frontend` currently packages application pages and feature renderers
owned by the Go framework, including the panel, authentication pages, tables,
and media. The original prepack and Vite workflows discovered these sources by
walking the parent repository. Moving only the frontend directory can omit
these pages and features from an otherwise successful npm release.

The original Vite plugin also ran `go list` to compare the Go module version
with the npm version. Equal release numbers do not guarantee that the two
sides agree on Inertia component names, props, or serialized UI models.

Before publishing from a separate repository, supply an explicit, versioned
manifest of frontend source inputs for the release. Build from the declared
inputs, and verify the packaged pages and features in a clean checkout with
only Node and npm. Compare the declared Inertia contract version in the app,
frontend runtime, and source manifest. A full release must fail if required
assets are missing or the contract version differs. Keep the framework and
frontend release numbers independent of the contract version.

The source checkout now declares its inputs in `sources.json`. A detached
release uses `FELUQA_FRONTEND_SOURCES` to select a staged artifact manifest.
Prepack rejects missing required files. The plugin checks the app's
`inertiaContract` option when supplied and always checks the source manifest.
