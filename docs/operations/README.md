# Operations log

Evidence for VERIFIED claims: test runs, transaction hashes, links.

| Doc | What's in it |
|---|---|
| [test-report.md](test-report.md) | What was tested, how, the result, and what is not tested yet |
| [bugs.md](bugs.md) | Bugs and issues found, with cause, fix and state |
| [live-output.md](live-output.md) | Real command output from the Onyx testnet |
| [transactions.md](transactions.md) | Every live transaction, accounts and deployed packages |

| Date | What | Result | Evidence |
|---|---|---|---|
| 2026-12-12 | `./scripts/check.sh` (gofmt, vet, tests: abi, codegen, clearsign, rpc, runtime, examples) | VERIFIED offline | test output in commit message of `feat/sdk-v0` |
| 2026-12-12 | Generator on the real foo20 source; generated client compiles and its call decodes to "Send 1,000 FOO to …" | VERIFIED offline | `examples/foo20client/example_test.go` |
| 2026-12-12 | Session kit: Go tests; TS kit reproduces the Go vector (address, grant, sign bytes, signature); CLI grant → sign → guard refusal → revoke | VERIFIED offline | `./scripts/check.sh` output |
| 2026-12-12 | Multicall against a fake batch node | VERIFIED offline | `TestQEvalMany` |
| 2026-12-12 | TS `SessionClient` vs a fake node: tx decodes with tm2-js-client, signature verifies over the right sequence, out-of-scope and expired calls never sent | VERIFIED offline | `ts/session-kit/test/chain.test.mjs` |
| 2026-12-12 | Session fees: chain minimum + 100% instead of 1 GNOT (bug B4); CLI reads the live gas price from `auth/gasprice` | VERIFIED offline + live price read | `TestFee`, `test/fee.test.mjs`; `scribe session grant --rpc` on Onyx chose 2000ugnot for 1M gas |
| — | Session sign bytes vs gnokey; live session-signed tx | NOT VERIFIED | needs tavernbank live on Onyx |
| 2026-12-12 | `scribe abi --rpc` on Onyx: `r/sys/users`, `r/gov/dao`, `r/gnoland/blog`, `r/sys/names`, `r/gnoland/wugnot` | VERIFIED live | RPC `https://rpc.latest.testnets.gno.land:443`, chain `onyx-1` |
| 2026-12-12 | Live nodes spell the `realm` type as its sealed interface, so `scribe gen --rpc` skipped every crossing (write) function. Fixed in `abi.IsRealmType` | VERIFIED live + offline | `TestFromQFuncsLiveRealmType` (fixture `test/fixtures/qfuncs_wugnot_onyx.json`); live wugnot client: 9 functions, 0 skipped |
| 2026-12-12 | `scribe multicall` on Onyx: 3 wugnot reads in one batch | VERIFIED live | 0.9 s; node accepts JSON-RPC batches |
| 2026-12-12 | Onyx sometimes answers in over 15 s; RPC client timeout raised to 30 s | VERIFIED live | earlier runs failed with `Client.Timeout exceeded` |
| 2026-12-12 | RPC retries once on timeout and on HTTP 502/503/504; `--timeout` and `-v` flags; node errors shown in one line (bugs B2, B5, B8) | VERIFIED offline + live | `lib/rpc/retry_test.go`; live `abi`/`multicall` on Onyx, 3 rounds, all answered |
| 2026-12-12 | `adapters/gnoclient` compiles and vets against gno v1.8.1 (Go 1.27.5) | VERIFIED build | `go build ./... && go vet ./...` in `adapters/gnoclient`; CI job `adapter` |
| — | `adapters/gnoclient` one real transaction | NOT VERIFIED | needs testnet + funded key |
| 2026-12-12 | `tavernbank` deployed to Onyx as `gno.land/r/g1tdw9evet6kts0xjg499tvknwaxz4zzqqugjyxf/tavernbank` (gnokey addpkg) | VERIFIED on chain | tx `7dd003067289e0658456be50b518b54f8089703177f8ced0f8f5e71aae082329`, height 1810196, `success:true`, gas 5,164,413 |
| — | Read the deployed tavernbank (`scribe abi --rpc`, multicall) | NOT VERIFIED | Onyx serves a new package only after its checker passes it; the checker (gpas.onyx.testnets.gno.land) was degraded, last pass 05:11Z, so the package is "not found" until it catches up |
| — | `tavernbank` `gno test` | NOT VERIFIED | needs gno toolchain |

## Testnet notes (Onyx)

- Minimum gas price is 1 ugnot per 1,000 gas: `-gas-fee` must be at least `gas-wanted / 1000` ugnot, or the node answers `insufficient fees`.
- You can deploy only under your own namespace: `gno.land/r/<your g1 address>/...` (or a registered name).
- A new package is served only after the package checker passes it; look it up at https://gpas.onyx.testnets.gno.land/?path=<pkgpath>.
