// Go-compatible JSON: the chain builds sign bytes with Go's json.Marshal,
// which sorts object keys by byte order and escapes <, >, &, U+2028 and
// U+2029. JSON.stringify does neither, so sign bytes need this encoder.

/** Encodes a value exactly as Go's encoding/json would after a round trip. */
export function goJSON(v: unknown): string {
  if (v === null || v === undefined) return "null";
  if (typeof v === "string") return goString(v);
  if (typeof v === "boolean") return v ? "true" : "false";
  if (typeof v === "number") {
    if (!Number.isFinite(v)) throw new Error("gojson: non-finite number");
    return JSON.stringify(v); // sign docs carry numbers as strings; kept for completeness
  }
  if (Array.isArray(v)) return "[" + v.map(goJSON).join(",") + "]";
  if (typeof v === "object") {
    const obj = v as Record<string, unknown>;
    const keys = Object.keys(obj).filter((k) => obj[k] !== undefined).sort(byteOrder);
    return "{" + keys.map((k) => goString(k) + ":" + goJSON(obj[k])).join(",") + "}";
  }
  throw new Error(`gojson: cannot encode ${typeof v}`);
}

function byteOrder(a: string, b: string): number {
  const ea = new TextEncoder().encode(a);
  const eb = new TextEncoder().encode(b);
  for (let i = 0; i < Math.min(ea.length, eb.length); i++) {
    if (ea[i] !== eb[i]) return ea[i] - eb[i];
  }
  return ea.length - eb.length;
}

const LS = new RegExp(String.fromCharCode(0x2028), "g");
const PS = new RegExp(String.fromCharCode(0x2029), "g");

function goString(s: string): string {
  return JSON.stringify(s)
    .replace(/</g, "\\u003c")
    .replace(/>/g, "\\u003e")
    .replace(/&/g, "\\u0026")
    .replace(LS, "\\u2028")
    .replace(PS, "\\u2029");
}
