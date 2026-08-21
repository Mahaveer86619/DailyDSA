#!/usr/bin/env bash
# Thin wrapper around `go run ./cmd/seed` for anyone who'd rather not
# remember the module path. Forwards all args, e.g.:
#   ./scripts/seed.sh -reset
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
go run ./cmd/seed "$@"
