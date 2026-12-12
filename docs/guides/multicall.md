# Multicall

Load many realm values in one HTTP request, like Ethereum's Multicall. Gno nodes accept JSON-RPC batches, so no contract is involved.

## Go

```go
c := rpc.New(os.Getenv("SCRIBE_RPC_URL"))
tavern := tavernclient.New()   // generated client: methods return runtime.Query

res, err := c.QEvalMany([]runtime.Query{
    tavern.TabOf(alice),
    tavern.TabOf(bob),
    tavern.Render(""),
})
if err != nil { … }           // the whole request failed
for _, r := range res {
    if r.Err != nil { … }     // this one query failed; the others are still fine
    fmt.Println(r.Query.Expr, r.Value)
}
```

## CLI

```bash
scribe multicall --rpc $SCRIBE_RPC_URL --pkg gno.land/r/me/tavernbank 'TabOf("g1…")' 'TabOf("g1…")' 'Render("")'
```

## Notes

- Values come back in `vm/qeval` form, e.g. `(450 int64)`.
- Node operators can cap batch size; a refused batch is an error for the whole call.
- Status: tested against a fake node, and VERIFIED live on Onyx (`onyx-1`) on 2026-12-12: `TotalSupply()`, `BalanceOf(...)` and `Render("")` of `gno.land/r/gnoland/wugnot` in one batch request (0.9 s).
