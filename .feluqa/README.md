# Feluqa project metadata

This directory is the single home for release sources and generated catalog artifacts.

- `releases/vX.Y.Z/` contains hand-written release records, notes, and assets.
- `manifest.json` and `timeline.json` are generated directly here by `../feluqa-tools.sh manifest:build`.
- `timeline-assets/` contains generated copies of release images.
- There is no nested `dist/` directory. Do not hand-edit generated files.
- Each `release.json` carries its `version`, which must match its directory name.
- `timeline.json` carries a top-level `version` for the timeline format.

The repository root is for code, shared developer docs, and package-owned source.
