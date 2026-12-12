# CLI reference

```text
scribe inspect    <realm> [--json]                     what a realm can do: calls and queries
scribe read       <pkg> EXPR [EXPR ...]                read values in one request (= multicall)
scribe decode     TX.json|- [--registry DIR] [--json]  plain-language preview; exit 3 = danger
scribe init       [realm|folder ...] [--net N] [--force]  write scribe.json for those realms
scribe gen        [<realm>] [-o FILE] [--package NAME] typed Go client; no <realm>: all of scribe.json
scribe gen        --check                              CI: fail if a client in scribe.json is out of date
scribe descriptor <realm> [-o FILE]                    starter clear-signing descriptor
scribe abi        <realm> [-o FILE]                    realm interface as JSON
scribe session grant  --creator ADDR --realm PATH [--realm ...] [--limit COINS] [--period 24h] [--ttl 24h] [--bank-send] [--key-out FILE] [FEE FLAGS]
scribe session sign   TX.json --key FILE (--master ADDR [--net NAME | --rpc URL] | --account-number N --sequence N --allow ENTRY)
scribe session revoke --creator ADDR --key FILE [FEE FLAGS]
scribe multicall      --pkg PATH EXPR [EXPR ...]        (older form of read)
scribe help
```

`<realm>` is a folder of `.gno` files (read from source), a saved `vm/qfuncs` `.json` file (with `--pkg`), or a realm path like `gno.land/r/demo/foo` (read from the network). The older `--src`, `--funcs`, `--rpc`, `--pkg` and `--out` flags still work.

## Network

Every command that talks to a node picks it in this order (first match wins):

1. `--rpc URL`
2. `--net onyx|testnet|mainnet|local|URL`
3. `$SCRIBE_RPC_URL`
4. `"network"` in `scribe.json`
5. `onyx` (`https://rpc.latest.testnets.gno.land:443`, chain `onyx-1`)

| Name | RPC | Chain ID |
|---|---|---|
| `onyx`, `testnet` | `https://rpc.latest.testnets.gno.land:443` | `onyx-1` |
| `mainnet` | `https://rpc.gno.land:443` | `gnoland-1` |
| `local` | `http://127.0.0.1:26657` | `dev` |

`session sign --net NAME` also sets `--chain-id` from the network.

## scribe.json

`scribe init` writes it; `scribe gen` reads it.

```json
{
  "network": "onyx",
  "realms": [
    { "pkg": "gno.land/r/gnoland/wugnot", "out": "internal/gno/wugnot/client.go", "package": "wugnot" },
    { "src": "./realms/tavernbank", "out": "internal/gno/tavernbank/client.go" }
  ]
}
```

Each realm needs `out` and exactly one of `pkg` (deployed realm) or `src` (local folder). `package` defaults to the last element of the realm path. In CI, `scribe gen --check` exits 1 and lists every client that is missing or differs.

## Realm input (abi, gen, descriptor)

| Flag | Meaning |
|---|---|
| `--src DIR` | realm source folder; package path read from `gnomod.toml` unless `--pkg` is given |
| `--funcs FILE` | saved `vm/qfuncs` JSON; needs `--pkg` |
| `--rpc URL --pkg PATH` | ask a node (`vm/qfuncs`) |
| `--out FILE` | write to a file instead of stdout |
| `--package NAME` | Go package name for `gen` (default: last path element) |

## decode

| Flag | Meaning |
|---|---|
| `TX.json` or `-` | transaction file, or stdin |
| `--registry DIR` | extra folder of descriptor JSON files. Always loaded: the descriptors built into scribe, then `./registry` if it exists; later ones win |
| `--json` | machine-readable preview |

Exit codes: `0` ok, `1` error, `3` danger warning present.

## session

| Command | Does |
|---|---|
| `grant` | creates a session key (seed saved to `--key-out`, mode 0600), prints the unsigned `MsgCreateSession` transaction, and prints the user's preview to stderr. Warns if there's no `--limit`. |
| `sign` | signs a transaction with the session key after checking it against the session's permissions; reads account number, sequence and permissions from the node (`--net`/`--rpc`), or takes them from flags. Prints the signed transaction, ready for `gnokey broadcast` (`--sig-only`: just the signature). Build the input with `gnokey maketx call … -broadcast=false`. |
| `revoke` | prints the unsigned `MsgRevokeSession` for the user to sign. |

Treat the key file like a password.

## multicall

Runs every `EXPR` against `--pkg` in one batched request; prints each value or error.

## Node flags (inspect, read, abi, gen, descriptor, multicall, session)

| Flag | Default | Meaning |
|---|---|---|
| `--net NAME` | see [Network](#network) | `onyx`, `mainnet`, `local` or a URL |
| `--timeout D` | `30s` | how long one node request may take |
| `-v` | off | when a query fails, also print the node's full answer (stack trace included) |

Every query Scribe sends only reads, so it retries once when the node doesn't answer in time or its gateway fails (HTTP 502, 503, 504). A node that refuses a query (for example `package not found`) is not retried; Scribe prints that refusal as one line. For `multicall`, flags may also come after the expressions.

## Fee flags (session grant, session revoke)

| Flag | Default | Meaning |
|---|---|---|
| `--gas-wanted N` | 2,000,000 (grant), 1,500,000 (revoke); measured use 1.36M and 0.93M | gas limit |
| `--gas-fee COIN` | chain minimum for `--gas-wanted`, plus 100% | fee to pay, e.g. `2000ugnot` |
| `--rpc URL` | none | read the node's live gas price (`auth/gasprice`); without it, Onyx's 1 ugnot per 1,000 gas |

The command prints how the fee was chosen on stderr, e.g. `fee: 2000ugnot for 1000000 gas (node gas price 1ugnot per 1000 gas, plus 100%)`.
