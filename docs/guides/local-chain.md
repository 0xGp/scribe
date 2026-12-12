# Test on a local chain

Run the whole flow (deploy, calls, session keys, clear signing) on your own machine in a few minutes, with no faucet and no testnet. Useful when Onyx is slow or down, and in CI-style smoke tests.

Verified 2026-12-12 with gno v1.8.1 (results: [test report](../operations/test-report.md#live-tests-local-chain-gno-v181)).

## 1. Build and start a node

```bash
go install github.com/gnolang/gno/gno.land/cmd/gnoland@v1.8.1
export GNOROOT=$(go env GOMODCACHE)/github.com/gnolang/gno@v1.8.1
mkdir -p /tmp/gnolocal && cd /tmp/gnolocal
gnoland start -lazy -skip-genesis-sig-verification -skip-failing-genesis-txs \
  -data-dir ./data -genesis ./genesis.json
```

Chain ID `dev`, RPC `http://127.0.0.1:26657`. Blocks start within about 15 s. The two `-skip-…` flags are needed: one of gno's bundled genesis transactions fails its signature check in v1.8.1 and stops the node otherwise. To start over, delete `./data` and `./genesis.json`.

## 2. A funded test key

The genesis funds gno's public `test1` account (`g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5`). Its seed phrase is `DefaultAccount_Seed` in gno's `gno.land/pkg/integration/node_testing.go`; it is public, so use it **only** on a local chain. Keep it in a separate keybase so your real keys are not touched:

```bash
gnokey add test1 --recover -home /tmp/gnolocal/keys      # paste the seed, pick any password
```

## 3. Deploy and call

```bash
gnokey maketx addpkg -pkgdir blockchain/realms/tavernbank -pkgpath gno.land/r/scribe/tavernbank \
  -gas-wanted 20000000 -gas-fee 1000000ugnot -chainid dev -remote 127.0.0.1:26657 -home /tmp/gnolocal/keys test1

scribe inspect gno.land/r/scribe/tavernbank --net local
gnokey maketx call -pkgpath gno.land/r/scribe/tavernbank -func Order -args ale -args 450 \
  -gas-wanted 3000000 -gas-fee 6000ugnot -broadcast=false -home /tmp/gnolocal/keys test1 | scribe decode -
scribe read gno.land/r/scribe/tavernbank 'TabOf("g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5")' --net local
```

A local chain does not enforce Onyx's rule that you deploy under your own address.

## 4. Session keys

Follow [session keys, from the shell](session-keys.md) with `--net local` and `-chainid dev`. The account number for `gnokey sign` comes from `gnokey query auth/accounts/<addr> -remote 127.0.0.1:26657`.

The TypeScript kit works the same way: `SessionClient.connect({ rpcUrl: "http://127.0.0.1:26657", master, key })`.
