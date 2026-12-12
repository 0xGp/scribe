# scribe-session-kit

dApp session keys for Gno.land: the user approves one scoped grant, then the dApp signs routine actions without a wallet popup. The ERC-7715 idea, on Gno's built-in sessions.

| Part | Status |
|---|---|
| `SessionKey` (WebCrypto ed25519, address) | built, tested |
| `buildGrant`, `buildRevoke`, `allowPaths`, `guard`, `signBytes`, `guardedSign` | built, byte-identical to the Go package |
| `saveKey`, `loadKey`, `deleteKey` (IndexedDB) | scaffold, untested in a browser |
| `SessionClient`, `fetchSessionAccount`, `buildSessionTx` (entry `scribe-session-kit/chain`) | built; tested against a fake node, and live on a local gno v1.8.1 chain (two session-signed orders accepted, out-of-grant call refused). Default gas `DEFAULT_SESSION_GAS` = 3M |
| `feeFor` (fee = chain minimum + 100%) | built, same cases as Go |
| `read`, `inspect`, `resolveRpc`, `NETWORKS` (plain `fetch`, no dependencies) | built; tested against a fake node, live from Node and from a browser page on Onyx |
| `decode`, `previewText`, `maxLevel`, `registryOf`, `formatCoins` (clear signing, no dependencies) | built; same output as Go on all 25 vector cases; used by the web demo |

## Clear signing in the browser

```ts
import { decode, maxLevel, previewText } from "scribe-session-kit";
const p = decode(adenaMessages, registry);   // or a tx / sign doc / JSON string
p.actions[0].title;                          // "Send 1,000 FOO to g1…"
if (maxLevel(p) === "danger") alert(previewText(p));
```

See [the clear-signing guide](../../docs/guides/clear-signing.md#in-a-web-dapp-typescript).

## Read realms from the browser

```ts
import { read, inspect } from "scribe-session-kit";

const realm = await inspect("gno.land/r/gnoland/wugnot");        // { calls, queries, funcs }
realm.calls.map((f) => f.name);   // ["Approve", "Deposit", "Transfer", "TransferFrom", "Withdraw"]

const res = await read("gno.land/r/gnoland/wugnot", ["TotalSupply()", "Nope()"]);
// [{ expr: "TotalSupply()", value: "(2866652509 int64)" },
//  { expr: "Nope()", error: "VM panic: ... name Nope not declared" }]

await read(pkg, exprs, { net: "mainnet" });                      // or "local", or an RPC URL
```

One HTTP request per `read` (a JSON-RPC batch). A gateway error (502/503/504) is retried once. Onyx's RPC allows cross-origin requests, so this works from any web page.

```bash
npm install
npm test   # compiles, then checks against ../../test/fixtures/session_vector.json
```

Regenerate the vector after changing the Go session package: `go run ./scripts/sessionvector` (from the repo root).

Package name is a placeholder.
