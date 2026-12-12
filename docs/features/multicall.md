# Feature: multicall (batched reads)

**The Ethereum idea:** the Multicall contract bundles many `eth_call` reads into one request, so a dApp page loads with one round trip instead of dozens.

**On Gno:** each read is a `vm/qeval` query. The tm2 node accepts JSON-RPC batches (`tm2/pkg/bft/rpc/lib/server/handlers.go`), so no contract is needed: Scribe sends all queries in one HTTP request.

```go
res, err := rpc.New(url).QEvalMany([]runtime.Query{
    tavern.TabOf(alice), tavern.TabOf(bob), foo.BalanceOf(alice),
})
// res[i].Value or res[i].Err: one failing read doesn't sink the others
```

```bash
scribe read gno.land/r/me/tavernbank 'TabOf("g1…")' 'Render("")'
// browser: read(pkg, exprs) from scribe-session-kit (plain fetch)
```

Works directly with the `runtime.Query` values that generated Go clients return.

**Limits:** the node operator sets a maximum batch size; a refused batch is reported as an error for the whole call.

**Code:** `lib/rpc/batch.go`, `app/scribe/session.go` (`runMulticall`). Tests: `lib/rpc/rpc_test.go` (`TestQEvalMany`, fake node). Live testnet: VERIFIED on Onyx 2026-12-12 (three wugnot reads in one batch).
