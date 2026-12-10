#!/usr/bin/env bash
# Portable launcher for the repository's Go maintenance commands.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT"
export GOWORK=off
export GOFLAGS="${GOFLAGS:--mod=mod}"
exec go run ./internal/commands/cmd/feluqa-tools "$@"
