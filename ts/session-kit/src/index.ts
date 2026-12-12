// @scribe-gno/session-kit: dApp session keys for Gno.land.
//
//   const key = await SessionKey.generate();                  // stays in the browser
//   const grant = buildGrant(user, key, { realms: [REALM], spendLimit: "5000000ugnot", spendPeriodS: 86400 });
//   await wallet.signAndSend([grant]);                       // the ONE wallet popup
//   const sig = await guardedSign(key, allowPaths(policy), doc); // every later action, no popup
//   await broadcastSessionTx(rpcUrl, doc, sig);              // TODO, see broadcast.ts

export { SessionKey, addressOf, type PubKeyJSON } from "./key.js";
export { isAddress, encodeAddress } from "./bech32.js";
export {
  allowPaths, buildGrant, buildRevoke, guard, signBytes, guardedSign,
  MAX_ALLOW_PATHS, MAX_DURATION_S, DEFAULT_TTL_S,
  type Policy, type Msg, type SignDoc, type SessionSignature,
} from "./session.js";
export { broadcastSessionTx, fetchSessionAccount } from "./broadcast.js";
export { saveKey, loadKey, deleteKey } from "./storage.js";
