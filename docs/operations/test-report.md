# Test report

What was tested, how, and the result. Run on 2026-12-12, macOS (arm64), Go 1.27.5, Node 24.20.0.
Raw command output: [live-output.md](live-output.md). Transactions: [transactions.md](transactions.md). Bugs: [bugs.md](bugs.md).

**Summary:** every offline test passes, and on the live Onyx testnet `abi --rpc`, `gen --rpc` and `multicall` work. The live run found one high-severity bug ([B1](bugs.md#b1-gen---rpc-skipped-every-write-function-on-live-realms)), now fixed. The demo realm is deployed but not yet served by Onyx ([E1](bugs.md#e1-onyx-package-checker-is-stale-new-packages-not-served)), so nothing that needs it has run on Onyx. On 2026-12-12 evening Onyx's RPC went down ([E2](bugs.md#e2-onyx-rpc-down)), so the realm flows ran on a **local gno v1.8.1 chain** instead: every one passed, after four fixes ([B9](bugs.md#b9-session-grant-and-revoke-ran-out-of-gas) to [B12](bugs.md#b12-gnokey-pipe-in-the-docs-would-broadcast)).

## How to reproduce

```bash
./scripts/check.sh                                     # gofmt, vet, Go tests, TS tests
go test -count=1 -run Example -v ./...                 # the guide examples
(cd adapters/gnoclient && go build ./... && go vet ./...)
R=https://rpc.latest.testnets.gno.land:443
go run ./app/scribe abi --rpc $R --pkg gno.land/r/gnoland/wugnot
go run ./app/scribe gen --rpc $R --pkg gno.land/r/gnoland/wugnot --package wugnot --out /tmp/wugnot.go
go run ./app/scribe multicall --rpc $R --pkg gno.land/r/gnoland/wugnot 'TotalSupply()' 'Render("")'
```

## Offline tests

| Feature | Test | Result |
|---|---|---|
| Realm interface (`lib/abi`) | `TestFromSourceFoo20`, `TestFromQFuncs`, `TestFromQFuncsLiveRealmType` (new), `TestIsRealmType` (new), `TestMapType`, `ExampleFromSource` | Pass |
| Typed clients (`lib/codegen`, `lib/runtime`) | codegen tests, `ExampleGenerate`, `ExampleCall_Msg`, `examples/foo20client` `Example` | Pass |
| Generated code is current | regenerated `examples/foo20client` and `examples/tavernbankclient`, `diff` against committed files | Identical |
| Clear signing (`lib/clearsign`) | decode tests (transfer, unlimited approve, `MsgRun`, unknown realm, scoped and wildcard session), `ExampleDecode` | Pass |
| Session kit, Go (`lib/session`) | session tests, `ExampleBuildGrant`, `ExampleKey_GuardedSign` | Pass |
| Session vector is current | `go run ./scripts/sessionvector`, `git diff test/fixtures/session_vector.json` | No change |
| Session kit, TS (`ts/session-kit`) | 10 tests: same address, public key, grant, sign bytes and signature as Go; guard refuses what the chain refuses; `SessionClient` vs a fake node (tx decodes with tm2-js-client, out-of-scope and expired calls never sent, refused broadcast re-reads the session) | 13/13 pass (adds fee tests) |
| Session fees (`lib/session/fee.go`, `ts/session-kit/src/fee.ts`) | `TestFee`, `TestParseGasPrice`; TS `same fees as Go`, `refuses bad input`, `explicit fee and gas override the default` | Pass ([B4](bugs.md#b4-session-commands-overpay-fees-about-1000x) fix) |
| Multicall (`lib/rpc`) | `TestQEvalMany` (fake batch node), `ExampleClient_QEvalMany` | Pass |
| RPC retry and errors (`lib/rpc`) | `TestRetryOnTimeout`, `TestRetriesRunOut`, `TestNoRetryOnRefusal`, `TestBatchRetryOnTimeout`, `TestRetryOnBadGateway`, `TestBadGatewayRunsOut`, `TestHTTPErrorNotJSON`, `TestQueryErrorIsShort`, `TestShortLog` | Pass ([B2](bugs.md#b2-rpc-requests-timed-out-on-onyx), [B5](bugs.md#b5-node-errors-print-a-full-stack-trace), [B8](bugs.md#b8-gateway-errors-showed-as-a-json-parse-error) fixes) |
| CLI (`app/scribe`) | `TestParseInterspersed` (flags after multicall expressions) | Pass |
| gnoclient adapter | `go build ./... && go vet ./...` against gno v1.8.1 | Compiles; no tests of its own |
| CI on GitHub | run [48981275499](https://github.com/0xGp/scribe/actions/runs/48981275499): jobs `test`, `adapter`, `pages` | All pass (warnings: [B7](bugs.md#b7-ci-warnings-node-20-actions-no-go-cache)) |

## Live tests (Onyx, `onyx-1`, RPC `https://rpc.latest.testnets.gno.land:443`)

| Feature | What was run | Result |
|---|---|---|
| `scribe abi --rpc` | `r/sys/users`, `r/gov/dao`, `r/gnoland/blog`, `r/sys/names`, `r/gnoland/wugnot` | Pass: interfaces read |
| `scribe abi --rpc`, missing realm | `r/demo/defi/foo20`, `r/demo/foo20`, `r/demo/boards`, `r/demo/wugnot` | Reports `package not found` in one line (was 20+ lines before the [B5](bugs.md#b5-node-errors-print-a-full-stack-trace) fix) |
| `scribe gen --rpc` | wugnot | **Failed first:** 5 write functions skipped ([B1](bugs.md#b1-gen---rpc-skipped-every-write-function-on-live-realms)). After the fix: 9 functions, 0 skipped, compiles; `Transfer` builds a valid `vm.m_call` |
| `scribe multicall` | wugnot `TotalSupply()`, `BalanceOf(<addr>)`, `Render("")` in one batch | Pass: 3 answers in 0.93 s |
| Gas price | `auth/gasprice` query; `scribe session grant --rpc` | Node answers `{"gas":"1000","price":"1ugnot"}`; grant fee 2000 ugnot for 1M gas |
| Batch support | raw JSON-RPC batch of 2 `vm/qeval` queries | Node accepts batches |
| Node speed | repeated queries | Sometimes over 15 s, sometimes HTTP 502 ([B2](bugs.md#b2-rpc-requests-timed-out-on-onyx), [B8](bugs.md#b8-gateway-errors-showed-as-a-json-parse-error)); now 30 s timeout and one retry. 3 rounds of `abi` + `multicall` after the fix: all answered |
| Simpler CLI (2026-12-12) | no flags, Onyx default: `scribe inspect` and `scribe read` on wugnot; `scribe init`, `scribe gen`, `scribe gen --check` (passes, then fails with the stale file listed after an edit); `scribe decode` with no `--registry`; `--net moon` and a bad target | Pass: 5 calls + 4 queries listed; `TotalSupply()` = 2866652509; clear one-line errors |
| Browser `read`/`inspect` (TS kit) | from Node, and from a web page on `http://localhost:8765` (cross-origin) | Pass: same calls/queries as Go, 3 reads in one request, `Nope()` gets its own error; Onyx answers CORS preflight with `access-control-allow-origin: *`; no console errors |
| Clear signing in the browser (2026-12-12) | TS `decode` on all 25 Go vector cases (fixtures, every message type, formats, Go integer parsing, dates to year 292277026596, errors); web demo grant and order previews in a browser | Pass: identical previews, text and levels; demo shows “Order: item ale, pennies 450”, no console errors |
| Deploy demo realm | `gnokey maketx addpkg` tavernbank | On chain, `success:true` ([transactions.md](transactions.md)) |
| Read deployed realm | `scribe abi --rpc`, `multicall` on tavernbank | **Blocked:** Onyx has not enabled the package yet ([E1](bugs.md#e1-onyx-package-checker-is-stale-new-packages-not-served)) |

## Live tests (local chain, gno v1.8.1)

`gnoland start -lazy` built from gno v1.8.1 (chain `dev`, RPC `http://127.0.0.1:26657`), gno's public `test1` account, tavernbank deployed at `gno.land/r/scribe/tavernbank` (9,194 bytes). How: [local-chain guide](../guides/local-chain.md). The tab of `test1` is the running check: 0 → 450 → 1050 → 1150 → 1425 → 1625 → 1925.

| Feature | What was run | Result |
|---|---|---|
| `scribe inspect`, `read` (`--net local`) | tavernbank interface; `TabOf`, `Render` | Pass: 4 calls, 2 queries; values match each write below |
| Plain call (gnokey) | `Order("ale", 450)` | Pass: tab 450; 1,988,725 gas |
| `scribe decode` on real gnokey output | `gnokey maketx call … -broadcast=false \| scribe decode -`: `Order`, and `SetMenuOpen` with coins sent | Pass: plain words; admin and coins-sent warnings |
| Session grant (CLI) | `scribe session grant --net local`, signed with gnokey | **Failed first:** out of gas at the 1M default ([B9](bugs.md#b9-session-grant-and-revoke-ran-out-of-gas)). Fixed: 1,364,464 of 2M |
| Session-signed order (CLI) | `scribe session sign` + `gnokey broadcast` | **Failed first:** no broadcastable output ([B10](bugs.md#b10-session-sign-printed-no-transaction-to-broadcast)). Fixed: 3 orders accepted, sequence read from chain each time; fees counted in `spend_used` |
| Out-of-grant call | session-signed `wugnot.Transfer` | Refused by Scribe before signing; with Scribe's check bypassed, refused by the chain: `not permitted by session AllowPaths` |
| Revoke | `scribe session revoke`, signed with gnokey | **Failed first:** out of gas at 500k ([B9](bugs.md#b9-session-grant-and-revoke-ran-out-of-gas)). Fixed: 934,716 of 1.5M; later orders refused: `unknown session` / `session not found` |
| `adapters/gnoclient` | `CallSafely(tavernbankclient.New().Order("porter", 275))` with gno's own client | Pass: preview shown, then broadcast; tab +275; 1,657,569 gas |
| TS `SessionClient` (Node) | two `client.call(…Order…)`, then a `wugnot` call | Pass: both orders accepted (sequence tracked locally), tab +200; out-of-grant call refused before sending |

## Not tested yet

| What | Why | Needs |
|---|---|---|
| Any of the above on Onyx | Onyx RPC down ([E2](bugs.md#e2-onyx-rpc-down)); tavernbank not served ([E1](bugs.md#e1-onyx-package-checker-is-stale-new-packages-not-served)) | Onyx back, gpas "Passed" |
| Web demo live broadcast (Adena) | needs the Adena extension, which the test browser does not have | a browser with Adena, pointed at Onyx or the local chain |
| `gno test` on tavernbank | `gno` binary not installed | `gno` binary |

## Hackathon gate

Gnome Tavern submissions must be deployed **and working** on Onyx: the package has to show **Passed** on https://gpas.onyx.testnets.gno.land before submitting.
