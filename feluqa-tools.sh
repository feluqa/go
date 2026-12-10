#!/usr/bin/env bash
# Run repository-owned Feluqa maintenance tools.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
export GOCACHE="${GOCACHE:-/home/yassine/Projects/Go/.cache/feluqa}"
export TMPDIR="${TMPDIR:-/home/yassine/Projects/Go/.tmp}"
export GOWORK=off
export GOFLAGS="${GOFLAGS:--mod=mod}"
mkdir -p "$GOCACHE" "$TMPDIR"

command_name="${1:-help}"
if (($#)); then shift; fi
case "$command_name" in
  architecture|scan)
    cd "$ROOT"
    exec go run ./internal/architecture/cmd/feluqa-scan "$@"
    ;;
  architecture-json|scan-json)
    cd "$ROOT"
    exec go run ./internal/architecture/cmd/feluqa-scan --format json "$@"
    ;;
  manifest)
    exec "$ROOT/build-manifest.sh"
    ;;
  help|-h|--help)
    cat <<'USAGE'
Usage: ./feluqa-tools.sh <command> [options]

Commands:
  architecture [--root DIR] [--format text|json]  Scan live package, dependency, and API structure
  architecture-json [--root DIR]                  Emit the full scan as JSON
  manifest                                          Build the package and architecture manifest (configure via environment)
USAGE
    ;;
  *)
    printf 'unknown Feluqa tool: %s\n' "$command_name" >&2
    exit 2
    ;;
esac
