# Typed realm clients (Go)

Calling a realm with gno's client means building `vm.MsgCall{Func: "Transfer", Args: []string{"g1…", "10000000"}}` by hand: string arguments, no type checks, easy to get a number format wrong. `scribe gen` writes a typed method per realm function instead, like `abigen` does for Solidity.

## 1. Generate

For a project, list your realms once in `scribe.json` and generate them all:

```bash
scribe init gno.land/r/demo/foo --net onyx   # writes scribe.json for that realm (none given: a wugnot example)
scribe gen           # writes every client listed there
```

```json
{
  "network": "onyx",
  "realms": [
    { "pkg": "gno.land/r/gnoland/wugnot", "out": "internal/wugnot/client.go", "package": "wugnot" },
    { "src": "./realms/tavernbank", "out": "internal/tavern/client.go", "package": "tavern" }
  ]
}
```

`pkg` reads a deployed realm from the network; `src` reads a local folder (works offline). Commit the generated files, and keep them current in CI:

```bash
scribe gen --check   # exit 1 and a list of stale clients if a realm changed
```

One realm, no config:

```bash
scribe gen ./realms/tavernbank -o internal/tavern/client.go --package tavern
scribe gen gno.land/r/gnoland/wugnot -o internal/wugnot/client.go
```

Look before you generate: `scribe inspect gno.land/r/gnoland/wugnot` lists the calls (sign a transaction) and queries (free reads).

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

- `scribe abi <realm>` prints the interface as JSON (for tools); `scribe inspect <realm>` prints it for people.
- `scribe descriptor <realm>` writes a starter clear-signing description from the same interface ([clear signing guide](clear-signing.md)).
- TypeScript: use gno-js-client's own generator (`gno-gen-module`); Scribe doesn't duplicate it.
