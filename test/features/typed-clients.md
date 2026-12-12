# Test spec: typed clients

| # | Given | When | Then | Test |
|---|---|---|---|---|
| 1 | foo20 source | `abi.FromSource` | path from gnomod.toml; `Transfer` crossing with (address, int64); `Allowance` 2-param query; `init` and unexported funcs absent; doc comments kept | `lib/abi/abi_test.go` |
| 2 | qfuncs JSON with `.uverse.realm` first param | `abi.FromQFuncs` | function crossing, realm param dropped | `lib/abi/abi_test.go` |
| 3 | a function with a pointer param | `Generate` | not generated; listed as skipped with reason | `lib/codegen/codegen_test.go` |
| 4 | param named `type` and `c`, versioned path `.../v0` | `Generate` | `type_`, `c_`; package name from the element before `v0` | `lib/codegen/codegen_test.go` |
| 5 | generated foo20 client | build `Transfer`, decode its `Msg` | compiles; title "Send 1,000 FOO to …" | `examples/foo20client/example_test.go` |
| 6 | live testnet | `scribe abi --rpc` on foo20 | same functions as from source | manual, NOT VERIFIED yet |
