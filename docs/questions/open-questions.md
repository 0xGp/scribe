# Open questions

Suggestions that are not in scope. Do not build these until the owner accepts them.

| # | Question | Status |
|---|---|---|
| 1 | Final project name. "Scribe" is a placeholder; the rules forbid names starting with "Gno". | open |
| 2 | Testnet chain ID: third-party entries say `onyx-1`. Confirm on the official docs before deploying. | open |
| 3 | Can a realm be deployed under `gno.land/r/scribe/...` on the testnet, or must it be under the deployer's address or username? Change `gnomod.toml` accordingly. | open |
| 4 | Build `scribe session` before the deadline, or leave it to v0.2? | decided 12 Dec: v0.2, to make room for TypeScript |
| 6 | ADR 004: accept TS output as plain wallet messages (Adena `DoContract` shape) rather than binding to gno-js-client's `GnoWallet`? | open |
| 7 | npm package name for `ts/runtime` (placeholder `@scribe-gno/runtime`), and whether to publish before the deadline. | open |
| 8 | Confirm Adena's current `DoContract` message shape on the testnet (docs.gno.land shows `{ type: "/vm.m_call", value: {...} }`). | open |
| 5 | Exact `vm/qfuncs` JSON on the live chain: the fixture was written from `vm/types.go`, not captured live. | open |
