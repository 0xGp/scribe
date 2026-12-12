# Feature: dApp session kit

**The Ethereum idea:** ERC-7715 (`wallet_grantPermissions`) lets an app ask for scoped, time-limited permissions once, then act without a wallet popup per action. On Ethereum this needs smart accounts (ERC-4337 / EIP-7702).

**On Gno:** session keys are in the protocol (`MsgCreateSession`: allowed realms, spend limit per period, expiry). What's missing is the dApp side: making the key, asking for a narrow grant, signing with it safely, revoking it. That's this kit.

## What the developer can do

```ts
import { SessionKey, buildGrant, allowPaths, guardedSign } from "scribe-session-kit";

const policy = { realms: ["gno.land/r/me/tavernbank"], spendLimit: "5000000ugnot", spendPeriodS: 86400, ttlS: 43200 };
const key = await SessionKey.generate();                    // non-extractable, stays in the browser
const grant = buildGrant(user, key, policy);               // MsgCreateSession
// → the user signs `grant` ONCE with their wallet, after the clear-signing preview:
//   "calls to gno.land/r/me/tavernbank (and realms under it) · up to 5 GNOT every 1 day · expires …"

const sig = await guardedSign(key, allowPaths(policy), doc); // every later action: no popup
// import { SessionClient } from "scribe-session-kit/chain";
// await (await SessionClient.connect({ rpcUrl, master: user, key })).call(REALM, "Order", ["ale", "450"]);
```

Same in Go (`lib/session`) and from the CLI:

```bash
scribe session grant --creator g1… --realm gno.land/r/me/tavernbank --limit 5000000ugnot --period 24h --ttl 12h --key-out session.key
scribe session sign order.json --key session.key --rpc $SCRIBE_RPC_URL --master g1…
scribe session revoke --creator g1… --key session.key
```

## Rules

- Session keys are ed25519 (accepted by `MsgCreateSession`), created with the system's secure random source. In the browser they are non-extractable WebCrypto keys stored in IndexedDB.
- A policy names realms. The kit never produces `*` or `vm/run`; a dApp that needs those should not use a session.
- Default TTL 24h; maximum is the chain's (about 4 years). At most 8 permissions (chain limit).
- **Network fees count against the spend limit.** A session with no limit cannot pay fees, so it cannot send transactions on a chain that charges fees. The CLI warns; the preview says so.
- **Fees are the chain minimum plus 100%**, from the node's gas price (`auth/gasprice`) or Onyx's 1 ugnot per 1,000 gas: 2000 ugnot for a 1M-gas grant, 4000 ugnot for a 2M-gas action. Never a flat 1 GNOT, which would drain a 5 GNOT/day session after 5 actions (bug B4).
- `guard` mirrors the chain's check (always-denied auth and add_package messages; `vm/exec:<path>` matches the path or a sub-path after `/`, never a look-alike prefix), so the dApp refuses an out-of-scope action before paying gas.
- Sign bytes are built exactly as the chain does (amino JSON sign doc, Ledger fee form, Go's sorted and HTML-escaped JSON). Go and TS produce identical bytes and signatures (cross-language test vector).
- Every grant goes through the clear-signing preview, which flags `*`, `vm/run`, any-realm and never-expiring grants.

## What the system refuses

Policies with no realm, non-realm paths (`gno.land/p/...`), malformed spend limits, more than 8 permissions, TTL outside the chain range, an invalid creator address; signing a message outside the grant.

## Where the code lives

| Path | Status |
|---|---|
| `lib/session/` (Go: keys, bech32, grant, guard, sign bytes, account parsing) | built, tested offline |
| `app/scribe/session.go` (CLI: grant, sign, revoke) | built, tried locally |
| `ts/session-kit/src/{key,bech32,gojson,session}.ts` | built, tested against the Go vector |
| `ts/session-kit/src/storage.ts` (IndexedDB) | scaffold, untested in a browser |
| `ts/session-kit/src/chain.ts` (`SessionClient`: session query, encode with tm2-js-client, broadcast) | built, tested against a fake node; live testnet NOT VERIFIED |
| `adapters/gnoclient/session.go` (Go broadcast) | compiles against gno v1.8.1; live tx NOT VERIFIED |
| `app/web-demo/` (grant preview, Adena grant attempt, popup-free local signing, guard refusal) | built, tested in headless Chrome; live broadcast TODO |
