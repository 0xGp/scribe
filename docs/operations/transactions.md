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
| `scribe session grant`, then a session-signed `Order`, then `scribe session revoke` | tavernbank Passed; fix [B4](bugs.md#b4-session-commands-overpay-fees-about-1000x) fees first |
| Grant and popup-free orders from the web demo with Adena | tavernbank Passed; live broadcast built |
