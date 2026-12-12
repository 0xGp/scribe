# Operations log

Evidence for VERIFIED claims: test runs, transaction hashes, links.

| Date | What | Result | Evidence |
|---|---|---|---|
| 2026-12-12 | `./scripts/check.sh` (gofmt, vet, tests: abi, codegen, clearsign, rpc, runtime, examples) | VERIFIED offline | test output in commit message of `feat/sdk-v0` |
| 2026-12-12 | Generator on the real foo20 source; generated client compiles and its call decodes to "Send 1,000 FOO to …" | VERIFIED offline | `examples/foo20client/example_test.go` |
| 2026-12-12 | Session kit: Go tests; TS kit reproduces the Go vector (address, grant, sign bytes, signature); CLI grant → sign → guard refusal → revoke | VERIFIED offline | `./scripts/check.sh` output |
| 2026-12-12 | Multicall against a fake batch node | VERIFIED offline | `TestQEvalMany` |
| 2026-12-12 | TS `SessionClient` vs a fake node: tx decodes with tm2-js-client, signature verifies over the right sequence, out-of-scope and expired calls never sent | VERIFIED offline | `ts/session-kit/test/chain.test.mjs` |
| — | Session sign bytes vs gnokey; live session-signed tx | NOT VERIFIED | needs testnet |
| 2026-12-12 | `scribe abi --rpc` on Onyx: `r/sys/users`, `r/gov/dao`, `r/gnoland/blog`, `r/sys/names`, `r/gnoland/wugnot` | VERIFIED live | RPC `https://rpc.latest.testnets.gno.land:443`, chain `onyx-1` |
| 2026-12-12 | Live nodes spell the `realm` type as its sealed interface, so `scribe gen --rpc` skipped every crossing (write) function. Fixed in `abi.IsRealmType` | VERIFIED live + offline | `TestFromQFuncsLiveRealmType` (fixture `test/fixtures/qfuncs_wugnot_onyx.json`); live wugnot client: 9 functions, 0 skipped |
| 2026-12-12 | `scribe multicall` on Onyx: 3 wugnot reads in one batch | VERIFIED live | 0.9 s; node accepts JSON-RPC batches |
| 2026-12-12 | Onyx sometimes answers in over 15 s; RPC client timeout raised to 30 s | VERIFIED live | earlier runs failed with `Client.Timeout exceeded` |
| 2026-12-12 | `adapters/gnoclient` compiles and vets against gno v1.8.1 (Go 1.27.5) | VERIFIED build | `go build ./... && go vet ./...` in `adapters/gnoclient`; CI job `adapter` |
| — | `adapters/gnoclient` one real transaction | NOT VERIFIED | needs testnet + funded key |
| — | `tavernbank` `gno test` + deploy | NOT VERIFIED | needs gno toolchain |
