# Bug log

Bugs and issues found while testing Scribe, newest first. Each entry says what broke, how it showed up, and its state.
Evidence lives in [live-output.md](live-output.md), [test-report.md](test-report.md) and [transactions.md](transactions.md).

| ID | Title | Area | Severity | State |
|---|---|---|---|---|
| [B9](#b9-session-grant-and-revoke-ran-out-of-gas) | Session grant and revoke ran out of gas | `app/scribe`, web demo | High | Fixed (`fix/live-session-flow`) |
| [B10](#b10-session-sign-printed-no-transaction-to-broadcast) | `session sign` printed no transaction to broadcast | `app/scribe` | High | Fixed (`fix/live-session-flow`) |
| [B11](#b11-session-call-gas-default-had-no-headroom) | Session-call gas default had no headroom | TS kit, web demo | Medium | Fixed (`fix/live-session-flow`) |
| [B12](#b12-gnokey-pipe-in-the-docs-would-broadcast) | `gnokey … \| scribe decode -` in the docs would broadcast | docs | Medium | Fixed (`fix/live-session-flow`) |
| [B13](#b13-scribe-init-ignored-its-realm-and---net) | `scribe init` ignored its realm and `--net` | `app/scribe` | Medium | Fixed (`feat/landing`) |
| [B1](#b1-gen---rpc-skipped-every-write-function-on-live-realms) | `gen --rpc` skipped every write function on live realms | `lib/abi` | High | Fixed (`acb595a`) |
| [B2](#b2-rpc-requests-timed-out-on-onyx) | RPC requests timed out on Onyx | `lib/rpc` | Medium | Fixed (`fix/rpc-ux`) |
| [B3](#b3---rpc-examples-used-a-realm-that-is-not-on-onyx) | `--rpc` examples used a realm that is not on Onyx | docs | Medium | Fixed (`acb595a`) |
| [B4](#b4-session-commands-overpay-fees-about-1000x) | Session commands overpay fees about 1000x | `app/scribe`, TS kit, web demo | Medium | Fixed (`fix/session-fees`) |
| [B5](#b5-node-errors-print-a-full-stack-trace) | Node errors print a full stack trace | `lib/rpc` | Low | Fixed (`fix/rpc-ux`) |
| [B6](#b6-getting-started-guide-misses-the-go-path-step) | Getting-started guide misses the Go PATH step | docs | Low | Fixed (`fix/rpc-ux`) |
| [B8](#b8-gateway-errors-showed-as-a-json-parse-error) | Gateway errors showed as a JSON parse error | `lib/rpc` | Medium | Fixed (`fix/rpc-ux`) |
| [B7](#b7-ci-warnings-node-20-actions-no-go-cache) | CI warnings: Node 20 actions, no Go cache | CI | Low | Open |
| [E1](#e1-onyx-package-checker-is-stale-new-packages-not-served) | Onyx package checker is stale: new packages not served | Onyx (external) | Blocks the Onyx submission check | Open, reported to Gno team |
| [E2](#e2-onyx-rpc-down) | Onyx RPC down (HTTP 502 on every request) | Onyx (external) | Blocked all Onyx tests | Recovered (HTTP 200 again on 2026-12-12 ~22:30 UTC) |

---

B9 to B12 were found on 2026-12-12 by running the whole flow on a local gno v1.8.1 chain ([local-chain guide](../guides/local-chain.md)), because Onyx was down (E2). Evidence: [test-report.md](test-report.md#live-tests-local-chain-gno-v181).

## B9. Session grant and revoke ran out of gas

- **Symptom:** a grant made with the CLI defaults failed on chain: `out of gas` at 1,108,114 of 1,000,000 gas. A revoke failed the same way: `gas used (622771) exceeds tx's gas wanted (500000)`. Every grant and revoke made with Scribe's defaults would have failed; the web demo asked Adena for the same 1M.
- **Measured:** grant 1,359,112 to 1,364,464 gas; revoke 934,716 to 934,733.
- **Fix:** defaults raised to 2,000,000 (grant) and 1,500,000 (revoke), about 47% and 60% headroom; web demo `GRANT_GAS` 2M. `TestGasDefaultsCoverMeasuredUse` fails if a default drops below measured use + 30%.

## B10. `session sign` printed no transaction to broadcast

- **Symptom:** `scribe session sign` printed only `{pub_key, signature, session_addr}`. Nothing said how to turn that into a transaction, and copying the signature into `signatures` without `session_addr` fails with `signature verification failed`: the chain then checks it against the master key.
- **Fix:** it now prints the whole signed transaction, ready for `gnokey broadcast`, with `session_addr` kept. `--sig-only` prints the bare signature as before. Test: `TestWithSessionSignature`. Verified live: grant, two session-signed orders, revoke, then `unknown session`.

## B11. Session-call gas default had no headroom

- **Symptom:** a tavernbank `Order` used 1,657,569 to 1,988,725 gas; the TS `SessionClient` and the web demo defaulted to 2,000,000, so any slightly heavier call would fail.
- **Fix:** `DEFAULT_SESSION_GAS = 3_000_000` (exported from `scribe-session-kit/chain`), web demo `ORDER_GAS` 3M. The fee follows (6000ugnot at Onyx's price + 100%).

## B12. gnokey pipe in the docs would broadcast

- **Symptom:** the docs showed `gnokey maketx call … | scribe decode -`. In gnokey v1.8.1 `-broadcast` is on by default, so that command signs and **sends** the transaction before anyone reads the preview.
- **Fix:** every example now says `gnokey maketx call … -broadcast=false | scribe decode -`. Verified live: the unsigned transaction decodes, with warnings for admin actions and coins sent.

## B13. `scribe init` ignored its realm and `--net`

- **Found:** 2026-12-12, while recording the landing-page demos.
- **Symptom:** `scribe init gno.land/r/scribe/tavernbank --net local` wrote the wugnot example with network `onyx`, and said nothing about the ignored arguments. The docs told users to run `scribe init` and then hand-edit the file.
- **Fix:** `scribe init [realm|folder ...] [--net N]` writes one entry per realm (output `internal/gno/<name>/client.go`, Go package `<name>`) and saves the network; with no realm it still writes the wugnot example. An unknown network or a bad realm argument is an error. Test: `TestInitConfig`. Verified: `init` → `gen` → `gen --check` on the local chain.

## E2. Onyx RPC down

- **Not a Scribe bug.** On 2026-12-12 at 21:08 UTC, `https://rpc.latest.testnets.gno.land:443` answered HTTP 502 to every request, `/status` included, or timed out after 40 s; `wugnot` reads failed too. Scribe reported it in one line (`node gateway answered HTTP 502 Bad Gateway after 2 tries`).
- **Recovered:** by about 22:30 UTC `/status` answered HTTP 200 in 1.3 s and `scribe gen` read wugnot again. The package checker (E1) was still stuck, and tavernbank was still `package not found`.

## B1. `gen --rpc` skipped every write function on live realms

- **Found:** 2026-12-12, live test against Onyx (`onyx-1`).
- **Symptom:** `scribe gen --rpc … --pkg gno.land/r/gnoland/wugnot` produced only the 4 query methods. `Transfer`, `Approve`, `TransferFrom`, `Deposit` and `Withdraw` were listed as skipped: *"parameter cur has type interface {.seal func(); …}, which MsgCall cannot pass"*.
- **Cause:** Onyx (gno v1.8) reports the builtin `realm` type in `vm/qfuncs` as its sealed interface, `interface {.seal func(); Address func() .uverse.address; …}`. `abi.IsRealmType` only knew `realm` and `.uverse.realm`, so no live function was marked crossing. Offline tests could not catch it: they use source files and an older qfuncs fixture.
- **Fix:** `IsRealmType` also accepts an interface with the `.seal` method and a `.uverse.realm` method. Only the builtin can have `.seal` (a leading dot is not a legal identifier), so no realm author can fake it.
- **Test:** `TestFromQFuncsLiveRealmType` and `TestIsRealmType` in `lib/abi/abi_test.go`, using the node's real answer saved as `test/fixtures/qfuncs_wugnot_onyx.json`. Both failed before the fix and pass after it.
- **Verified live:** the regenerated wugnot client has 9 functions, 0 skipped, and `Transfer` builds a valid `vm.m_call` (see [live-output.md](live-output.md#gen---rpc-wugnot)).
- **Open question for the Gno team:** is this type spelling stable? (question 5 in the Discord message below)

## B2. RPC requests timed out on Onyx

- **Symptom:** some `scribe abi --rpc` and `scribe multicall` runs failed with `context deadline exceeded (Client.Timeout exceeded while awaiting headers)`. The same request often worked a few seconds later, in under 1 s.
- **Cause:** the public node sometimes takes more than 15 s to answer; the client timeout was 15 s.
- **Mitigation:** timeout raised to 30 s in `rpc.New` (`lib/rpc/rpc.go`).
- **Fix:** `rpc.Client` retries once (`Retries`, default 1) when a request times out; every query it sends only reads, so that is safe. `abi`, `gen`, `descriptor`, `multicall` and the `session` commands take `--timeout` (default 30 s). When all tries time out the message says so: `node did not answer in 30s, timed out after 2 tries (raise --timeout)`.
- **Tests:** `TestRetryOnTimeout`, `TestRetriesRunOut`, `TestNoRetryOnRefusal`, `TestBatchRetryOnTimeout` (`lib/rpc/retry_test.go`). Live: `--timeout 1ms` fails clearly after 2 tries; normal runs pass.

## B3. `--rpc` examples used a realm that is not on Onyx

- **Symptom:** the README and guides told users to run `scribe abi --rpc … --pkg gno.land/r/demo/defi/foo20`. On Onyx that returns `package not found`, so the first command a new user tries fails.
- **Fix:** the `--rpc` examples now use `gno.land/r/gnoland/wugnot`, a GRC20 realm that exists on Onyx. Offline examples still use the foo20 source fixture.

## B4. Session commands overpay fees about 1000x

- **Symptom:** `scribe session grant`, `session sign` and `session revoke` build transactions with `gas_fee: 1000000ugnot` (1 GNOT) for 0.5 to 1 M gas (`app/scribe/session.go:75`, `:181`). The session-keys guide uses the same numbers.
- **Why it matters:** Onyx's minimum is 1 ugnot per 1,000 gas, so 1 M gas needs only 1,000 ugnot. Network fees count against a session's spend limit, so with the example limit of 5 GNOT a day the session runs dry after about 5 actions.
- **Also affected:** the TS `SessionClient` default (`1000000ugnot` for 2M gas) and the web demo (grant JSON, Adena `DoContract`, session orders).
- **Fix (owner approved, 2026-12-12):** the fee is now the chain's minimum plus 100%, rounded up.
  - Go: `session.Fee`, `session.ParseGasPrice`, `session.DefaultGasPrice` (1 ugnot per 1,000 gas, Onyx), `DefaultFeeMargin` = 100 (`lib/session/fee.go`); `rpc.Client.QueryGasPrice` reads the node's `auth/gasprice`.
  - CLI: `session grant` and `session revoke` take `--gas-wanted`, `--gas-fee` and `--rpc` (live price), and print how the fee was chosen. Grant default: 1M gas, 2000 ugnot (was 1 GNOT). Revoke: 500k gas, 1000 ugnot.
  - TS: `feeFor`, `DEFAULT_GAS_PRICE`, `DEFAULT_FEE_MARGIN` (`ts/session-kit/src/fee.ts`); `SessionClient` defaults to `feeFor(gasWanted)`: 4000 ugnot for 2M gas.
  - Web demo uses `feeFor` everywhere.
- **Effect:** a 5 GNOT/day session now covers about 1,250 actions at 2M gas instead of 5.
- **Tests:** `TestFee`, `TestParseGasPrice` (Go); `test/fee.test.mjs` with the same cases (TS); `SessionClient` sends the new default and honours explicit `gasWanted`/`gasFee` (`test/chain.test.mjs`). Live: `scribe session grant --rpc` read Onyx's price (`{"gas":"1000","price":"1ugnot"}`) and chose 2000 ugnot.
- **Not verified:** a session-signed transaction on chain with the new fee (needs tavernbank live).

## B5. Node errors print a full stack trace

- **Symptom:** when the node refuses a query (for example `package not found`), Scribe prints the node's whole error, including 20+ lines of Go stack trace from inside the node.
- **Fix:** a node refusal is now an `rpc.QueryError` whose message is the first trace line (`rpc: query vm/qfuncs failed: package not found: gno.land/r/demo/defi/foo20`), with the node's trailing `:` trimmed; the full answer is in its `Log`. The CLI prints the short line plus "(run with -v for the node's full answer)"; `-v` prints it all. In `multicall` each failed expression gets its own short error and the others still answer.
- **Tests:** `TestQueryErrorIsShort`, `TestShortLog` (real Onyx logs: missing package, insufficient fees, VM panic). Live: checked on Onyx (see [live-output.md](live-output.md#short-errors-b5)).

## B6. Getting-started guide misses the Go PATH step

- **Symptom:** after `go install …/gnokey@latest` (or `go install …/scribe@latest`), the shell says `command not found`. Go installs to `~/go/bin`, which is not on a default macOS PATH.
- **Fix:** `docs/guides/getting-started.md` now has a "`command not found` after `go install`?" section (add `~/go/bin` to PATH; old tabs need `source ~/.zshrc`), a gnokey section (install, `gnokey add`, faucet, balance check), and the Onyx rules learned here: minimum fee, address namespace, gpas "Passed".

## B8. Gateway errors showed as a JSON parse error

- **Found:** 2026-12-12, while checking B2 live. Six requests to Onyx: two answered `502 Bad Gateway` (an HTML page), two did not answer within 35 s, one took 18.9 s, one 0.8 s.
- **Symptom:** Scribe printed `rpc: decode answer: invalid character '<' looking for beginning of value`, which hides the real problem.
- **Fix:** HTTP 502, 503 and 504 are retried like timeouts (after a 1 s pause). If they persist: `node gateway answered HTTP 502 Bad Gateway after 2 tries; the node may be down or overloaded, try again later`. Any other HTTP error with a non-JSON body is reported as `node answered HTTP 403 Forbidden, not JSON-RPC` and not retried.
- **Tests:** `TestRetryOnBadGateway`, `TestBadGatewayRunsOut`, `TestHTTPErrorNotJSON`.

## B7. CI warnings: Node 20 actions, no Go cache

- **Symptom:** the first GitHub run passed with warnings. The v4 actions (`checkout`, `setup-go@v5`, `setup-node`, `upload-artifact`, `deploy-pages`) target Node 20, which GitHub is retiring, and the `test` job cannot cache Go modules because the core module has no `go.sum`.
- **Proposed fix:** bump the actions to their Node 24 majors; set `cache: false` on the core job's `setup-go`.

## E1. Onyx package checker is stale: new packages not served

- **Not a Scribe bug.** Blocks reading any realm deployed after the outage.
- **Symptom:** tavernbank was deployed with `success:true` (tx `7dd00306…2329`, height 1810196), but `vm/qfuncs` and `vm/qeval` still return `vm.InvalidPkgPathError` for it.
- **Cause:** Onyx serves a new package only after its package checker passes it. https://gpas.onyx.testnets.gno.land says *"degraded … Last pass 2026-12-12T05:11:28Z"*. At 16:34 UTC it reported *"No package gno.land/r/g1tdw9evet6kts0xjg499tvknwaxz4zzqqugjyxf/tavernbank is known."*
- **Gno team answer (Gnome Tavern Helper, from the team FAQ):** every new package goes through automatic checks; packages that pass are enabled automatically, so **no redeploy is needed**. Statuses: *In review queue* (received, waiting), *Passed* (enabled), *Does not compile* (error with file and line shown below the table; fix and redeploy). If a package is in the queue, the team is aware. **Gnome Tavern submissions must show Passed on Onyx before submitting.**
- **Our state:** gpas says "No package … is known" (not yet "In review queue"), consistent with the checker not having run since 05:11Z.
- **Next:** re-check https://gpas.onyx.testnets.gno.land/?path=gno.land/r/g1tdw9evet6kts0xjg499tvknwaxz4zzqqugjyxf/tavernbank until it says Passed, then run `scribe abi --rpc` and `multicall` on it. If it says Does not compile, fix the error and redeploy. Questions 4 and 5 below are still unanswered.

### Message for the Gno team

> **Onyx package checker (gpas) degraded since 05:11 UTC: new packages not served**
>
> gpas shows *"degraded … Last pass 2026-12-12T05:11:28Z"*. My `addpkg` succeeded on chain, but `vm/qfuncs` / `vm/qeval` return `vm.InvalidPkgPathError`, and gpas says "No package … is known".
>
> - Chain `onyx-1`, RPC `https://rpc.latest.testnets.gno.land:443`
> - Package `gno.land/r/g1tdw9evet6kts0xjg499tvknwaxz4zzqqugjyxf/tavernbank`
> - Tx `7dd003067289e0658456be50b518b54f8089703177f8ced0f8f5e71aae082329`, height 1810196, `success:true`, gas used 5,164,413
>
> 1. Is the checker outage known, and is there an ETA?
> 2. Will packages deployed during the outage be picked up automatically, or must they be redeployed?
> 3. What does the checker test before it passes a package?
> 4. While it is down, what is the recommended way to test a new realm against Onyx-equivalent code (gnodev at the Onyx version)?
> 5. `vm/qfuncs` on Onyx reports `cur realm` as the sealed interface (`interface {.seal func(); …}`) instead of `.uverse.realm`. Is that spelling stable, or is there a better way to detect crossing functions from qfuncs?
