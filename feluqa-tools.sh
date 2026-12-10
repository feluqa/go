#!/usr/bin/env bash
# One portable entry point for Feluqa's commands and Go recipes.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT"
export GOWORK=off
export GOFLAGS="${GOFLAGS:--mod=mod}"
exec go run ./internal/commands/cmd/feluqa-tools "$@"
