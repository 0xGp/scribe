// Grant, guard and sign: the TypeScript twin of lib/session (Go).
// Both must produce identical bytes; test/vector.test.mjs checks this
// against test/fixtures/session_vector.json written by the Go code.

import { isAddress } from "./bech32.js";
import { goJSON } from "./gojson.js";
import { SessionKey, type PubKeyJSON } from "./key.js";

export const MAX_ALLOW_PATHS = 8;
export const MAX_DURATION_S = 4 * 365 * 24 * 60 * 60;
export const DEFAULT_TTL_S = 24 * 60 * 60;

export type Msg = Record<string, unknown> & { "@type": string };

/** What the dApp asks the user to allow. Zero values are the safe ones. */
export interface Policy {
  realms: string[];       // realm paths, e.g. gno.land/r/x/tavern
  spendLimit?: string;    // coins, e.g. "2000000ugnot"; network fees count against it
  spendPeriodS?: number;  // seconds; 0 or unset = lifetime cap
  ttlS?: number;          // seconds; unset = 24h
  bankSend?: boolean;
}

const REALM = /^gno\.land\/r\/[a-z0-9_./-]+[a-z0-9_]$/;
const COINS = /^(\d+[a-zA-Z/][a-zA-Z0-9/:._-]*)(,\d+[a-zA-Z/][a-zA-Z0-9/:._-]*)*$/;
const ONE_COIN = /^(\d+)([a-zA-Z/][a-zA-Z0-9/:._-]*)$/;

/** Turns a policy into allow_paths entries. Never produces "*" or vm/run. */
export function allowPaths(p: Policy): string[] {
  const out: string[] = [];
  for (const r of p.realms) {
    if (!REALM.test(r)) throw new Error(`session: ${r} is not a realm path (want gno.land/r/...)`);
    out.push("vm/exec:" + r);
  }
  if (p.bankSend) out.push("bank/send");
  if (out.length === 0) throw new Error("session: policy allows nothing; name at least one realm");
  if (out.length > MAX_ALLOW_PATHS) throw new Error(`session: at most ${MAX_ALLOW_PATHS} permissions`);
  return out;
}

/** The MsgCreateSession the user signs once with their wallet. */
export function buildGrant(creator: string, key: SessionKey, p: Policy, nowUnix = Math.floor(Date.now() / 1000)): Msg {
  if (!isAddress(creator)) throw new Error(`session: ${creator} is not a gno address`);
  const paths = allowPaths(p);
  if (p.spendLimit && !COINS.test(p.spendLimit)) throw new Error(`session: spend limit ${p.spendLimit} is not a coins string`);
  const ttl = p.ttlS ?? DEFAULT_TTL_S;
  if (ttl <= 0 || ttl > MAX_DURATION_S) throw new Error("session: ttl out of range");
  const msg: Msg = {
    "@type": "/auth.m_create_session",
    creator,
    session_key: key.pubKeyJSON(),
    expires_at: String(nowUnix + ttl),
    allow_paths: paths,
  };
  if (p.spendLimit) msg.spend_limit = p.spendLimit;
  if (p.spendPeriodS && p.spendPeriodS > 0) msg.spend_period = String(p.spendPeriodS);
  return msg;
}

/** The MsgRevokeSession that ends the session. */
export function buildRevoke(creator: string, key: SessionKey): Msg {
  return { "@type": "/auth.m_revoke_session", creator, session_key: key.pubKeyJSON() };
}

/** Mirrors the chain's check: throws if the session may not sign msg. */
export function guard(paths: string[], msg: Msg): void {
  const [route, kind] = routeType(msg["@type"]);
  if (route === "auth" || (route === "vm" && ["add_package", "enable_package", "reject_package"].includes(kind))) {
    throw new Error(`session: ${msg["@type"]} can never be signed by a session key`);
  }
  const pkg = typeof msg.pkg_path === "string" ? msg.pkg_path : "";
  for (const e of paths) {
    if (e === "*") return;
    const i = e.indexOf(":");
    const rt = i < 0 ? e : e.slice(0, i);
    if (rt !== `${route}/${kind}`) continue;
    if (i < 0) return;
    const path = e.slice(i + 1);
    if (pkg === path || pkg.startsWith(path + "/")) return;
  }
  throw new Error(`session: ${msg["@type"]}${pkg ? " on " + pkg : ""} is outside this session's permissions`);
}

function routeType(t: string): [string, string] {
  switch (t) {
    case "/vm.m_call": return ["vm", "exec"];
    case "/vm.m_run": return ["vm", "run"];
    case "/vm.m_addpkg": return ["vm", "add_package"];
    case "/bank.MsgSend": return ["bank", "send"];
    case "/bank.MsgMultiSend": return ["bank", "multisend"];
  }
  if (t.startsWith("/auth.")) return ["auth", t.slice(6)];
  return ["unknown", t];
}

export interface SignDoc {
  chainId: string;
  accountNumber: bigint | number; // the session account's own
  sequence: bigint | number;      // the session account's own
  gasWanted: bigint | number;
  gasFee: string;                 // one coin, e.g. "1000000ugnot"
  msgs: Msg[];
  memo?: string;
}

/** Exact bytes a Gno key signs (tm2 sign doc, Ledger fee form, Go JSON). */
export function signBytes(d: SignDoc): Uint8Array {
  const m = ONE_COIN.exec(d.gasFee);
  if (!m) throw new Error(`session: gas fee ${d.gasFee} is not one coin`);
  if (d.msgs.length === 0) throw new Error("session: nothing to sign");
  const msgs = d.msgs.map((msg) => {
    const out: Record<string, unknown> = { ...msg };
    if (Array.isArray(out.args) && out.args.length === 0) delete out.args; // amino omitempty
    return out;
  });
  const payload = {
    account_number: String(d.accountNumber),
    chain_id: d.chainId,
    fee: { amount: [{ amount: m[1], denom: m[2] }], gas: String(d.gasWanted) },
    memo: d.memo ?? "",
    msgs,
    sequence: String(d.sequence),
  };
  return new TextEncoder().encode(goJSON(payload));
}

export interface SessionSignature {
  pub_key: PubKeyJSON;
  signature: string; // base64
  session_addr: string;
}

/** Guards every message, then signs as a session signature. */
export async function guardedSign(key: SessionKey, paths: string[], d: SignDoc): Promise<SessionSignature> {
  for (const msg of d.msgs) guard(paths, msg);
  return { pub_key: key.pubKeyJSON(), signature: await key.signBytes(signBytes(d)), session_addr: key.address };
}
