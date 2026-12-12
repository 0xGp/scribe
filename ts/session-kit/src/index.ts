// scribe-session-kit: dApp session keys for Gno.land.
//
//   const key = await SessionKey.generate();                  // stays in the browser
//   const grant = buildGrant(user, key, { realms: [REALM], spendLimit: "5000000ugnot", spendPeriodS: 86400 });
//   await wallet.signAndSend([grant]);                       // the ONE wallet popup
//   const sig = await guardedSign(key, allowPaths(policy), doc); // every later action, no popup
//
// Reading realms (read, inspect) uses only fetch, so it is exported here.
// Sending to a node lives in a separate entry point so this one stays
// dependency-free for browsers without a bundler:
//   import { SessionClient } from "scribe-session-kit/chain";

export { SessionKey, addressOf, type PubKeyJSON } from "./key.js";
export { isAddress, encodeAddress } from "./bech32.js";
export {
  allowPaths, buildGrant, buildRevoke, guard, signBytes, guardedSign,
  MAX_ALLOW_PATHS, MAX_DURATION_S, DEFAULT_TTL_S,
  type Policy, type Msg, type SignDoc, type SessionSignature,
} from "./session.js";
export { saveKey, loadKey, deleteKey } from "./storage.js";
export { feeFor, DEFAULT_GAS_PRICE, DEFAULT_FEE_MARGIN, type GasPrice } from "./fee.js";
export {
  read, inspect, resolveRpc, isRealmType, shortLog, NETWORKS,
  type Network, type NodeOptions, type ReadResult, type RealmFunc, type RealmInfo,
} from "./read.js";
// DEFAULT_SESSION_GAS lives in ./chain (entry scribe-session-kit/chain).
export {
  decode, previewText, maxLevel, registryOf, formatCoins, formatUnits, coinsEmpty, KNOWN_DENOMS,
  type Preview, type Action, type Field, type Warning, type Level,
  type Descriptor, type FuncFormat, type ParamFormat, type Registry,
} from "./clearsign.js";
