# CLI reference

```text
scribe abi        --src DIR | --funcs FILE | --rpc URL --pkg PATH
scribe gen        (same inputs) [--out FILE] [--package NAME]
scribe descriptor (same inputs) [--out FILE]
scribe decode     TX.json|- [--registry DIR] [--json]
scribe session grant  --creator ADDR --realm PATH [--realm ...] [--limit COINS] [--period 24h] [--ttl 24h] [--bank-send] [--key-out FILE] [FEE FLAGS]
scribe session sign   TX.json --key FILE (--rpc URL --master ADDR | --account-number N --sequence N --allow ENTRY)
scribe session revoke --creator ADDR --key FILE [FEE FLAGS]
scribe multicall      --rpc URL --pkg PATH EXPR [EXPR ...]
```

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
| `--registry DIR` | folder of descriptor JSON files |
| `--json` | machine-readable preview |

Exit codes: `0` ok, `1` error, `3` danger warning present.

## session

| Command | Does |
|---|---|
| `grant` | creates a session key (seed saved to `--key-out`, mode 0600), prints the unsigned `MsgCreateSession` transaction, and prints the user's preview to stderr. Warns if there's no `--limit`. |
| `sign` | signs a transaction with the session key after checking it against the session's permissions; reads account number, sequence and permissions from `--rpc`, or takes them from flags. Prints the session signature JSON. |
| `revoke` | prints the unsigned `MsgRevokeSession` for the user to sign. |

Treat the key file like a password.

## multicall

Runs every `EXPR` against `--pkg` in one batched request; prints each value or error.

## Network flags (abi, gen, descriptor with --rpc; multicall; session)

| Flag | Default | Meaning |
|---|---|---|
| `--timeout D` | `30s` | how long one node request may take |
| `-v` | off | when a query fails, also print the node's full answer (stack trace included) |

Every query Scribe sends only reads, so it retries once when the node doesn't answer in time or its gateway fails (HTTP 502, 503, 504). A node that refuses a query (for example `package not found`) is not retried; Scribe prints that refusal as one line. For `multicall`, flags may also come after the expressions.

## Fee flags (session grant, session revoke)

| Flag | Default | Meaning |
|---|---|---|
| `--gas-wanted N` | 1,000,000 (grant), 500,000 (revoke) | gas limit |
| `--gas-fee COIN` | chain minimum for `--gas-wanted`, plus 100% | fee to pay, e.g. `2000ugnot` |
| `--rpc URL` | none | read the node's live gas price (`auth/gasprice`); without it, Onyx's 1 ugnot per 1,000 gas |

The command prints how the fee was chosen on stderr, e.g. `fee: 2000ugnot for 1000000 gas (node gas price 1ugnot per 1000 gas, plus 100%)`.
