# Typed realm clients (Go)

Calling a realm with gno's client means building `vm.MsgCall{Func: "Transfer", Args: []string{"g1…", "10000000"}}` by hand: string arguments, no type checks, easy to get a number format wrong. `scribe gen` writes a typed method per realm function instead, like `abigen` does for Solidity.

## 1. Generate

From the realm's source folder (works offline):

```bash
scribe gen --src ./realms/tavernbank --package tavern --out internal/tavern/client.go
```

From a deployed realm:

```bash
scribe gen --rpc $SCRIBE_RPC_URL --pkg gno.land/r/gnoland/wugnot --package wugnot --out internal/wugnot/client.go
```

Re-run it when the realm changes. Commit the generated file.

## 2. What you get

For each exported realm function:

| Realm function | Generated method | Returns |
|---|---|---|
| `func Transfer(cur realm, to address, amount int64)` | `Transfer(to runtime.Address, amount int64, opts ...runtime.CallOpt)` | `runtime.Call`: a transaction message |
| `func BalanceOf(owner address) int64` | `BalanceOf(owner runtime.Address)` | `runtime.Query`: a read-only `vm/qeval` expression |

Only functions whose first parameter is `cur realm` can be called by a transaction; Gno rejects the rest. The generator follows that rule, so you can't build a call the chain will refuse for this reason.

Functions with parameter types a transaction can't carry (structs, pointers, maps, other slices) are listed at the bottom of the file under "Skipped functions", with the reason.

Supported types: `bool`, all int/uint sizes, `float32/64`, `string`, `address`, `[]byte`, `[N]byte`. Numbers are encoded in the canonical form the chain checks; bytes as base64.

## 3. Use it

```go
foo := foo20.New()                       // or foo20.At("gno.land/r/me/foo20fork")

call := foo.Transfer("g1us84…", 1_000*10_000)               // 1,000 FOO (4 decimals)
call = foo.Approve(spender, 50, runtime.WithSend("1ugnot"))   // attach coins
msg := call.Msg(myAddress)                                    // amino JSON message

q := foo.BalanceOf("g1us84…")            // q.String() = gno.land/r/demo/defi/foo20.BalanceOf("g1us84…")
```

**Read** with the node client:

```go
out, err := rpc.New(os.Getenv("SCRIBE_RPC_URL")).QEval(q.PkgPath, q.Expr)
```

**Preview and send** with gno's client, through the adapter:

```go
import scribegno "github.com/0xGp/scribe/adapters/gnoclient"

res, err := scribegno.CallSafely(client, cfg, registry, func(p clearsign.Preview) bool {
    fmt.Print(p.Text())                        // show the user what they sign
    return p.MaxLevel() != clearsign.Danger
}, foo.Transfer(to, amount))
```

The adapter compiles against gno v1.8.1 (needs Go 1.25.9+) and CI builds it on every push. A real transaction through it is NOT VERIFIED yet.

## Tips

- `scribe abi --src DIR` prints the interface as JSON if you want to inspect it.
- `scribe descriptor --src DIR` writes a starter clear-signing description from the same interface ([clear signing guide](clear-signing.md)).
- TypeScript: use gno-js-client's own generator (`gno-gen-module`); Scribe doesn't duplicate it.
