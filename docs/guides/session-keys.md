# Session keys for dApps

**Goal:** the user approves one narrow grant ("only this realm, up to 5 GNOT a day, for 12 hours"), then your dApp acts without a wallet popup each time. On Ethereum this is ERC-7715 on top of smart accounts. Gno has session keys in the protocol; this kit is the dApp side.

**What the official clients already do:** gno-js-client can create, revoke and read sessions from the user's main wallet. Its `Wallet` always signs with the main key, so it can't send a transaction *as* a session. The kit adds that, and reuses gno-js-client's encoders and queries.

## The flow

```text
1. dApp creates a session key on the user's device      SessionKey.generate()
2. dApp builds a narrow grant                            buildGrant(user, key, policy)
3. user reads the preview and signs ONCE (main wallet)   Adena, gnokey, or GnoWallet.createSession
4. dApp sends actions signed by the session key          SessionClient.call(...)   ← no popup
5. dApp revokes at the end (or lets it expire)           buildRevoke(user, key)
```

## Browser / Node (TypeScript)

```ts
import { SessionKey, buildGrant, buildRevoke } from "scribe-session-kit";
import { SessionClient } from "scribe-session-kit/chain";

const REALM = "gno.land/r/me/tavernbank";

// 1. Key: non-extractable WebCrypto ed25519, never leaves the browser
const key = await SessionKey.generate();

// 2. Grant
const grant = buildGrant(userAddress, key, {
  realms: [REALM],
  spendLimit: "5000000ugnot",   // network fees count against this
  spendPeriodS: 24 * 3600,      // resets daily
  ttlS: 12 * 3600,              // expires in 12h (default 24h)
});

// 3. The user signs the grant once with their wallet.
//    Adena: window.adena.DoContract({ messages: [{ type: grant["@type"], value: {...grant fields} }], ... })
//    (Adena support for MsgCreateSession is not confirmed; gnokey works.)

// 4. Popup-free actions
const client = await SessionClient.connect({ rpcUrl: RPC_URL, master: userAddress, key });
const { hash } = await client.call(REALM, "Order", ["ale", "450"]);
await client.call(REALM, "Order", ["stout", "500"]);       // sequence tracked for you
// fee: feeFor(gasWanted) by default = chain minimum + 100% (6000ugnot for the default 3M gas);
// pass { gasWanted, gasFee } to choose your own

await client.call("gno.land/r/demo/defi/foo20", "Transfer", [to, "1"]);
// → throws "outside this session's permissions" before anything is sent

// 5. Revoke: the user signs buildRevoke(userAddress, key) with their wallet
```

Keep the key across page loads with `saveKey(name, pair)` / `loadKey(name)` (IndexedDB). Delete it after revoking with `deleteKey(name)`.

`SessionClient` reads the session's permissions, sequence and expiry from the chain, checks every message against the permissions, signs with the session key, and broadcasts with `broadcast_tx_commit`. If the chain refuses, it re-reads the session before the next call.

## Go backend or CLI

The same steps in Go (`lib/session`):

```go
key, _ := session.NewKey()
grant, err := session.BuildGrant(user, key, session.Policy{
    Realms: []string{"gno.land/r/me/tavernbank"},
    SpendLimit: "5000000ugnot", SpendPeriod: 24 * time.Hour, TTL: 12 * time.Hour,
}, time.Now())

st, _ := session.ParseAccount(mustQuery(rpc.New(url).QuerySessionAccount(user, key.Address())))
sig, err := key.GuardedSign(st.AllowPaths, session.SignDoc{
    ChainID: "onyx-1", AccountNumber: st.AccountNumber, Sequence: st.Sequence,
    GasWanted: 3_000_000, GasFee: fee, Msgs: msgs,
})
// fee: session.Fee(3_000_000, price, session.DefaultFeeMargin) = "6000ugnot",
// price from session.ParseGasPrice(rpc.New(url).QueryGasPrice()) or session.DefaultGasPrice
// broadcast: adapters/gnoclient.SessionTx(...) + EncodeTx (compiles; the CLI and TS paths below are verified live)
```

And from the shell:

```bash
# 1. grant (once): Scribe writes the grant and the session key; the user signs it with their wallet
scribe session grant --creator g1… --realm gno.land/r/me/tavernbank --limit 5000000ugnot --ttl 12h --key-out session.key > grant.json
gnokey sign -tx-path grant.json -chainid onyx-1 -account-number N -account-sequence S me
gnokey broadcast grant.json -remote https://rpc.latest.testnets.gno.land:443

# 2. act as the session: build the call unsigned, sign it with the session key, send it
gnokey maketx call -pkgpath gno.land/r/me/tavernbank -func Order -args ale -args 450 \
  -gas-wanted 3000000 -gas-fee 6000ugnot -broadcast=false me > order.json
scribe session sign order.json --key session.key --master g1… > order_signed.json
gnokey broadcast order_signed.json -remote https://rpc.latest.testnets.gno.land:443

# 3. revoke (the user signs it like the grant)
scribe session revoke --creator g1… --key session.key > revoke.json
```

`session sign` reads the session's account number, sequence and permissions from the node, refuses calls the grant does not cover, and prints the signed transaction. Verified on a local gno v1.8.1 chain: grant, session-signed orders, a call outside the grant refused by Scribe **and** by the chain, revoke, then `unknown session`.

Gas (measured on gno v1.8.1): grant about 1.36M (default 2M), revoke about 0.93M (default 1.5M), a small realm call 1.7M to 2M (session default 3M).

## Rules worth knowing

- **Fees count against the spend limit.** The kit pays the chain's minimum fee plus 100%: on Onyx (1 ugnot per 1,000 gas) a 2M-gas action costs 0.004 GNOT, so a 5 GNOT/day cap covers about 1,250 actions. With no limit the session can't pay fees, so it can't send anything.
- **Fees must meet the chain's gas price.** Below `gas_wanted × price / gas` the node refuses the transaction with `insufficient fees`. The CLI reads the live price with `--rpc` (`auth/gasprice`); without it, it uses Onyx's 1 ugnot per 1,000 gas.
- Grants name realms. A grant for `gno.land/r/x` also covers realms under it (`gno.land/r/x/sub`), never look-alikes (`gno.land/r/xevil`).
- Sessions can never sign `auth` messages (create or revoke sessions) or deploy packages.
- At most 8 permissions per session and 16 sessions per account; expiry up to about 4 years.
- The kit never asks for `*` or `vm/run`. If your dApp needs those, a session is the wrong tool.

## Status

| Part | State |
|---|---|
| Keys, grants, guard, sign bytes (Go + TS, byte-identical) | tested offline |
| `SessionClient` (TS): encode with tm2-js-client, broadcast | tested against a fake node; **live testnet NOT VERIFIED** |
| Go broadcast (`adapters/gnoclient`) | compiles against gno v1.8.1; live tx NOT VERIFIED |
| Adena signing the grant | unknown |

Try it in the [live demo](https://0xgp.github.io/scribe/demo/).
