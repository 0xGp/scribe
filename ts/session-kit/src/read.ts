// Read realms from the browser (or Node 18+) with plain fetch: no
// dependencies, no bundler needed. The same queries as `scribe read` and
// `scribe inspect`.
//
//   import { read, inspect } from "scribe-session-kit";
//   const [supply, mine] = await read("gno.land/r/gnoland/wugnot", ["TotalSupply()", `BalanceOf("${addr}")`]);
//   const realm = await inspect("gno.land/r/gnoland/wugnot");   // realm.calls, realm.queries

/** A known Gno chain. */
export interface Network { rpc: string; chainId: string }

/** Names `net` accepts (docs.gno.land/resources/gnoland-networks). */
export const NETWORKS: Record<string, Network> = {
  onyx: { rpc: "https://rpc.latest.testnets.gno.land:443", chainId: "onyx-1" },
  testnet: { rpc: "https://rpc.latest.testnets.gno.land:443", chainId: "onyx-1" },
  mainnet: { rpc: "https://rpc.gno.land:443", chainId: "gnoland-1" },
  local: { rpc: "http://127.0.0.1:26657", chainId: "dev" },
};

/** Options shared by read and inspect. */
export interface NodeOptions {
  /** onyx (default), mainnet, local, or an RPC URL. */
  net?: string;
  /** Use this fetch instead of the global one (tests, custom transports). */
  fetch?: typeof fetch;
}

/** The RPC URL for a network name or URL; onyx when empty. */
export function resolveRpc(net = "onyx"): string {
  if (net.includes("://")) return net;
  const n = NETWORKS[net.toLowerCase()];
  if (!n) throw new Error(`scribe: unknown network "${net}": use onyx, mainnet, local or a URL`);
  return n.rpc;
}

/** One read: its value as the node prints it, e.g. "(42 int64)", or an error. */
export interface ReadResult { expr: string; value?: string; error?: string }

/**
 * Reads many expressions on one realm in a single request (a JSON-RPC
 * batch, like Ethereum's Multicall). One failing read does not sink the
 * others: it gets `error` and the rest still get `value`.
 *
 * Throws: the request as a whole failed (network, node down).
 */
export async function read(pkg: string, exprs: string[], o: NodeOptions = {}): Promise<ReadResult[]> {
  if (exprs.length === 0) return [];
  const body = exprs.map((e, i) => query(String(i), "vm/qeval", `${pkg}.${e}`));
  const answers = await post(resolveRpc(o.net), body, o.fetch);
  if (!Array.isArray(answers)) throw new Error("scribe: node did not answer the batch (it may refuse batches)");
  const out: ReadResult[] = exprs.map((expr) => ({ expr, error: "no answer" }));
  for (const a of answers) {
    const i = Number(a?.id);
    if (!Number.isInteger(i) || i < 0 || i >= out.length) continue;
    const r = answerData(a);
    out[i] = "error" in r ? { expr: exprs[i], error: r.error } : { expr: exprs[i], value: r.data.trim() };
  }
  return out;
}

/** One exported function of a realm. */
export interface RealmFunc {
  name: string;
  params: { name: string; type: string }[]; // without the leading `cur realm`
  results: string[];
  /** call: changes state, needs a signed transaction. query: a free read. */
  kind: "call" | "query";
}

/** What a realm can do. */
export interface RealmInfo { pkgPath: string; funcs: RealmFunc[]; calls: RealmFunc[]; queries: RealmFunc[] }

/**
 * Lists a realm's exported functions (vm/qfuncs), split into calls and
 * queries, sorted by name.
 *
 * Throws: the node cannot be reached or does not know the realm.
 */
export async function inspect(pkg: string, o: NodeOptions = {}): Promise<RealmInfo> {
  const a = await post(resolveRpc(o.net), query("scribe", "vm/qfuncs", pkg), o.fetch);
  const r = answerData(a);
  if ("error" in r) throw new Error(`scribe: inspect ${pkg}: ${r.error}`);
  const sigs = JSON.parse(r.data) as { FuncName: string; Params: { Name: string; Type: string }[] | null; Results: { Type: string }[] | null }[];
  const funcs = sigs.map((s): RealmFunc => {
    const ps = s.Params ?? [];
    const crossing = ps.length > 0 && isRealmType(ps[0].Type);
    return {
      name: s.FuncName,
      params: (crossing ? ps.slice(1) : ps).map((p) => ({ name: p.Name, type: p.Type })),
      results: (s.Results ?? []).map((x) => x.Type),
      kind: crossing ? "call" : "query",
    };
  }).sort((a, b) => a.name.localeCompare(b.name));
  return { pkgPath: pkg, funcs, calls: funcs.filter((f) => f.kind === "call"), queries: funcs.filter((f) => f.kind === "query") };
}

/**
 * Whether a qfuncs type is the builtin `realm` (a crossing function's
 * first parameter). Same rule as Go's abi.IsRealmType: live nodes spell it
 * as a sealed interface, which only the builtin can have.
 */
export function isRealmType(t: string): boolean {
  t = t.trim();
  if (t === "realm" || t === ".uverse.realm") return true;
  return t.startsWith("interface {") && t.includes(".seal func()") && t.includes(".uverse.realm");
}

function query(id: string, path: string, data: string) {
  return { jsonrpc: "2.0", id, method: "abci_query", params: { path, data: toBase64(data) } };
}

type Answer = { id?: string; result?: { response?: { ResponseBase?: { Error: unknown; Data: string | null; Log: string } } }; error?: { message: string; data?: string } };

/** Posts JSON-RPC, retrying once on a gateway error (every query here only reads). */
async function post(url: string, body: unknown, f: typeof fetch = fetch): Promise<any> {
  for (let attempt = 0; ; attempt++) {
    const res = await f(url, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
    if ([502, 503, 504].includes(res.status) && attempt === 0) continue;
    if (!res.ok && !(res.headers.get("content-type") ?? "").includes("json")) {
      throw new Error(`scribe: node answered HTTP ${res.status}${[502, 503, 504].includes(res.status) ? "; it may be down or overloaded, try again later" : ""}`);
    }
    return res.json();
  }
}

function answerData(a: Answer): { data: string } | { error: string } {
  if (a?.error) return { error: `${a.error.message} ${a.error.data ?? ""}`.trim() };
  const rb = a?.result?.response?.ResponseBase;
  if (!rb) return { error: "empty answer" };
  if (rb.Error) return { error: shortLog(rb.Log) };
  return { data: rb.Data ? fromBase64(rb.Data) : "" };
}

/** The readable line of a node error log (same rule as Go's rpc.shortLog). */
export function shortLog(log: string): string {
  const lines = (log ?? "").split("\n");
  const i = lines.findIndex((l) => l.trim() === "Msg Traces:");
  if (i >= 0 && i + 1 < lines.length) {
    const j = lines[i + 1].indexOf(" - ");
    if (j >= 0 && lines[i + 1].slice(j + 3).trim()) return lines[i + 1].slice(j + 3).trim().replace(/[:\s]+$/, "");
  }
  const d = lines.find((l) => l.trim().startsWith("Data: "));
  if (d) return d.trim().slice(6);
  return lines.map((l) => l.trim()).find((l) => l && !l.startsWith("--=")) ?? "(no log)";
}

function toBase64(s: string): string {
  let bin = "";
  for (const b of new TextEncoder().encode(s)) bin += String.fromCharCode(b);
  return btoa(bin);
}

function fromBase64(s: string): string {
  return new TextDecoder().decode(Uint8Array.from(atob(s), (c) => c.charCodeAt(0)));
}
