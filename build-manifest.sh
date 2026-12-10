#!/usr/bin/env bash
# Generate .feluqa/manifest.json, timeline.json, and the live architecture scan.
# Environment: OUT_DIR, WITH_GRAPH=1, PREVIOUS_TIMELINE=/path/to/published-timeline.json
set -euo pipefail
shopt -s nullglob

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT"
export GOCACHE="${GOCACHE:-/home/yassine/Projects/Go/.cache/feluqa}"
export TMPDIR="${TMPDIR:-/home/yassine/Projects/Go/.tmp}"
mkdir -p "$GOCACHE" "$TMPDIR"
OUT="${OUT_DIR:-.feluqa}"
WITH_GRAPH="${WITH_GRAPH:-0}"
PREVIOUS_TIMELINE="${PREVIOUS_TIMELINE:-}"

fail() { printf 'error: %s\n' "$*" >&2; exit 1; }
for bin in go jq git sha256sum; do command -v "$bin" >/dev/null || fail "missing tool: $bin"; done
[[ -f feluqa.json ]] || fail 'feluqa.json not found'
[[ -f frontend/package.json ]] || fail 'frontend/package.json not found'

# The manifest describes this module even when invoked from a parent workspace.
export GOWORK=off
export GOFLAGS="${GOFLAGS:--mod=mod}"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
mkdir -p "$OUT/timeline-assets"

MODULE="$(go list -m)"
FELUQA_VERSION="$(jq -er .version feluqa.json)"
PACKAGE_LICENSE="$(jq -er .license frontend/package.json)"
LG_MODULE="$(jq -er .laravelGo.module feluqa.json)"
LG_SERIES="$(jq -er .laravelGo.series feluqa.json)"
LG_VERSION="$(go list -m -f '{{.Version}}' "$LG_MODULE" 2>/dev/null)" || fail "Laravel for Go module '$LG_MODULE' is not in go.mod"
NPM_NAME="$(jq -er .name frontend/package.json)"
NPM_VERSION="$(jq -er .version frontend/package.json)"

case "$LG_VERSION" in
  "$LG_SERIES".*) ;;
  *) fail "go.mod resolves Laravel for Go $LG_VERSION but feluqa.json declares series $LG_SERIES" ;;
esac
if [[ "$FELUQA_VERSION" =~ ^[0-9]+\.[0-9]+\.0$ && ! -d ".feluqa/releases/v$FELUQA_VERSION" ]]; then
  fail ".feluqa/releases/v$FELUQA_VERSION/ is required for a minor/major release"
fi
[[ "$NPM_NAME" == '@feluqa/frontend' ]] || fail "frontend package must be @feluqa/frontend (got $NPM_NAME)"
[[ "$NPM_VERSION" == "$FELUQA_VERSION" ]] || fail "frontend/package.json is $NPM_VERSION but feluqa.json is $FELUQA_VERSION (run make sync)"

COMMIT="$(git rev-parse HEAD)"
COMMITTED_AT="$(git log -1 --format=%cI)"
DIRTY=0
if [[ -n "$(git status --porcelain)" ]]; then DIRTY=1; fi

go list -json ./... > "$TMP/go-packages.json"
go run ./internal/architecture/cmd/feluqa-scan --format json > "$TMP/architecture.json"
cp "$TMP/architecture.json" "$OUT/architecture.json"
: > "$TMP/meta.ndjson"
while IFS= read -r -d '' metadata; do
  jq -e . "$metadata" >/dev/null || fail "invalid JSON in $metadata"
  id="$(jq -r '.feluqa.id // empty' "$metadata")"
  [[ -n "$id" ]] || continue
  # Third-party extension manifests describe Go modules, not first-party
  # website catalog entries. The generator reads them directly from Go tooling.
  if jq -e '.feluqa.provides != null' "$metadata" >/dev/null; then continue; fi
  package_dir="$(dirname "$metadata")"
  dir="$(printf '%s' "$package_dir" | sed 's|^\./||')"
  [[ "$package_dir" == . ]] && dir=.
  jq --arg dir "$dir" --arg version "$FELUQA_VERSION" --arg license "$PACKAGE_LICENSE" \
    '. + {dir: $dir, version: $version, license: $license}' "$metadata" >> "$TMP/meta.ndjson"
done < <(find . -name package.json -not -path '*/node_modules/*' -not -path './vendor/*' -not -path './frontend/dist/*' -print0)
jq -s '[.[] | select(.feluqa.id != null)]' "$TMP/meta.ndjson" > "$TMP/meta.json"

jq -s --arg mod "$MODULE" --arg root "$ROOT" --slurpfile meta "$TMP/meta.json" '
  def rel($path): if $path == $root then "." else ($path | ltrimstr($root + "/")) end;
  def owner($dir; $metas):
    [$metas[] as $candidate
      | select($dir == $candidate.dir or ($candidate.dir != "." and ($dir | startswith($candidate.dir + "/"))))]
    | sort_by(.dir | length) | last;
  ($meta[0]) as $metas
  | . as $all
  | ([$all[] | select((.ImportPath | contains("/internal/")) | not)
      | select(owner(rel(.Dir); $metas) == null) | .ImportPath]) as $unowned
  | if ($unowned | length) > 0 then error("Go packages lack a catalog owner: " + ($unowned | join(", "))) else . end
  # frontend is a published npm package; its nested Go commands package
  # inherits metadata but the Go website catalog contains Go package owners.
  | [$metas[] as $m | select($m.dir != "frontend")
     | ($all | map(select(rel(.Dir) == $m.dir)) | first) as $primary
     | if $primary == null then error("catalog root " + $m.dir + " has no Go package") else . end
     | ($all | map(select((owner(rel(.Dir); $metas) // {}).dir == $m.dir))) as $owned
     | {id: $m.feluqa.id, name: $m.feluqa.name, npmName: $m.name,
        description: $m.description, license: $m.license, version: $m.version,
        icon: $m.feluqa.icon, status: $m.feluqa.status, layer: $m.feluqa.layer,
        since: $m.feluqa.since, importPath: $primary.ImportPath, dir: $m.dir,
        goName: $primary.Name, doc: ($primary.Doc // ""),
        dependsOn: ([$owned[] | .Imports[]? | select(startswith($mod + "/"))
          | . as $import
          | owner(($import | ltrimstr($mod + "/")); $metas) as $target
          | select($target == null or $target.feluqa.id != $m.feluqa.id)
          | $import] | unique)}]
  | sort_by(.importPath)' "$TMP/go-packages.json" > "$TMP/packages.json"
MISSING="$(jq -r '.[] | select(.id == null or .name == null or .npmName == null or .description == null or .license == null or .version == null or .icon == null or .status == null or .layer == null or .since == null) | .importPath' "$TMP/packages.json")"
[[ -z "$MISSING" ]] || { printf '%s\n' "$MISSING" >&2; fail 'Go packages above lack complete package.json metadata'; }

go list -m -json all | jq -s '[.[] | select(.Main != true) | {path: .Path, version: .Version, indirect: (.Indirect // false)}]' > "$TMP/deps.json"
if [[ "$WITH_GRAPH" == 1 ]]; then
  go mod graph | jq -R -s 'split("\n") | map(select(length > 0) | split(" ") | {from: .[0], to: .[1]})' > "$TMP/graph.json"
else
  printf 'null\n' > "$TMP/graph.json"
fi

BUNDLE_HASH=""
if [[ -d panel/dist ]]; then BUNDLE_HASH="$(find panel/dist -type f -print0 | sort -z | xargs -0 sha256sum | sha256sum | cut -d' ' -f1)"; fi
jq --arg hash "$BUNDLE_HASH" '{dependencies: (.dependencies // {}), peerDependencies: (.peerDependencies // {}), peerDependenciesMeta: (.peerDependenciesMeta // {}), devDependencies: (.devDependencies // {}), bundleSha256: $hash}' frontend/package.json > "$TMP/frontend.json"

for dir in .feluqa/releases/v*/; do
  version="${dir#.feluqa/releases/}"; version="${version%/}"
  [[ -f "$dir/release.json" && -f "$dir/notes.md" ]] || fail "release $version needs release.json and notes.md"
  RELEASE_VERSION="$(jq -er .version "$dir/release.json")"
  [[ "$RELEASE_VERSION" == "${version#v}" ]] || fail "$dir/release.json version $RELEASE_VERSION does not match directory $version"
  RELEASE_SCHEMA="$(jq -er .schemaVersion "$dir/release.json")"
  [[ "$RELEASE_SCHEMA" == 1 ]] || fail "$dir/release.json has unsupported schemaVersion $RELEASE_SCHEMA"
  if [[ -d "$dir/assets" ]]; then mkdir -p "$OUT/timeline-assets/$version"; cp -R "$dir/assets/." "$OUT/timeline-assets/$version/"; fi
  digest="$(find "$dir" -type f -print0 | sort -z | xargs -0 cat | sha256sum | cut -d' ' -f1)"
  jq --rawfile notes "$dir/notes.md" --arg id "$version" --arg digest "$digest" '. + {id: $id, version: ($id | sub("^v"; "")), notes: $notes, digest: $digest, images: ((.images // []) | map({src: ., url: ("timeline-assets/" + $id + "/" + sub("^assets/"; ""))}))}' "$dir/release.json"
done | jq -s 'sort_by(.date) | reverse' > "$TMP/timeline.json"

if [[ -n "$PREVIOUS_TIMELINE" && -f "$PREVIOUS_TIMELINE" ]]; then
  jq -e --slurpfile publishedTimeline "$PREVIOUS_TIMELINE" '. as $current | $publishedTimeline[0].releases | all(.[]; . as $published | any($current[]; .id == $published.id and .digest == $published.digest))' "$TMP/timeline.json" >/dev/null || fail 'published releases were modified or removed'
fi

jq -n --slurpfile releases "$TMP/timeline.json" --arg at "$COMMITTED_AT" '{version: 1, committedAt: $at, releases: $releases[0]}' > "$OUT/timeline.json"
jq -n --slurpfile packages "$TMP/packages.json" --slurpfile deps "$TMP/deps.json" --slurpfile graph "$TMP/graph.json" --slurpfile frontend "$TMP/frontend.json" --slurpfile timeline "$TMP/timeline.json" \
  --arg module "$MODULE" --arg version "$FELUQA_VERSION" --arg commit "$COMMIT" --arg at "$COMMITTED_AT" --arg dirty "$DIRTY" \
  --arg lgModule "$LG_MODULE" --arg lgVersion "$LG_VERSION" --arg lgSeries "$LG_SERIES" --arg npmName "$NPM_NAME" --arg npmVersion "$NPM_VERSION" --arg goVersion "$(go env GOVERSION)" '
  {schemaVersion: 1, feluqa: {module: $module, version: $version, commit: $commit, committedAt: $at, dirty: ($dirty == "1")},
   laravelGo: {module: $lgModule, version: $lgVersion, series: $lgSeries, resolvedFrom: "go.mod"},
   npm: {name: $npmName, version: $npmVersion}, toolchain: {go: $goVersion}, packages: $packages[0],
   dependencies: $deps[0], dependencyGraph: $graph[0], frontend: $frontend[0],
   timeline: {file: "timeline.json", count: ($timeline[0] | length), latest: ($timeline[0][0].version // null)}}' > "$OUT/manifest.json"

printf 'wrote %s/manifest.json, %s/timeline.json, and %s/architecture.json\n' "$OUT" "$OUT" "$OUT"
