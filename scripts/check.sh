#!/usr/bin/env bash
# Runs the checks every commit must pass: formatting, vet, tests.
set -euo pipefail
cd "$(dirname "$0")/.."
unformatted=$(gofmt -l app lib examples)
if [ -n "$unformatted" ]; then
  echo "gofmt needed:"; echo "$unformatted"; exit 1
fi
go vet ./...
go test ./...
