# Module map

| Module | Job |
|---|---|
| `app/scribe` | CLI: `abi`, `gen`, `descriptor`, `decode` |
| `lib/abi` | Realm interface (`Realm`, `Func`, `Param`) from `.gno` source or `vm/qfuncs`; Gno → Go type mapping |
| `lib/rpc` | `abci_query` client: `QueryFuncs`, `QEval` |
| `lib/codegen` | Generates the typed Go client |
| `lib/runtime` | `Call`, `Query`, `CallOpt`, argument encoders, `Address` |
| `lib/clearsign` | `Decode`, `Preview`, `Text()`, descriptors and registry, coin formatting |
| `adapters/gnoclient` | `ToMsgCall`, `Preview`, `CallSafely` over gno's gnoclient (separate module) |
| `examples/foo20client` | Generated client for foo20 + end-to-end example test |
| `examples/tavernbankclient` | Generated client for the demo realm |
| `blockchain/realms/tavernbank` | Demo Gno realm |
| `registry` | Clear-signing descriptors |
| `lib/session` | Session keys, grants, guard, sign bytes, account parsing |
| `lib/rpc/batch.go` | Multicall |
| `ts/session-kit` | Browser session kit (TS) |
| `scripts/sessionvector` | Writes the Go→TS session test vector |
| `app/web-demo` | Live demo page (GitHub Pages) |
