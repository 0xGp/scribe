# Scribe

[![CI](https://github.com/0xGp/scribe/actions/workflows/ci.yml/badge.svg?branch=dev)](https://github.com/0xGp/scribe/actions/workflows/ci.yml)
[![Live demo](https://img.shields.io/badge/live%20demo-session%20keys-9a4a1c)](https://0xgp.github.io/scribe/)
[![Go Reference](https://pkg.go.dev/badge/github.com/0xGp/scribe.svg)](https://pkg.go.dev/github.com/0xGp/scribe)
![Go](https://img.shields.io/badge/go-1.22%2B-00ADD8?logo=go&logoColor=white)
![npm](https://img.shields.io/badge/npm-scribe--session--kit-CB3837?logo=npm&logoColor=white)
[![Gnome Tavern Hackathon](https://img.shields.io/badge/Gnome%20Tavern-Hackathon%20entry-6b4f2a)](https://dorahacks.io/hackathon/gnome-tavern/detail)

Typed Go clients, clear signing and dApp session keys for Gno.land realms.

**[Try the live demo →](https://0xgp.github.io/scribe/)** approve one scoped grant, then sign orders with no wallet popup.

- **`scribe gen`** reads a realm (source or live chain) and writes a typed Go client, like `abigen` does for Solidity.
- **Session kit** (Go + TypeScript): the user approves one scoped grant ("only this realm, up to 5 GNOT a day, for 12 hours"), then the dApp acts without a wallet popup each time. The ERC-7715 idea, on Gno's built-in session keys.
- **`scribe multicall`** reads many values in one request, like Ethereum's Multicall.
- **`scribe decode`** shows a Gno transaction in plain words before you sign it, with warnings for unlimited approvals, arbitrary scripts and broad session keys. It's the Gno take on EIP-712 / ERC-7730 clear signing, and it explains Gno's built-in session keys (Gno's answer to ERC-4337 session keys).

Built for the [Gnome Tavern Hackathon](https://dorahacks.io/hackathon/gnome-tavern/detail) (Tool category).

```text
$ scribe decode tx.json --registry registry/
Send 1,000 FOO to g1us8428u2a5satrlxzagqqa5m6vmuze025anjlj  [described]
   Realm      Foo token (gno.land/r/demo/defi/foo20)
   Recipient  g1us8428u2a5satrlxzagqqa5m6vmuze025anjlj
   Amount     1,000 FOO
Max fee   1 GNOT (gas limit 2000000)
```

## Install

```bash
go install github.com/0xGp/scribe/app/scribe@latest
```

## Use

```bash
# Interface of a realm, as JSON
scribe abi --src ./blockchain/realms/tavernbank
scribe abi --rpc https://rpc.latest.testnets.gno.land:443 --pkg gno.land/r/demo/defi/foo20

# Typed Go client
scribe gen --src ./test/fixtures/foo20 --package foo20 --out foo20/client.go

# Starter clear-signing descriptor (review it, then set "verified": true)
scribe descriptor --src ./blockchain/realms/tavernbank --out registry/tavernbank.json

# Plain-language preview; exit code 3 means "danger"
scribe decode tx.json --registry registry/

# Session keys: grant once, sign without popups, revoke
scribe session grant --creator g1… --realm gno.land/r/me/tavernbank --limit 5000000ugnot --ttl 12h
scribe session sign order.json --key session.key --rpc $SCRIBE_RPC_URL --master g1…
scribe session revoke --creator g1… --key session.key

# Many reads, one request
scribe multicall --rpc $SCRIBE_RPC_URL --pkg gno.land/r/me/tavernbank 'TabOf("g1…")' 'Render("")'
```

In Go:

```go
foo := foo20client.New()
call := foo.Transfer("g1…", 1_000*10_000)        // build
tx, _ := json.Marshal(map[string]any{"msg": []any{call.Msg(me)}})
p, _ := clearsign.Decode(tx, reg)                // preview
fmt.Print(p.Text())
// sign + broadcast with adapters/gnoclient.CallSafely(...)
```

## Layout

```text
app/scribe/             CLI
lib/abi/                realm interface from source or vm/qfuncs
lib/rpc/                minimal node client (abci_query)
lib/codegen/            typed client generator
lib/runtime/            what generated clients depend on (Call, Query, encoders)
lib/clearsign/          transaction → plain-language preview, descriptors
lib/session/            dApp session keys: grant, guard, sign, revoke
ts/session-kit/         the same session kit for browsers (TypeScript)
adapters/gnoclient/     bridge to gno's official Go client (separate module)
registry/               clear-signing descriptors, one per realm
blockchain/realms/      demo realm (tavernbank)
examples/               generated clients + end-to-end example test
test/fixtures/          real foo20 source, sample transactions, qfuncs JSON
docs/                   scope, architecture, EIP mapping, roadmap, decisions
agents/  deploy/  scripts/  db/   from the architecture scaffold
```

**Using Scribe in your project:** see the [developer guides](docs/guides/README.md) (getting started, typed clients, clear signing, session keys, multicall, CLI).

For how it's built, start with [docs/SCOPE.md](docs/SCOPE.md), [docs/architecture.md](docs/architecture.md) and [docs/research/eip-mapping.md](docs/research/eip-mapping.md).

## Test

```bash
./scripts/check.sh      # gofmt, go vet, go test ./..., session kit TS tests
```

## Branches

Work never lands on `main` first. Cut a branch from `dev`, open a pull request into `dev`, and merge there. `main` receives `dev` only on release.

```text
ui/<short-slug>   interface
feat/  fix/  docs/  chore/  test/   everything else
        \
         +-->  dev  -->  main
```

Project structure from [0xGp/architecture-scaffold](https://github.com/0xGp/architecture-scaffold).
