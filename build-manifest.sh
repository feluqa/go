#!/usr/bin/env bash
# Portable wrapper for the Go manifest builder.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT"
export GOWORK=off
export GOFLAGS="${GOFLAGS:--mod=mod}"
exec go run ./internal/commands/cmd/feluqa-tools manifest:build "$@"
