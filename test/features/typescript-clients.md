# Test spec: TypeScript clients

| # | Given | When | Then | Test |
|---|---|---|---|---|
| 1 | foo20 source | `scribe gen --lang ts` | `transfer({ to: string, amount: bigint })` returns a Call; `balanceOf({ owner })` returns a Query; JSDoc from doc comments | `lib/codegen/ts_test.go` (golden file) |
| 2 | generated foo20 + tavernbank modules | `tsc --strict --noEmit` | no errors | `examples/ts/` check in `scripts/check.sh` |
| 3 | `transfer({ to, amount: 10_000_000n }).msg(me)` | encode | `{ type: "/vm.m_call", value: { caller: me, send: "", pkg_path: "gno.land/r/demo/defi/foo20", func: "Transfer", args: [to, "10000000"] } }` | `ts/runtime` unit test (`node --test`) |
| 4 | that message wrapped in `{ msg: [...] }` | `scribe decode` (Go) | "Send 1,000 FOO to …": TS output and Go decoder agree | cross-language test |
| 5 | `Uint8Array([104,105])` arg | encode | `"aGk="` | `ts/runtime` unit test |
| 6 | param of pointer type | gen | function skipped, listed with reason, same as Go | `lib/codegen/ts_test.go` |
| 7 | Adena installed, testnet | demo page: Order an ale | wallet shows the call; tx hash recorded | manual, logged in `docs/operations/README.md` |
