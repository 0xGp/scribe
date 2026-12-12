# Live output

Real output of the commands run against the Onyx testnet on 2026-12-12, so results can be checked without re-running them.
Long node stack traces are cut where marked `…`. Keys and mnemonics never appear here (AGENTS.md rule 4).

Network: Onyx, chain `onyx-1`, RPC `https://rpc.latest.testnets.gno.land:443`.
Test account: `g1tdw9evet6kts0xjg499tvknwaxz4zzqqugjyxf` (gnokey key `scribe-dev`, testnet only).

## Balance

Before the deploy (after the faucet):

```text
$ curl "$R/abci_query?path=\"bank/balances/g1tdw9evet6kts0xjg499tvknwaxz4zzqqugjyxf\""
Data: "IjEwMDAwMDAwMHVnbm90Ig=="   →  "100000000ugnot"   (100 GNOT)
```

After the deploy:

```text
"99975000ugnot"   (100 GNOT − 0.025 GNOT fee; no storage deposit taken yet)
```

## `abi --rpc` wugnot

After the [B1](bugs.md#b1-gen---rpc-skipped-every-write-function-on-live-realms) fix, summarized from the JSON:

```text
$ scribe abi --rpc $R --pkg gno.land/r/gnoland/wugnot
Allowance     query (owner string, spender string)
Approve       call  (spender string, amount int64)
BalanceOf     query (owner string)
Deposit       call  ()
Render        query (path string)
TotalSupply   query ()
Transfer      call  (to string, amount int64)
TransferFrom  call  (from string, to string, amount int64)
Withdraw      call  (amount int64)
```

Other realms read the same way: `gno.land/r/sys/users`, `gno.land/r/gov/dao`, `gno.land/r/gnoland/blog`, `gno.land/r/sys/names`.

## `abi --rpc` on a realm that is not there

```text
$ scribe abi --rpc $R --pkg gno.land/r/demo/defi/foo20
scribe: rpc: query vm/qfuncs failed: --= Error =--
Data: vm.InvalidPkgPathError{abciError:vm.abciError{}}
Msg Traces:
    0  /gnoroot/gno.land/pkg/sdk/vm/errors.go:89 - package not found: gno.land/r/demo/defi/foo20
Stack Trace:
    0  /gnoroot/tm2/pkg/errors/errors.go:93
    …  (20+ more lines: bug B5)
```

## `gen --rpc` wugnot

Before the fix, write functions were skipped:

```text
// Skipped functions:
//   - Approve: parameter cur has type interface {.seal func(); Address func() .uverse.address; IsCode func() bool; … Subpath func() string}, which MsgCall cannot pass; call it with MsgRun
//   - Deposit: …  - Transfer: …  - TransferFrom: …  - Withdraw: …
```

After the fix:

```text
$ scribe gen --rpc $R --pkg gno.land/r/gnoland/wugnot --package wugnotclient --out client.go
func (c *Client) Allowance(owner string, spender string) runtime.Query {
func (c *Client) Approve(spender string, amount int64, opts ...runtime.CallOpt) runtime.Call {
func (c *Client) BalanceOf(owner string) runtime.Query {
func (c *Client) Deposit(opts ...runtime.CallOpt) runtime.Call {
func (c *Client) Render(path string) runtime.Query {
func (c *Client) TotalSupply() runtime.Query {
func (c *Client) Transfer(to string, amount int64, opts ...runtime.CallOpt) runtime.Call {
func (c *Client) TransferFrom(from string, to string, amount int64, opts ...runtime.CallOpt) runtime.Call {
func (c *Client) Withdraw(amount int64, opts ...runtime.CallOpt) runtime.Call {
(0 skipped)
```

The message built by the generated client:

```json
{"@type":"/vm.m_call","args":["g1tdw9evet6kts0xjg499tvknwaxz4zzqqugjyxf","5"],"caller":"g1tdw9evet6kts0xjg499tvknwaxz4zzqqugjyxf","func":"Transfer","max_deposit":"","pkg_path":"gno.land/r/gnoland/wugnot","send":""}
```

## `multicall` wugnot

```text
$ scribe multicall --rpc $R --pkg gno.land/r/gnoland/wugnot 'TotalSupply()' 'BalanceOf("g1tdw9evet6kts0xjg499tvknwaxz4zzqqugjyxf")' 'Render("")'
TotalSupply()
  (2866652509 int64)
BalanceOf("g1tdw9evet6kts0xjg499tvknwaxz4zzqqugjyxf")
  (0 int64)
Render("")
  ("# wrapped GNOT ($wugnot)\n\n* **Decimals**: 0\n* **Total supply**: 2866652509\n* **Known accounts**: 71\n" string)
real 0.93
```

## Short errors (B5)

After the fix:

```text
$ scribe abi --rpc $R --pkg gno.land/r/demo/defi/foo20
scribe: rpc: query vm/qfuncs failed: package not found: gno.land/r/demo/defi/foo20
(run with -v for the node's full answer)

$ scribe multicall --rpc $R --pkg gno.land/r/gnoland/wugnot 'TotalSupply()' 'Nope()'
TotalSupply()
  (2866652509 int64)
Nope()
  error: rpc: query vm/qeval failed: VM panic: gno.land/r/gnoland/wugnot:0:0: name Nope not declared
```

## Gateway errors (B8)

Six raw requests to the node, one after another:

```text
try 1: HTTP 502 text/html 1.75s        502 Bad Gateway
try 2: HTTP 502 text/html 0.74s        502 Bad Gateway
try 3: HTTP 000  35.00s                (no answer)
try 4: HTTP 000  35.01s                (no answer)
try 5: HTTP 200 application/json 18.87s
try 6: HTTP 200 application/json 0.77s
```

Before the fix Scribe showed: `rpc: decode answer: invalid character '<' looking for beginning of value`.

## Timeouts (before the 30 s change)

```text
scribe: rpc: Post "https://rpc.latest.testnets.gno.land:443": context deadline exceeded (Client.Timeout exceeded while awaiting headers)
```

After B2 (with a deliberately tiny timeout):

```text
$ scribe abi --rpc $R --pkg gno.land/r/gnoland/wugnot --timeout 1ms
scribe: rpc: node did not answer in 1ms, timed out after 2 tries (raise --timeout): Post "https://rpc.latest.testnets.gno.land:443": context deadline exceeded (Client.Timeout exceeded while awaiting headers)
```

## Deploy attempts

Attempt 1: fee too low.

```text
$ gnokey maketx addpkg -pkgpath "gno.land/r/g1tdw9evet6kts0xjg499tvknwaxz4zzqqugjyxf/tavernbank" … -gas-fee 10000ugnot -gas-wanted 20000000 -chainid onyx-1 …
--= Error =--
Data: insufficient fee error
    0  /gnoroot/tm2/pkg/std/errors.go:137 - insufficient fees; got: {Gas-Wanted: 20000000, Gas-Fee 10000ugnot}, fee required: 1ugnot/1000gas as block gas price
```

Attempt 2: mistyped password.

```text
Data: unable to sign transaction: unable to sign transaction bytes, invalid account password
```

Attempt 3: success.

```text
$ gnokey maketx addpkg -pkgpath "gno.land/r/g1tdw9evet6kts0xjg499tvknwaxz4zzqqugjyxf/tavernbank" … -gas-fee 25000ugnot -gas-wanted 20000000 -chainid onyx-1 …
OK!
GAS WANTED: 20000000
GAS USED:   5164413
HEIGHT:     1810196
EVENTS:     []
INFO:
TX HASH:    fdADBnKJ4GWEVr5QtRi1T4CJcDF3+M7Q+PXnGq4IIyk=
PKGPATH:    gno.land/r/g1tdw9evet6kts0xjg499tvknwaxz4zzqqugjyxf/tavernbank
```

## Deployed realm not yet served

```text
$ scribe abi --rpc $R --pkg gno.land/r/g1tdw9evet6kts0xjg499tvknwaxz4zzqqugjyxf/tavernbank
scribe: rpc: query vm/qfuncs failed: --= Error =--
Data: vm.InvalidPkgPathError{abciError:vm.abciError{}}
    0  /gnoroot/gno.land/pkg/sdk/vm/errors.go:89 - package not found: gno.land/r/g1tdw9evet6kts0xjg499tvknwaxz4zzqqugjyxf/tavernbank
```

gpas (https://gpas.onyx.testnets.gno.land), 16:34 UTC:

```text
degraded: The checker's last pass is out of date: these statuses may be stale. Last pass 2026-12-12T05:11:28Z.
No package gno.land/r/g1tdw9evet6kts0xjg499tvknwaxz4zzqqugjyxf/tavernbank is known.
```

## Offline checks

```text
$ ./scripts/check.sh
ok   github.com/0xGp/scribe/examples/foo20client
ok   github.com/0xGp/scribe/lib/abi
ok   github.com/0xGp/scribe/lib/clearsign
ok   github.com/0xGp/scribe/lib/codegen
ok   github.com/0xGp/scribe/lib/rpc
ok   github.com/0xGp/scribe/lib/runtime
ok   github.com/0xGp/scribe/lib/session
ℹ tests 10   ℹ pass 10   ℹ fail 0        (ts/session-kit)
```
