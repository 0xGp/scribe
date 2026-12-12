# blockchain/

Chain: **Gno.land testnet** (the hackathon requires building on it).

| Setting | Value | Source |
|---|---|---|
| RPC | `https://rpc.latest.testnets.gno.land:443` | hackathon entrants' READMEs; confirm in official docs |
| Chain ID | `onyx-1` (to confirm) | same |
| Toolchain | gno v1.8.1 | same |

## Demo realm: `realms/tavernbank`

A tavern tab: `Order(item, pennies)`, `AllowPayer(friend)`, `SettleFor(patron)`, `SetMenuOpen(open)` (keeper only), `TabOf(patron)` (query), `Render`. It covers string, int64, address and bool arguments, an admin action, and a "let someone else act for you" permission.

Status: **NOT VERIFIED**. Not yet built with `gno test` or deployed.

## Deploy (fill in your key and namespace)

```bash
# 1. Set the module path to your namespace in realms/tavernbank/gnomod.toml,
#    e.g. gno.land/r/<your-g1-address>/tavernbank
# 2. Lint and test locally
gno lint ./blockchain/realms/tavernbank
gno test ./blockchain/realms/tavernbank
# 3. Deploy
gnokey maketx addpkg \
  -pkgdir ./blockchain/realms/tavernbank \
  -pkgpath gno.land/r/<your-g1-address>/tavernbank \
  -gas-fee 1000000ugnot -gas-wanted 20000000 \
  -chainid onyx-1 -remote https://rpc.latest.testnets.gno.land:443 \
  -broadcast <your-key-name>
```

Record the transaction hash in [docs/operations/README.md](../docs/operations/README.md).
