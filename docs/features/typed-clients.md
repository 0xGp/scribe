# Feature: typed realm clients

**What the developer can do:** run `scribe gen` on a realm (source folder, saved `vm/qfuncs` JSON, or a live node) and get a Go file with one method per exported function.

```bash
scribe gen ./realms/tavernbank --package tavern -o tavern/client.go
scribe gen gno.land/r/gnoland/wugnot -o wugnot/client.go     # Onyx by default
scribe init && scribe gen && scribe gen --check            # every realm in scribe.json; --check for CI
```

```go
foo := foo20client.New()
call := foo.Transfer("g1…", 1_000*10_000)              // runtime.Call → sign it
q := foo.BalanceOf("g1…")                              // runtime.Query → vm/qeval
call = foo.Approve(spender, 50, runtime.WithSend("1ugnot"))
fork := foo20client.At("gno.land/r/me/foo20fork")       // same interface, other path
```

**Rules:**

- Crossing functions (first param `cur realm`) → method returns `runtime.Call`, with `opts ...runtime.CallOpt` for coins and deposit.
- Other exported functions → method returns `runtime.Query`, because the VM refuses MsgCall on them.
- Supported parameter types: `bool`, all int/uint sizes, `float32/64`, `string`, `address`, `[]byte`, `[N]byte`.
- Functions with any other parameter type are not generated; they are listed under "Skipped functions" with the reason.
- Doc comments from the source are copied onto the methods. The Gno signature is shown on each method.
- Parameter names that clash with Go keywords or the receiver get a `_` suffix.

**What the system refuses:** unknown input source; `--funcs` or `--rpc` without `--pkg`.

**Code:** `lib/abi`, `lib/codegen`, `lib/runtime`, `app/scribe`. Tests: `lib/codegen/codegen_test.go`, `examples/foo20client/example_test.go`.
