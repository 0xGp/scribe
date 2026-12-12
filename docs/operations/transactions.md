# Transaction log

Every transaction sent to a live network for Scribe, including refused ones. Add a row for each new one.
Look up a transaction: `curl "https://rpc.latest.testnets.gno.land:443/tx?hash=0x<hex hash>"`.

## Accounts

| Name | Address | Network | Use |
|---|---|---|---|
| `scribe-dev` (gnokey) | `g1tdw9evet6kts0xjg499tvknwaxz4zzqqugjyxf` | Onyx (`onyx-1`) | Deployer and test account. **Testnet only**: its mnemonic was exposed during setup, so never use it with real funds. |

Funding: 100 GNOT from https://faucet.gno.land (Onyx), 2026-12-12. Balance after the deploy: 99,975,000 ugnot.

## Transactions

| # | Time (UTC) | Network | Type | What | Result | Hash | Height | Gas used / wanted | Fee |
|---|---|---|---|---|---|---|---|---|---|
| 1 | 2026-12-12 ~16:2x | `onyx-1` | `addpkg` | Deploy tavernbank, `-gas-fee 10000ugnot` | Refused by the node before execution: `insufficient fees … fee required: 1ugnot/1000gas` | none | none | none | 0 (not charged) |
| 2 | 2026-12-12 ~16:30 | `onyx-1` | `addpkg` | Deploy tavernbank | Not sent: gnokey `invalid account password` (typo) | none | none | none | 0 |
| 3 | 2026-12-12 16:30:55 | `onyx-1` | `addpkg` | Deploy tavernbank as `gno.land/r/g1tdw9evet6kts0xjg499tvknwaxz4zzqqugjyxf/tavernbank` | **Success** (`msg:0,success:true`) | `7dd003067289e0658456be50b518b54f8089703177f8ced0f8f5e71aae082329` (base64 `fdADBnKJ4GWEVr5QtRi1T4CJcDF3+M7Q+PXnGq4IIyk=`) | 1810196 | 5,164,413 / 20,000,000 | 25,000 ugnot |

### Local chain (gno v1.8.1, chain `dev`, 2026-12-12 ~21:15 to 22:00 UTC)

Account `test1` (`g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5`, gno's public test key, local only). Session keys were throwaway keys made by `scribe session grant`. Hashes are gnokey's base64.

| # | Type | What | Result | Hash | Height | Gas used / wanted |
|---|---|---|---|---|---|---|
| L1 | `addpkg` | Deploy `gno.land/r/scribe/tavernbank` | Success | `98GtDtkBWzJ4ez3plkKv28NPpHeBbzhp42orQ5GO09o=` | 6 | storage 9,194 bytes |
| L2 | `call` | `Order("ale", 450)` by test1 | Success, tab 450 | | 10 | 1,988,725 / 2,000,000 |
| L3 | `create_session` | Grant, CLI default gas | **Out of gas** ([B9](bugs.md#b9-session-grant-and-revoke-ran-out-of-gas)) | `9DMSORY6VjAZJUX9GHJq3lF+3e1ZBEugpQwIPddFEcU=` | 16 | 1,108,114+ / 1,000,000 |
| L4 | `create_session` | Grant, 3M gas | Success | `EiMCZ5dPbDK4Dsmwf4O/8h7MmQOfL4srWE7P3AEngiY=` | 18 | 1,359,112 / 3,000,000 |
| L5 | `call` (session-signed) | `Order("stout", 600)` | Success, tab 1050 | `E1+J9ZOICAseVqafNjAUzxdJ+xJfOFBohk5HJikIajY=` | 25 | 1,971,833 / 3,000,000 |
| L6 | `call` (session-signed) | `Order("ale", 100)` | Success, tab 1150 | | | |
| L7 | `call` (session-signed) | `wugnot.Transfer` (outside the grant) | Refused at CheckTx: `not permitted by session AllowPaths` | | | |
| L8 | `revoke_session` | CLI default gas | **Out of gas** ([B9](bugs.md#b9-session-grant-and-revoke-ran-out-of-gas)) | | | 622,771+ / 500,000 |
| L9 | `revoke_session` | 2M gas | Success; next session order: `unknown session` | | 38 | 934,733 / 2,000,000 |
| L10 | `call` (gnoclient adapter) | `CallSafely(Order("porter", 275))` | Success, tab 1425 | `C46C9F51…4351` (hex) | 45 | 1,657,569 / 3,000,000 |
| L11 | `create_session` | Grant, 2M gas | Success | | | 1,359,112 / 2,000,000 |
| L12–13 | `call` (TS `SessionClient`) | `Order("cider", 80)`, `Order("mead", 120)` | Success, tab 1625 | `10C7C11A…`, `756DADC6…` (hex) | | |
| L14 | `create_session` | Grant, **new default** gas | Success | | | 1,364,464 / 2,000,000 |
| L15 | `call` (session-signed, new `session sign` output) | `Order("wine", 300)` | Success, tab 1925 | | | 1,971,823 / 3,000,000 |
| L16 | `revoke_session` | **new default** gas | Success; session then `not found` | | | 934,716 / 1,500,000 |

## Deployed packages

| Package | Source | Deploy tx | Onyx status (gpas) | Readable by `scribe abi --rpc` |
|---|---|---|---|---|
| `gno.land/r/g1tdw9evet6kts0xjg499tvknwaxz4zzqqugjyxf/tavernbank` | `blockchain/realms/tavernbank` with `gnomod.toml` module set to the address namespace | #3 | Not yet known (checker stale since 05:11Z, see [E1](bugs.md#e1-onyx-package-checker-is-stale-new-packages-not-served)) | Not yet: `package not found` |

Status page: https://gpas.onyx.testnets.gno.land/?path=gno.land/r/g1tdw9evet6kts0xjg499tvknwaxz4zzqqugjyxf/tavernbank

## How the deploy was done

The repo's realm path is `gno.land/r/scribe/tavernbank`. On Onyx you can deploy only under your own namespace, so a copy was deployed with only `gnomod.toml` changed:

```bash
cp blockchain/realms/tavernbank/*.gno $DIR/
sed 's#gno.land/r/scribe/tavernbank#gno.land/r/<g1 address>/tavernbank#' blockchain/realms/tavernbank/gnomod.toml > $DIR/gnomod.toml
gnokey maketx addpkg -pkgpath "gno.land/r/<g1 address>/tavernbank" -pkgdir $DIR \
  -gas-fee 25000ugnot -gas-wanted 20000000 \
  -chainid onyx-1 -remote https://rpc.latest.testnets.gno.land:443 scribe-dev
```

Fee rule on Onyx: `gas-fee ≥ gas-wanted / 1000` ugnot.

## Next transactions planned

| What | Needs |
|---|---|
| Call `Order` on tavernbank with the generated client and `adapters/gnoclient` (first real adapter tx) | tavernbank Passed on gpas |
| `scribe session grant`, then a session-signed `Order`, then `scribe session revoke` (fees now 2000 / 4000 / 1000 ugnot) | tavernbank Passed |
| Grant and popup-free orders from the web demo with Adena | tavernbank Passed; live broadcast built |
