# Architecture scan

Run `./feluqa-tools.sh architecture:scan` for a live text report, or add
`--format json` for the complete machine-readable inventory. The scanner builds
its package list from `go list ./...`; it has no hard-coded Feluqa package
inventory. It reports production and test-only imports, internal package fan-in
and fan-out, source size, exported declarations and members, direct Go module
requirements with no scanned importers, and exported API candidates with no
cross-package references in this module.

`./build-manifest.sh` (or `./feluqa-tools.sh manifest:build`) also runs the scanner and writes
`.feluqa/architecture.json` alongside the package and release manifests. The command list shown
by `./feluqa-tools.sh` comes directly from the command registry.

These results are measured from the current Go build selection. The scanner
does not decide whether an API is excess: public host APIs may have no consumer
inside Feluqa. Member references are matched by selector name rather than
compiler type information, and reflection, dot imports, generated consumers,
non-default build tags, and downstream applications can affect the findings.
Review candidates before changing package boundaries or removing dependencies.
