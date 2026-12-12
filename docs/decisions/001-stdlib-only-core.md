# ADR 001: The core SDK uses only the Go standard library

**Status:** Accepted

## Context

The official gno Go packages (gnoclient, vm, tm2) pull a large dependency tree and need Go 1.25.9+. Generated clients end up inside other people's apps, and a wallet that only wants the decoder shouldn't inherit the whole node.

## Decision

`lib/` and `app/` import only the standard library. Generated code depends only on `lib/runtime`. Anything that needs gno types lives in `adapters/gnoclient`, a separate Go module.

## Consequences

- Easy to embed: `go get github.com/0xGp/scribe` adds nothing else.
- `lib/clearsign` reads amino JSON with `encoding/json`, so it must track message field names by hand. Fixtures in `test/fixtures/` pin them; re-check them when gno changes message types.
- Do not import `github.com/gnolang/gno` from `lib/`.
