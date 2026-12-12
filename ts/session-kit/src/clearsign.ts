// Clear signing in the browser: turns a Gno transaction into plain words
// before the user signs it, with warnings for risky patterns. A line-by-line
// port of the Go package lib/clearsign; test/fixtures/clearsign_vector.json
// (written by the Go code) holds the outputs both must produce.
//
//   import { decode, previewText } from "scribe-session-kit";
//   const p = decode(msgs, { [FOO20.pkg_path]: FOO20 });
//   p.actions[0].title;          // "Send 1,000 FOO to g1us84…"
//   if (maxLevel(p) === "danger") showBigRedWarning(p);
//
// Field names follow `scribe decode --json`, so a Go server and a web page
// can pass previews to each other unchanged.

import { goJSON } from "./gojson.js";

/** Weight of a warning. */
export type Level = "info" | "warn" | "danger";

/** Something the signer should know before signing. */
export interface Warning { level: Level; text: string }

/** One labelled value in a preview. */
export interface Field { label: string; value: string }

/** One message of the transaction, described in plain words. */
export interface Action {
  type: string;      // amino type, e.g. /vm.m_call
  title: string;     // e.g. "Send 1,000 FOO to g1abc…"
  realm?: string;
  verified: boolean; // described by a reviewed descriptor
  fields: Field[];
  warnings?: Warning[];
}

/** The whole transaction, described in plain words. */
export interface Preview {
  chain_id?: string;
  fee?: string;
  gas_limit?: string;
  memo?: string;
  actions: Action[];
  warnings?: Warning[]; // transaction-level
}

/** How to show one argument (ERC-7730 style). */
export interface ParamFormat {
  name: string;
  label: string;
  format?: "raw" | "address" | "amount" | "bool" | "timestamp" | string;
  decimals?: number;
  symbol?: string;
}

/** How to show one function. */
export interface FuncFormat {
  intent: string;                          // template, e.g. "Send {amount} to {to}"
  risk?: "" | "approval" | "admin" | "irreversible" | string;
  params: ParamFormat[] | null;
}

/** Tells a wallet how to show calls to one realm (a registry/*.json file). */
export interface Descriptor {
  pkg_path: string;
  name: string;
  verified: boolean;
  addresses?: Record<string, string>;      // known address → label
  functions: Record<string, FuncFormat>;
}

/** Descriptors by realm path. */
export type Registry = Record<string, Descriptor>;

/** Builds a registry from descriptors, e.g. JSON files fetched from your site. */
export function registryOf(...descriptors: Descriptor[]): Registry {
  const reg: Registry = {};
  for (const d of descriptors) {
    if (!d?.pkg_path) throw new Error("clearsign: descriptor without pkg_path");
    reg[d.pkg_path] = d;
  }
  return reg;
}

/**
 * Reads a transaction and returns its preview.
 *
 * Input: amino JSON (a string or an already-parsed value) in any of these
 * shapes: a std.Tx ({msg: [...]}), a sign document ({chain_id, msgs: [...]}),
 * one message ({"@type": ...}), a list of messages, or wallet-style messages
 * ({type: "/vm.m_call", value: {...}}, as Adena's DoContract takes them).
 * Throws: the input is not JSON or has none of these shapes.
 */
export function decode(tx: string | unknown, reg: Registry = {}): Preview {
  let raw: unknown = tx;
  if (typeof tx === "string") {
    try {
      raw = JSON.parse(tx);
    } catch (e) {
      throw new Error(`clearsign: not JSON: ${(e as Error).message}`);
    }
  }
  const p: Preview = { actions: [] };
  let msgs: unknown;
  if (Array.isArray(raw)) {
    msgs = raw;
  } else if (isObject(raw)) {
    if (raw.msg != null) msgs = raw.msg;
    else if (raw.msgs != null) msgs = raw.msgs;
    else if (raw["@type"] != null || isTyped(raw)) msgs = [raw];
    else throw new Error("clearsign: no msg, msgs or @type field");
    setIf(p, "chain_id", str(raw.chain_id));
    setIf(p, "memo", str(raw.memo));
    const [fee, gas] = readFee(raw.fee);
    setIf(p, "fee", fee);
    setIf(p, "gas_limit", gas);
  } else {
    throw new Error("clearsign: want a JSON object or array");
  }
  if (!Array.isArray(msgs) || msgs.length === 0) throw new Error("clearsign: transaction has no messages");
  for (const m of msgs) {
    if (!isObject(m)) throw new Error("clearsign: a message is not a JSON object");
    p.actions.push(decodeMsg(unwrapTyped(m), reg));
  }
  if (p.actions.length > 1) {
    p.warnings = [{ level: "info", text: `This transaction does ${p.actions.length} things at once; all of them happen or none do.` }];
  }
  return p;
}

/** The highest warning level in the preview, or "" if none. */
export function maxLevel(p: Preview): Level | "" {
  const rank: Record<string, number> = { info: 1, warn: 2, danger: 3 };
  let best: Level | "" = "";
  const check = (ws?: Warning[]) => {
    for (const w of ws ?? []) if ((rank[w.level] ?? 0) > (rank[best] ?? 0)) best = w.level;
  };
  check(p.warnings);
  for (const a of p.actions) check(a.warnings);
  return best;
}

/** Renders a preview as text, exactly like `scribe decode` prints it. */
export function previewText(p: Preview): string {
  const icon: Record<string, string> = { info: "i", warn: "!", danger: "!!" };
  let b = "";
  p.actions.forEach((a, i) => {
    if (p.actions.length > 1) b += `${i + 1}. `;
    b += a.title;
    if (a.verified) b += "  [described]";
    b += "\n";
    // Go pads with fmt's %-*s: the width is the longest label in bytes,
    // the padding counts runes.
    const width = Math.max(0, ...a.fields.map((f) => byteLen(f.label)));
    for (const f of a.fields) b += `   ${f.label}${" ".repeat(Math.max(0, width - runeLen(f.label)))}  ${f.value}\n`;
    for (const w of a.warnings ?? []) b += `   [${icon[w.level]}] ${w.text}\n`;
    b += "\n";
  });
  if (p.chain_id) b += `Network   ${p.chain_id}\n`;
  if (p.fee) {
    b += `Max fee   ${p.fee}`;
    if (p.gas_limit) b += ` (gas limit ${p.gas_limit})`;
    b += "\n";
  }
  if (p.memo) b += `Memo      ${p.memo}\n`;
  for (const w of p.warnings ?? []) b += `[${icon[w.level]}] ${w.text}\n`;
  return b.replace(/\n+$/, "") + "\n";
}

type Obj = Record<string, unknown>;

function isObject(v: unknown): v is Obj {
  return typeof v === "object" && v !== null && !Array.isArray(v);
}

function setIf(p: Preview, k: "chain_id" | "memo" | "fee" | "gas_limit", v: string) {
  if (v !== "") p[k] = v;
}

function isTyped(m: Obj): boolean {
  return m["@type"] == null && str(m.type) !== "" && isObject(m.value);
}

function unwrapTyped(m: Obj): Obj {
  if (!isTyped(m)) return m;
  const out: Obj = { "@type": m.type };
  for (const [k, v] of Object.entries(m.value as Obj)) if (k !== "@type") out[k] = v;
  return out;
}

function decodeMsg(m: Obj, reg: Registry): Action {
  const typ = str(m["@type"]);
  switch (typ) {
    case "/vm.m_call":
      return decodeCall(m, reg);
    case "/bank.MsgSend": {
      const amt = formatCoins(str(m.amount));
      return {
        type: typ, title: `Send ${amt} to ${str(m.to_address)}`, verified: true,
        fields: [f("From", str(m.from_address)), f("To", str(m.to_address)), f("Amount", amt)],
      };
    }
    case "/vm.m_addpkg":
      return decodeAddPkg(m);
    case "/vm.m_run":
      return decodeRun(m);
    case "/auth.m_create_session":
      return decodeCreateSession(m);
    case "/auth.m_revoke_session":
      return { type: typ, title: "Revoke one session key", verified: true,
        fields: [f("Account", str(m.creator)), f("Session key", pubKeyShort(m.session_key))] };
    case "/auth.m_revoke_all_sessions":
      return { type: typ, title: "Revoke all your session keys", verified: true, fields: [f("Account", str(m.creator))] };
  }
  return {
    type: typ, title: "Unknown message " + typ, verified: false,
    fields: [f("Raw", compactJSON(m))],
    warnings: [w("danger", "This wallet does not know this message type. Do not sign unless you know exactly what it does.")],
  };
}

function decodeCall(m: Obj, reg: Registry): Action {
  const pkg = str(m.pkg_path), fn = str(m.func);
  const args = strSlice(m.args);
  const send = str(m.send);
  const a: Action = { type: "/vm.m_call", title: "", realm: pkg, verified: false, fields: [] };
  const warnings: Warning[] = [];

  const d = own(reg, pkg);
  const ff = d ? own(d.functions ?? {}, fn) : undefined;
  if (d && ff) {
    a.verified = !!d.verified;
    const params = ff.params ?? [];
    const values: Record<string, string> = {};
    for (let i = 0; i < params.length && i < args.length; i++) {
      const pf = params[i];
      const v = formatArg(args[i], pf, d);
      values[pf.name] = v;
      a.fields.push(f(pf.label, v));
      if (ff.risk === "approval" && pf.format === "amount" && isHuge(args[i])) {
        warnings.push(w("danger", "Unlimited approval: the spender could take all of this token you ever hold."));
      }
    }
    for (let i = params.length; i < args.length; i++) {
      a.fields.push(f(`Extra argument ${i + 1}`, args[i]));
      warnings.push(w("warn", "The call has more arguments than its description lists."));
    }
    a.title = fill(ff.intent ?? "", values);
    a.fields.unshift(f("Realm", `${d.name ?? ""} (${pkg})`), f("Function", fn));
    if (ff.risk === "approval") warnings.push(w("warn", "This gives another address the right to move your tokens."));
    else if (ff.risk === "admin") warnings.push(w("warn", "This is an admin action on the realm."));
    else if (ff.risk === "irreversible") warnings.push(w("warn", "This cannot be undone."));
    if (!d.verified) warnings.push(w("info", "This description was generated, not reviewed."));
  } else {
    a.title = `Call ${fn} on ${pkg}`;
    a.fields = [f("Realm", pkg), f("Function", fn), ...args.map((v, i) => f(`Argument ${i + 1}`, v))];
    warnings.push(w("warn", "No description for this realm: the arguments are shown raw. Check the realm path carefully."));
  }
  if (!coinsEmpty(send)) {
    a.fields.push(f("Coins sent with the call", formatCoins(send)));
    warnings.push(w("warn", `You send ${formatCoins(send)} to the realm with this call.`));
  }
  const dep = str(m.max_deposit);
  if (!coinsEmpty(dep)) a.fields.push(f("Storage deposit up to", formatCoins(dep)));
  const caller = str(m.caller);
  if (caller !== "") a.fields.push(f("Signer", caller));
  if (pkg === "") delete a.realm;
  if (warnings.length) a.warnings = warnings;
  return a;
}

function decodeAddPkg(m: Obj): Action {
  const pkg = isObject(m.package) ? m.package : {};
  const path = str(pkg.path);
  const files = Array.isArray(pkg.files) ? pkg.files : [];
  const kind = path.includes("/r/") ? "realm" : "package";
  const a: Action = {
    type: "/vm.m_addpkg", title: `Deploy ${kind} ${path}`, realm: path, verified: true,
    fields: [f("Path", path), f("Files", fileNames(files).join(", ")), f("Creator", str(m.creator))],
  };
  if (path === "") delete a.realm;
  const s = str(m.send);
  if (!coinsEmpty(s)) a.fields.push(f("Coins sent", formatCoins(s)));
  const dep = str(m.max_deposit);
  if (!coinsEmpty(dep)) a.fields.push(f("Storage deposit up to", formatCoins(dep)));
  a.warnings = [w("info", "Deployed code is permanent and public.")];
  return a;
}

function decodeRun(m: Obj): Action {
  const pkg = isObject(m.package) ? m.package : {};
  const files = Array.isArray(pkg.files) ? pkg.files : [];
  let size = 0;
  for (const x of files) if (isObject(x)) size += byteLen(str(x.body));
  const a: Action = {
    type: "/vm.m_run", title: "Run a custom script as you", verified: false,
    fields: [f("Files", fileNames(files).join(", ")), f("Code size", plural(size, "byte")), f("Signer", str(m.caller))],
  };
  const maxSend = str(m.max_send);
  a.fields.push(f("Can move coins out of your account", coinsEmpty(maxSend) ? "no" : "up to " + formatCoins(maxSend)));
  const s = str(m.send);
  if (!coinsEmpty(s)) a.fields.push(f("Coins sent", formatCoins(s)));
  a.warnings = [w("danger", "This runs arbitrary code with your identity. It can call any realm as you. Only sign if you trust where the script came from, and read it first.")];
  return a;
}

function decodeCreateSession(m: Obj): Action {
  const a: Action = {
    type: "/auth.m_create_session", title: "Give a session key permission to act for you", verified: true,
    fields: [f("Account", str(m.creator)), f("Session key", pubKeyShort(m.session_key))],
  };
  const warnings: Warning[] = [];

  const exp = str(m.expires_at);
  if (exp === "" || exp === "0") {
    a.fields.push(f("Expires", "never (until you revoke it)"));
    warnings.push(w("warn", "This session never expires."));
  } else {
    const sec = scanInt(exp);
    a.fields.push(f("Expires", sec === null ? exp : utcMinute(sec) ?? exp));
  }

  for (const p of strSlice(m.allow_paths)) {
    a.fields.push(f("Allowed", describeAllowPath(p)));
    if (p === "*") warnings.push(w("danger", "The session can do anything your account can (except manage sessions)."));
    else if (p === "vm/run") warnings.push(w("danger", "The session can run arbitrary code as you."));
    else if (p === "vm/exec") warnings.push(w("warn", "The session can call any realm as you."));
  }

  const limit = str(m.spend_limit), period = str(m.spend_period);
  if (coinsEmpty(limit)) {
    a.fields.push(f("Spending", "none (it cannot spend coins, including fees)"));
    warnings.push(w("info", "With no spending allowed, the session cannot pay network fees, so it cannot send transactions on a chain that charges fees."));
  } else if (period === "" || period === "0") {
    a.fields.push(f("Spending", "up to " + formatCoins(limit) + " in total"));
  } else {
    a.fields.push(f("Spending", "up to " + formatCoins(limit) + " every " + humanDuration(scanInt(period) ?? 0n)));
  }
  if (!coinsEmpty(limit)) warnings.push(w("info", "Network fees paid by the session count against its spending limit."));
  if (warnings.length) a.warnings = warnings;
  return a;
}

function describeAllowPath(p: string): string {
  if (p === "*") return "everything";
  if (p === "vm/exec") return "calls to any realm";
  if (p.startsWith("vm/exec:")) return "calls to " + p.slice("vm/exec:".length) + " (and realms under it)";
  if (p === "vm/run") return "running custom scripts";
  if (p === "bank/send") return "sending coins";
  if (p === "bank/multisend") return "sending coins to many addresses";
  return p + " (unrecognised)";
}

function humanDuration(sec: bigint): string {
  if (sec % 86400n === 0n) return plural(sec / 86400n, "day");
  if (sec % 3600n === 0n) return plural(sec / 3600n, "hour");
  if (sec % 60n === 0n) return plural(sec / 60n, "minute");
  return plural(sec, "second");
}

function formatArg(v: string, pf: ParamFormat, d: Descriptor): string {
  switch (pf.format) {
    case "address": {
      const label = d.addresses ? own(d.addresses, v) : undefined;
      return label !== undefined ? `${label} (${v})` : v;
    }
    case "amount": {
      if (isHuge(v)) return "unlimited " + (pf.symbol ?? "");
      let s = formatUnits(v, pf.decimals ?? 0);
      if (pf.symbol) s += " " + pf.symbol;
      return s;
    }
    case "bool":
      return v === "true" ? "yes" : "no";
    case "timestamp": {
      const sec = scanInt(v);
      const t = sec === null ? undefined : utcMinute(sec);
      if (t !== undefined) return t;
    }
  }
  return v;
}

/** Replaces {name} placeholders in an intent template, longest names first. */
function fill(tmpl: string, values: Record<string, string>): string {
  const keys = Object.keys(values).sort((a, b) => b.length - a.length);
  for (const k of keys) tmpl = tmpl.split("{" + k + "}").join(values[k]);
  return tmpl;
}

function readFee(v: unknown): [string, string] {
  if (!isObject(v)) return ["", ""];
  const gf = str(v.gas_fee);
  if (gf !== "") return [formatCoins(gf), str(v.gas_wanted)]; // std.Tx form
  if (Array.isArray(v.amount)) { // sign-document form
    const parts = v.amount.filter(isObject).map((a) => str(a.amount) + str(a.denom));
    return [formatCoins(parts.join(",")), str(v.gas)];
  }
  return ["", str(v.gas_wanted)];
}

function pubKeyShort(v: unknown): string {
  if (!isObject(v)) return str(v);
  const k = new TextEncoder().encode(str(v.value));
  if (k.length <= 16) return str(v.value);
  const dec = new TextDecoder();
  return dec.decode(k.slice(0, 8)) + "…" + dec.decode(k.slice(k.length - 6));
}

function fileNames(files: unknown[]): string[] {
  return files.filter(isObject).map((x) => str(x.name));
}

// ---- coins and amounts ----

/** Display units for coin denominations; 1 GNOT = 1,000,000 ugnot. */
export const KNOWN_DENOMS: Record<string, { symbol: string; decimals: number }> = {
  ugnot: { symbol: "GNOT", decimals: 6 },
};

const COIN_RE = /^(\d+)([a-zA-Z/][a-zA-Z0-9/:._-]*)$/;

/**
 * Turns "1500000ugnot,3foo" into "1.5 GNOT, 3 foo"; "" into "nothing".
 * Strings that do not parse come back unchanged, so nothing is hidden.
 */
export function formatCoins(s: string): string {
  s = s.trim();
  if (s === "") return "nothing";
  const out: string[] = [];
  for (const part of s.split(",")) {
    const m = COIN_RE.exec(part.trim());
    if (!m) return s;
    const d = own(KNOWN_DENOMS, m[2]);
    out.push(d ? formatUnits(m[1], d.decimals) + " " + d.symbol : m[1] + " " + m[2]);
  }
  return out.join(", ");
}

/** Whether a coins string moves no value ("", "0ugnot", "0ugnot,0foo"). */
export function coinsEmpty(s: string): boolean {
  s = s.trim();
  if (s === "") return true;
  for (const part of s.split(",")) {
    const m = COIN_RE.exec(part.trim());
    if (!m || m[1].replace(/^0+|0+$/g, "") !== "") return false;
  }
  return true;
}

/**
 * Shows an integer amount of base units with `decimals` decimals:
 * ("15000000", 4) → "1,500". Non-numbers come back unchanged.
 */
export function formatUnits(raw: string, decimals: number): string {
  const t = raw.trim();
  if (!/^[+-]?\d+$/.test(t)) return raw;
  let n = BigInt(t);
  const neg = n < 0n;
  if (neg) n = -n;
  let s = n.toString();
  if (decimals > 0) {
    if (s.length <= decimals) s = "0".repeat(decimals - s.length + 1) + s;
    const whole = s.slice(0, s.length - decimals);
    const frac = s.slice(s.length - decimals).replace(/0+$/, "");
    s = group(whole) + (frac ? "." + frac : "");
  } else {
    s = group(s);
  }
  return neg ? "-" + s : s;
}

function group(s: string): string {
  if (s.length <= 3) return s;
  const pre = s.length % 3;
  const parts = pre ? [s.slice(0, pre)] : [];
  for (let i = pre; i < s.length; i += 3) parts.push(s.slice(i, i + 3));
  return parts.join(",");
}

/** At least 2^62: effectively unlimited (the "infinite approval" pattern). */
function isHuge(raw: string): boolean {
  if (!/^[+-]?\d+$/.test(raw)) return false;
  return BigInt(raw) >= 1n << 62n;
}

function plural(n: number | bigint, word: string): string {
  return String(n) === "1" ? `1 ${word}` : `${n} ${word}s`;
}

// ---- Go-compatible helpers ----

/** Go's str(): strings as is, numbers as %.0f, anything else as Go JSON. */
function str(v: unknown): string {
  if (v === null || v === undefined) return "";
  if (typeof v === "string") return v;
  if (typeof v === "number") return formatF0(v);
  return goJSON(v);
}

function strSlice(v: unknown): string[] {
  return Array.isArray(v) ? v.map(str) : [];
}

/** fmt.Sprintf("%.0f", x): rounds half to even, keeps the sign of zero. */
function formatF0(x: number): string {
  if (!Number.isFinite(x)) return x > 0 ? "+Inf" : x < 0 ? "-Inf" : "NaN";
  let r: number;
  if (Number.isInteger(x)) {
    r = x;
  } else {
    const fl = Math.floor(x), diff = x - fl;
    r = diff > 0.5 ? fl + 1 : diff < 0.5 ? fl : (fl % 2 === 0 ? fl : fl + 1);
  }
  if (r === 0) return Object.is(x, -0) || x < 0 ? "-0" : "0";
  return BigInt(r).toString();
}

function compactJSON(v: unknown): string {
  const b = new TextEncoder().encode(goJSON(v));
  if (b.length > 300) return new TextDecoder().decode(b.slice(0, 300)) + "…";
  return new TextDecoder().decode(b);
}

const INT64_MAX = (1n << 63n) - 1n, INT64_MIN = -(1n << 63n);

/**
 * fmt.Sscan into an int64: skips leading space, reads a sign, a base
 * prefix (0b, 0o, 0x, or a leading 0 for octal) and digits, ignores what
 * follows. null when Go's scan would fail.
 */
function scanInt(s: string): bigint | null {
  let i = 0;
  while (i < s.length && /\s/.test(s[i])) i++;
  let tok = "";
  if (s[i] === "+" || s[i] === "-") tok += s[i++];
  let digits = "0123456789_";
  let base = 10;
  let haveDigits = false;
  if (s[i] === "0") {
    tok += s[i++];
    haveDigits = true;
    const c = (s[i] ?? "").toLowerCase();
    if (c === "b") { tok += s[i++]; digits = "01_"; base = 2; haveDigits = false; }
    else if (c === "o") { tok += s[i++]; digits = "01234567_"; base = 8; haveDigits = false; }
    else if (c === "x") { tok += s[i++]; digits = "0123456789abcdefABCDEF_"; base = 16; haveDigits = false; }
    else { digits = "01234567_"; base = 8; }
  }
  const start = i;
  while (i < s.length && digits.includes(s[i])) i++;
  if (!haveDigits && i === start) return null;
  tok += s.slice(start, i);
  if (!underscoreOK(tok)) return null;
  let body = tok.replace(/_/g, "").replace(/^[+-]/, "");
  if (base !== 10 && /^0[box]/i.test(body)) body = body.slice(2);
  else if (base === 8) body = body.replace(/^0/, "");
  if (body === "") {
    if (base === 8) body = "0";
    else return null;
  }
  const prefix = base === 2 ? "0b" : base === 8 ? "0o" : base === 16 ? "0x" : "";
  let n = BigInt(prefix + body);
  if (tok.startsWith("-")) n = -n;
  return n > INT64_MAX || n < INT64_MIN ? null : n;
}

/** Go's strconv underscoreOK: underscores only between digits or after a base prefix. */
function underscoreOK(s: string): boolean {
  let saw = "^";
  let i = 0;
  if (s[0] === "-" || s[0] === "+") s = s.slice(1);
  let hex = false;
  if (s.length >= 2 && s[0] === "0" && "box".includes(s[1].toLowerCase())) {
    i = 2;
    saw = "0";
    hex = s[1].toLowerCase() === "x";
  }
  for (; i < s.length; i++) {
    const c = s[i];
    if ((c >= "0" && c <= "9") || (hex && /[a-f]/i.test(c))) { saw = "0"; continue; }
    if (c === "_") {
      if (saw !== "0") return false;
      saw = "_";
      continue;
    }
    if (saw === "_") return false;
    saw = "!";
  }
  return saw !== "_";
}

/**
 * time.Unix(sec, 0).UTC().Format("2006-01-02 15:04 UTC") for any int64,
 * with BigInt civil-date math (H. Hinnant's days-to-civil), so far-future
 * expiries read the same as in Go instead of failing like JS Date.
 */
function utcMinute(sec: bigint): string | undefined {
  const floorDiv = (a: bigint, b: bigint) => (a >= 0n ? a / b : -((-a + b - 1n) / b));
  const days = floorDiv(sec, 86400n);
  const rem = sec - days * 86400n;
  const z = days + 719468n;
  const era = floorDiv(z, 146097n);
  const doe = z - era * 146097n;
  const yoe = (doe - doe / 1460n + doe / 36524n - doe / 146096n) / 365n;
  const doy = doe - (365n * yoe + yoe / 4n - yoe / 100n);
  const mp = (5n * doy + 2n) / 153n;
  const day = doy - (153n * mp + 2n) / 5n + 1n;
  const month = mp < 10n ? mp + 3n : mp - 9n;
  const year = yoe + era * 400n + (month <= 2n ? 1n : 0n);
  const pad = (n: bigint, w = 2) => (n < 0n ? -n : n).toString().padStart(w, "0");
  return `${year < 0n ? "-" : ""}${pad(year, 4)}-${pad(month)}-${pad(day)} ${pad(rem / 3600n)}:${pad((rem % 3600n) / 60n)} UTC`;
}

function own<T>(o: Record<string, T>, k: string): T | undefined {
  return Object.prototype.hasOwnProperty.call(o, k) ? o[k] : undefined;
}

function byteLen(s: string): number {
  return new TextEncoder().encode(s).length;
}

function runeLen(s: string): number {
  return [...s].length;
}

function f(label: string, value: string): Field {
  return { label, value };
}

function w(level: Level, text: string): Warning {
  return { level, text };
}
