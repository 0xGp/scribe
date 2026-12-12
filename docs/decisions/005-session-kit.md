# ADR 005: dApp session kit on Gno's built-in sessions

**Status:** Proposed

## Context

dApps want users to approve once and then act without a popup per action (ERC-7715 on Ethereum). Gno already enforces sessions in the protocol: allowed realms, spend limit per period, expiry. No dApp-side library exists.

## Decision

- Session keys are **ed25519**: accepted by `MsgCreateSession`, available in Go's standard library and in WebCrypto, so neither side needs a crypto dependency.
- Policies name realms only. The kit never emits `*` or `vm/run`.
- Default TTL 24h.
- A client-side **guard** mirrors the chain's check and runs before every session signature.
- **Sign bytes are reproduced, not imported**: Go standard library and a Go-compatible JSON encoder in TS. A shared test vector keeps them identical.
- Only broadcasting (amino binary) uses gno code: `adapters/gnoclient` in Go, `@gnolang/tm2-js-client` in the browser.

## Consequences

- No wallet changes are needed after the grant. The grant itself must be signed by the user's wallet; if Adena does not sign `MsgCreateSession`, the demo uses gnokey for the grant.
- If the chain changes sign-doc rules, both implementations break together; the live check in the test spec (row 4) catches it.
- Fees count against the spend limit: policies must budget for them.
