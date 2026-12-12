# Feature: TypeScript realm clients

**Status:** planned for the hackathon (v0.1). Not built yet.

**What the developer can do:** run `scribe gen --lang ts` on a realm and get a TypeScript module with one typed function per exported realm function. The output works with any Gno wallet in the browser or Node.

```bash
scribe gen --lang ts --src ./blockchain/realms/tavernbank --out web/src/realms/tavernbank.ts
scribe gen --lang ts --rpc https://rpc.latest.testnets.gno.land:443 --pkg gno.land/r/demo/defi/foo20 --out foo20.ts
```

```ts
import { foo20 } from "./realms/foo20";
import { preview } from "@scribe-gno/clearsign"; // stretch goal

const call = foo20.transfer({ to: "g1…", amount: 10_000_000n });  // typed
const msg = call.msg(myAddress);           // { type: "/vm.m_call", value: { caller, send, pkg_path, func, args } }

// Adena browser wallet
await window.adena.DoContract({ messages: [msg], gasFee: 1, gasWanted: 3_000_000 });

// Read-only
const q = foo20.balanceOf({ owner: "g1…" });  // { pkgPath, expr } → vm/qeval
```

## Why build one when gno-js-client has a generator

`@gnolang/gno-js-client` 2.0.2 ships `gno-gen-module`, which writes query and tx clients bound to its `GnoWallet` (`GnoWallet.addRealm([...])`). Scribe's output aims at what that doesn't cover:

| | gno-js-client `gno-gen-module` | Scribe `gen --lang ts` |
|---|---|---|
| Input | realm path + `--remote` RPC (required) | `.gno` source (offline), saved qfuncs JSON, or RPC |
| Output bound to | `GnoWallet` from gno-js-client | plain message objects: no wallet dependency |
| Browser wallets (Adena) | not mentioned in its docs | message shape matches Adena's `DoContract` |
| Calls vs queries | not described in its docs | crossing → call, other → query (ADR 002), same as the Go generator |
| Doc comments | not mentioned | copied to JSDoc |
| Preview before signing | none | same descriptors as Go; TS preview is a stretch goal |

Type mapping follows gno-js-client's so values move between the two without conversion: `int`/`int64`/`uint`/`uint64` → `bigint`; smaller ints and floats → `number`; `bool` → `boolean`; `string` and `address` → `string`; `[]byte`/`[N]byte` → `Uint8Array` (encoded as base64).

## Rules

- Same function selection and skipped-function report as the Go generator (shared `lib/abi`).
- Function and parameter names in camelCase; parameters passed as one object so call sites stay readable (`transfer({ to, amount })`).
- Arguments encoded in the VM's canonical form (decimal numbers, base64 bytes), from the small `ts/runtime` package. Generated modules import nothing else.
- The output must pass `tsc --strict --noEmit`.

## Where the code will live

| Path | What |
|---|---|
| `lib/codegen/ts.go` | TS template, same input as the Go generator |
| `lib/codegen/ts_test.go` | golden tests on foo20 and tavernbank |
| `ts/runtime/` | npm package: encoders, `Call.msg()`, `Query` (zero dependencies) |
| `ts/clearsign/` | stretch: preview in the browser from the same `registry/*.json` |
| `examples/ts/` | generated foo20 and tavernbank modules + `tsc` check |
| `app/web-demo/` | one-page demo: connect Adena, build a call, show the preview, sign |

## What the system refuses

Same as the Go generator: unknown input source, `--funcs`/`--rpc` without `--pkg`, unknown `--lang`.
