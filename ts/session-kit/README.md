# scribe-session-kit

dApp session keys for Gno.land: the user approves one scoped grant, then the dApp signs routine actions without a wallet popup. The ERC-7715 idea, on Gno's built-in sessions.

| Part | Status |
|---|---|
| `SessionKey` (WebCrypto ed25519, address) | built, tested |
| `buildGrant`, `buildRevoke`, `allowPaths`, `guard`, `signBytes`, `guardedSign` | built, byte-identical to the Go package |
| `saveKey`, `loadKey`, `deleteKey` (IndexedDB) | scaffold, untested in a browser |
| `SessionClient`, `fetchSessionAccount`, `buildSessionTx` (entry `scribe-session-kit/chain`) | built, tested against a fake node; live testnet not yet |

```bash
npm install
npm test   # compiles, then checks against ../../test/fixtures/session_vector.json
```

Regenerate the vector after changing the Go session package: `go run ./scripts/sessionvector` (from the repo root).

Package name is a placeholder.
