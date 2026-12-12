#!/usr/bin/env bash
# Runs the checks every commit must pass: formatting, vet, Go tests, and the
# TypeScript session kit's tests (when Node is installed).
set -euo pipefail
cd "$(dirname "$0")/.."
unformatted=$(gofmt -l app lib examples scripts)
if [ -n "$unformatted" ]; then
  echo "gofmt needed:"; echo "$unformatted"; exit 1
fi
go vet ./...
go test ./...
if command -v node >/dev/null; then
  (cd ts/session-kit && { [ -d node_modules ] || npm install --no-audit --no-fund --silent; } && npm test --silent)
else
  echo "node not installed: skipped ts/session-kit tests"
fi
