# How the Ethereum ideas map to Gno

Scribe borrows ideas from Ethereum standards. Gno is not an EVM chain, so none of these EIPs apply as written: each row says what the EIP solves on Ethereum, what Gno already has, and what Scribe adds.

## Clear signing

| Ethereum | What it solves there | Gno today | Scribe |
|---|---|---|---|
| **EIP-712** typed structured data signing | Before it, users signed opaque hex. EIP-712 hashes typed, named fields with a domain (chain, contract) so wallets can show them. | Gno already signs a **sorted JSON sign document** (`chain_id`, `account_number`, `sequence`, `fee`, `msgs`, `memo`). Field names are visible, but a `MsgCall` is still `func` + a list of unnamed string `args`. | No new signing format. The gap is display: Scribe names the args and formats them. |
| **ERC-7730** clear-signing descriptors | A JSON file per contract tells wallets how to render each function ("Send {amount} to {to}", decimals, token symbol). Written once, used by every wallet. | Nothing. | `registry/*.json` descriptors with the same idea: intent template, param labels, formats (`address`, `amount` with decimals and symbol, `bool`, `timestamp`), risk tags. `scribe descriptor` writes a starter from the realm's source. |
| Wallet "blind signing" warnings | Wallets warn when they can't decode calldata. | gnokey prints raw JSON. | Unknown realm → raw args + warning. `MsgRun` (arbitrary script) → danger. |
| **ERC-20 unlimited `approve`** | The source of many drains: approving `2^256-1`. | GRC20 has the same `Approve`. | Amounts ≥ 2^62 on an approval are shown as "unlimited" with a danger warning. |
| **EIP-155** chain ID | Stops replay across chains. | `chain_id` is in the sign document. | Preview shows the network. |
| **EIP-1559** fee fields | Max fee shown before signing. | `gas_wanted` + `gas_fee`. | Preview shows max fee and gas limit in GNOT. |

## Account abstraction

| Ethereum | What it solves there | Gno today | Scribe |
|---|---|---|---|
| **ERC-4337** smart accounts / session keys | Programmable accounts: spending limits, session keys, sponsored gas, without changing the protocol. | **Built into the protocol**: `MsgCreateSession` lets an account grant a session key with an expiry, an allow-list (`AllowPaths`) and a spend limit per period. | Clear signing for session grants: "calls to gno.land/r/x (and realms under it) · up to 2 GNOT every 1 day · expires 17 Dec". `*`, `vm/run` and no-expiry grants are flagged. |
| **ERC-7715** `wallet_grantPermissions` | Apps ask the wallet for scoped, time-limited permissions instead of a signature per action. | `AllowPaths` + `SpendLimit` + `SpendPeriod` + `ExpiresAt` already express this, but no dApp tooling. | **Session kit** (Go + TS): key on the device, narrow grant previewed and signed once, guard before every signature, session-signed broadcast (official JS clients only sign with the main key), revoke. |
| **EIP-7702** EOA code delegation | Lets a normal account temporarily act like a smart account. | Sessions cover the main use (delegated, limited keys). Realms can also hold coins and enforce rules themselves. | Roadmap only. |
| **EIP-5792** `wallet_sendCalls` (batching) | Several calls approved and executed together. | A Gno transaction already carries several messages, executed atomically. | Preview numbers each action and says "all of them happen or none do". Adapter takes several `runtime.Call`s in one transaction. |

## Developer tooling

| Ethereum | Gno today | Scribe |
|---|---|---|
| Solidity **ABI JSON** | No ABI file. `vm/qfuncs` returns function signatures; source is public on-chain. | `lib/abi` reads either and marks which functions a transaction can call. |
| **abigen** (go-ethereum) typed bindings | `gnoclient` takes `vm.MsgCall` with string args by hand. | `scribe gen` writes typed methods: `Transfer(to runtime.Address, amount int64)`. Arguments are encoded in the exact format the VM checks. |
| **EIP-4361** Sign-In with Ethereum | Nothing standard. | Roadmap: a sign-in message format plus a Go server verifier. |
| **Multicall** contract | Each read is one `vm/qeval`; the node accepts JSON-RPC batches. | `rpc.QEvalMany` / `scribe multicall`: many reads, one request. |
| `eth_call` / `estimateGas` dry run | gnoclient has `Simulate` and `EstimateGas`. | Roadmap: "this will fail because…" before the wallet opens. |
| TypeScript bindings (typechain) | gno-js-client 2.0.2 ships `gno-gen-module`. | Not built: already exists. |

## Blocked at the chain level (tooling can't fix)

| Ethereum | Why not on Gno today |
|---|---|
| **Gas sponsorship / paymasters** (ERC-4337) | Proposed (gnolang/gno issue #2152), no implementation found in the code. |
| **Permit / meta-transactions** (EIP-2612, EIP-712 verified on-chain) | Realms can verify ed25519 (`crypto/ed25519`), but the standard library has no secp256k1 verify, and user keys are secp256k1. |

## One-line pitch

Ethereum needed EIP-712, ERC-7730 and ERC-4337 because the base layer didn't have them. Gno already signs readable JSON and has session keys in the protocol, so the missing piece is tooling that shows people what they're signing and gives developers typed calls. That's Scribe.
