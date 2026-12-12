# Getting started

## CLI

```bash
go install github.com/0xGp/scribe/app/scribe@latest
scribe help
```

Needs Go 1.22+. The CLI has no other dependencies.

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

The hackathon runs on the Gno.land testnet:

```bash
export SCRIBE_RPC_URL=https://rpc.latest.testnets.gno.land:443
```

Chain ID: `onyx-1` (to confirm on the official docs).
