# ADR 002: Crossing functions become calls; everything else becomes queries

**Status:** Accepted

## Context

The VM refuses `MsgCall` on a function whose first parameter is not `cur realm` ("non-crossing and cannot be called with MsgCall; query with vm/qeval or use MsgRun", `gno.land/pkg/sdk/vm/keeper.go`).

## Decision

Generated methods for crossing functions return `runtime.Call`. Methods for other exported functions return `runtime.Query` (a `vm/qeval` expression). The `cur realm` parameter is never exposed.

## Consequences

- A developer cannot build a transaction the chain will reject for this reason.
- Calling a non-crossing function inside a transaction needs `MsgRun`; that's out of scope.
