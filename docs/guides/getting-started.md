# Getting started

## CLI

```bash
go install github.com/0xGp/scribe/app/scribe@latest
scribe help
```

First five minutes (Onyx is the default network, no flags needed):

```bash
scribe inspect gno.land/r/gnoland/wugnot                  # what can this realm do?
scribe read gno.land/r/gnoland/wugnot 'TotalSupply()'     # read a value
scribe init && scribe gen                                 # typed Go clients for your project
scribe decode tx.json                                     # what does this transaction do?
```

Needs Go 1.22+. The CLI has no other dependencies.

### `command not found` after `go install`?

`go install` puts programs in `$(go env GOPATH)/bin`, usually `~/go/bin`, which is not on a fresh macOS or Linux PATH. Add it once:

```bash
echo 'export PATH="$HOME/go/bin:$PATH"' >> ~/.zshrc && source ~/.zshrc    # bash: ~/.bashrc
```

Terminal tabs opened before this keep the old PATH: run `source ~/.zshrc` there, or open a new tab.

## Go library

```bash
go get github.com/0xGp/scribe
```

| Package | Use it for |
|---|---|
| `lib/abi` | reading a realm's functions from source or the chain |
| `lib/codegen` | generating typed clients (usually via `scribe gen`) |
| `lib/runtime` | what generated clients import: `Call`, `Query`, encoders |
| `lib/clearsign` | plain-language transaction previews |
| `lib/session` | session keys: grant, guard, sign, revoke |
| `lib/rpc` | node queries and multicall |

These packages use only the Go standard library. Signing with the user's main key and broadcasting go through gno's own client; `adapters/gnoclient` bridges the two (separate module, needs Go 1.25.9+).

## npm package (browser and Node)

```bash
npm install scribe-session-kit
```

```ts
import { SessionKey, buildGrant, guardedSign } from "scribe-session-kit";   // no dependencies
import { SessionClient } from "scribe-session-kit/chain";                   // node access (uses gno-js-client)
```

Not published to npm yet. Until it is: `cd ts/session-kit && npm install && npm run build`, then install it from the folder (`npm install ../path/to/ts/session-kit`).

## Network

The hackathon runs on Onyx, the Gno.land testnet ([network list](https://docs.gno.land/resources/gnoland-networks)):

```bash
export SCRIBE_RPC_URL=https://rpc.latest.testnets.gno.land:443   # always the current testnet
```

Chain ID: `onyx-1`. Public nodes are sometimes slow: Scribe waits 30 s per request and retries once; raise it with `--timeout 60s`. Add `-v` to see a node's full error.

## A testnet key (gnokey)

Sending transactions (deploying a realm, granting a session) needs a key. Use gno's `gnokey`:

```bash
go install github.com/gnolang/gno/gno.land/cmd/gnokey@latest   # then the PATH step above
gnokey add dev          # asks for a password, prints a mnemonic: write it down offline, never share it
gnokey list             # your g1... address
```

Get test GNOT at https://faucet.gno.land (pick Onyx), then check it arrived:

```bash
gnokey query bank/balances/<g1 address> -remote $SCRIBE_RPC_URL
```

On Onyx: the fee must be at least 1 ugnot per 1,000 gas (`-gas-fee` ≥ `-gas-wanted` / 1000), you deploy under `gno.land/r/<g1 address>/...`, and a new package is served only after it shows **Passed** at https://gpas.onyx.testnets.gno.land.
