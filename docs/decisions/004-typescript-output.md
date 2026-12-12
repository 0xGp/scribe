# ADR 004: TypeScript clients produce plain wallet messages

**Status:** Rejected (12 Dec 2026). gno-js-client 2.0.2 already generates TypeScript realm clients; a second generator would duplicate it. Replaced in the plan by the session kit (ADR 005) and multicall. The wallet-agnostic message idea may be offered to gno-js-client later.

## Context

Front ends on Gno sign through browser wallets (Adena's `DoContract` takes `{ type: "/vm.m_call", value: { caller, send, pkg_path, func, args } }`) or through gno-js-client's `GnoWallet`. gno-js-client 2.0.2 already generates clients bound to `GnoWallet`.

## Decision

`scribe gen --lang ts` writes modules whose call functions return a `Call` with a `msg(caller)` method producing the plain message object above. They depend only on `ts/runtime`, which has no dependencies. Big integer types use `bigint`, matching gno-js-client.

## Consequences

- Works with Adena, the Adena SDK, gno-js-client, or a custom signer, without Scribe depending on any of them.
- The message is the same JSON the clear-signing decoder reads, so one preview path serves Go and TS.
- Scribe does not send transactions itself in TS; the wallet does.
- Revisit if gno-js-client's generator adopts wallet-agnostic messages: then offer to contribute instead of competing.
