# SCOPE

## End goal

A Gno developer runs one command to get a typed Go or TypeScript client for any realm, and anyone about to sign a Gno transaction sees in plain words what it does, with warnings for risky patterns. Shown on the Gno.land testnet for the Gnome Tavern Hackathon (deadline 18 Dec 2026, 01:00 UTC).

## In scope

| # | Item | Where |
|---|---|---|
| 1 | Read a realm's interface from its `.gno` source or from the `vm/qfuncs` query | `lib/abi/`, `lib/rpc/` |
| 2 | Generate a typed Go client: calls for crossing functions, queries for the rest | `lib/codegen/`, `lib/runtime/` |
| 3 | Decode a transaction or sign document into a plain-language preview | `lib/clearsign/` |
| 4 | Realm descriptors (ERC-7730 style) and a starter-descriptor generator | `lib/clearsign/descriptor.go`, `registry/` |
| 5 | Plain-language previews of session-key grants (Gno's built-in delegated keys) | `lib/clearsign/decode.go` |
| 6 | CLI: `abi`, `gen`, `descriptor`, `decode` | `app/scribe/` |
| 7 | Bridge to gno's official Go client: preview, confirm, then sign | `adapters/gnoclient/` |
| 8 | Demo realm deployed on the testnet | `blockchain/realms/tavernbank/` |
| 9 | TypeScript client generator (`scribe gen --lang ts`) producing wallet-ready messages, plus its zero-dependency runtime | `lib/codegen/ts.go`, `ts/runtime/` |
| 10 | One-page web demo: generated TS client → preview → Adena signs | `app/web-demo/` |

## Out of scope (for the hackathon)

- A new signing format. Gno already signs a sorted JSON sign document; the gap is how it's shown, not how it's encoded.
- A browser wallet or wallet extension UI.
- Generators for languages other than Go and TypeScript.
- The `scribe session` builder (moved to v0.2 to make room for TypeScript).
- Browser-side clear-signing preview (`ts/clearsign`) is a stretch goal, not required.
- Storing descriptors on-chain (roadmap).
- Transaction simulation previews (roadmap).

## Definition of done

A task is done only when all are true:

1. It is in scope.
2. Code has a short comment on every function: what it does, inputs, outputs, errors.
3. A test or a test spec exists and was run.
4. The feature doc and the file list are updated.
5. Evidence is attached. NOT VERIFIED is not done.
