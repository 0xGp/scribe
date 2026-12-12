# Architecture

Scribe is one Go module with two halves that share one model of a realm's interface:

- **Typed clients** (like Ethereum's `abigen`): realm interface → generated Go methods.
- **Session kit** (like ERC-7715): approve once, then act without a popup, on Gno's built-in session keys.
- **Clear signing** (like EIP-712 + ERC-7730): transaction → plain-language preview with risk warnings.

Both start from `lib/abi`, so a realm's parameter names, types and doc comments feed both the generated client and the wallet preview.

| Part | Where it runs | Job |
|---|---|---|
| `lib/abi` | developer machine, CI | Reads a realm's exported functions from `.gno` source (Go parser) or from the `vm/qfuncs` query. Marks crossing functions (first param `cur realm`), which are the only ones a transaction can call. |
| `lib/rpc` | developer machine | Minimal JSON-RPC client: `abci_query` for `vm/qfuncs` and `vm/qeval`. Standard library only. |
| `lib/codegen` | developer machine, CI | Writes a gofmt-clean Go client. Crossing functions → methods returning `runtime.Call`; others → methods returning `runtime.Query`. Unsupported parameter types are listed as skipped. |
| `lib/session` | dApp backend, CLI | Session keys (ed25519), scoped grants, guard mirroring the chain's check, exact sign bytes, session signatures, revoke (ADR 005). |
| `ts/session-kit` | browser / Node | Same as `lib/session` in TypeScript, byte-identical (shared test vector); IndexedDB key storage; broadcast is TODO. |
| `lib/rpc/batch.go` | dApp backend, CLI | Multicall: many `vm/qeval` reads in one JSON-RPC batch. |
| `app/web-demo` (planned) | browser | Grant once with Adena, then popup-free actions. |
| `lib/runtime` | inside the developer's app | What generated code depends on: `Call`, `Query`, argument encoders, `Call.Msg()` to produce the amino JSON message. No third-party dependencies. |
| `lib/clearsign` | wallet, CLI, backend, CI | Decodes `std.Tx`, sign documents, single messages. Uses descriptors from `registry/` to render intents; warns on unknown realms, coins sent, unlimited approvals, `MsgRun`, and broad session grants. |
| `registry/` | shipped with the tool | One JSON descriptor per realm (ERC-7730 style). `verified: true` only after a person reviews it. |
| `adapters/gnoclient` | inside the developer's app | Separate Go module that depends on gno: converts `runtime.Call` to `vm.MsgCall`, previews the exact transaction, signs only after confirmation. |
| `app/scribe` | developer machine | CLI front end for all of the above. `decode` exits with status 3 on a danger warning so scripts can refuse to sign. |
| `blockchain/realms/tavernbank` | Gno.land testnet | Demo realm the clients and previews are shown against. |

See the diagram in [diagrams/architecture.md](diagrams/architecture.md).

## Data flow

```text
.gno source ─┐                    ┌─► codegen ─► client.go ─► runtime.Call ─┐
             ├─► abi.Realm ───────┤                                         │
vm/qfuncs  ──┘                    └─► descriptor (starter) ─► registry/     │
                                                                │           ▼
                       wallet / gnokey / app  ◄── Preview ◄── clearsign.Decode(tx JSON)
```

## Gno facts the design relies on

These were read from the gno source (commit `a9d308e`, 10 Dec 2026):

- `MsgCall` only works on crossing functions: the VM refuses a function whose first parameter is not `.uverse.realm` (`gno.land/pkg/sdk/vm/keeper.go`). Other exported functions are read with `vm/qeval`.
- `vm/qfuncs` returns `[{FuncName, Params:[{Name,Type,Value}], Results}]` (`vm/types.go`).
- MsgCall arguments are strings: canonical decimal for numbers, standard base64 for `[]byte` and `[N]byte` (`vm/convert.go`).
- Message amino types: `/vm.m_call`, `/vm.m_run`, `/vm.m_addpkg`, `/bank.MsgSend`, `/auth.m_create_session`, `/auth.m_revoke_session`, `/auth.m_revoke_all_sessions`.
- Session signatures: `std.Signature` with `session_addr`; sign bytes use the session account's own account number and sequence; session keys may be ed25519; network fees count against the spend limit; auth messages and add_package are always denied to sessions (`tm2/pkg/sdk/auth/ante.go`, `gno.land/pkg/gnoland/app.go`).
- The node accepts JSON-RPC batches (`tm2/pkg/bft/rpc/lib/server/handlers.go`).
- Session allow-paths grammar: `*`, `vm/exec`, `vm/exec:<realm path>` (also matches realms under it), `vm/run`, `bank/send`, `bank/multisend` (`gno.land/pkg/gnoland/allow_paths.go`). Empty spend limit = no spending.
