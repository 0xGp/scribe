// Minimal bech32 (BIP-173) for Gno addresses: prefix "g", 20 data bytes.

const CHARSET = "qpzry9x8gf2tvdw0s3jn54khce6mua7l";
const GEN = [0x3b6a57b2, 0x26508e6d, 0x1ea119fa, 0x3d4233dd, 0x2a1462b3];

function polymod(values: number[]): number {
  let chk = 1;
  for (const v of values) {
    const top = chk >>> 25;
    chk = (((chk & 0x1ffffff) << 5) ^ v) >>> 0;
    for (let i = 0; i < 5; i++) if ((top >>> i) & 1) chk = (chk ^ GEN[i]) >>> 0;
  }
  return chk;
}

function hrpExpand(hrp: string): number[] {
  const out: number[] = [];
  for (const c of hrp) out.push(c.charCodeAt(0) >> 5);
  out.push(0);
  for (const c of hrp) out.push(c.charCodeAt(0) & 31);
  return out;
}

function convertBits(data: Uint8Array | number[], from: number, to: number, pad: boolean): number[] {
  let acc = 0, bits = 0;
  const out: number[] = [];
  const maxv = (1 << to) - 1;
  for (const b of data) {
    acc = (acc << from) | b;
    bits += from;
    while (bits >= to) {
      bits -= to;
      out.push((acc >> bits) & maxv);
    }
  }
  if (pad && bits > 0) out.push((acc << (to - bits)) & maxv);
  else if (!pad && (bits >= from || ((acc << (to - bits)) & maxv))) throw new Error("bech32: invalid padding");
  return out;
}

/** Encodes 20 address bytes as a Gno address (g1...). */
export function encodeAddress(bytes: Uint8Array): string {
  const five = convertBits(bytes, 8, 5, true);
  const pm = polymod([...hrpExpand("g"), ...five, 0, 0, 0, 0, 0, 0]) ^ 1;
  let s = "g1";
  for (const v of five) s += CHARSET[v];
  for (let i = 0; i < 6; i++) s += CHARSET[(pm >>> (5 * (5 - i))) & 31];
  return s;
}

/** Checks a Gno address: prefix g, valid checksum, 20 bytes. */
export function isAddress(s: string): boolean {
  if (s !== s.toLowerCase() || !s.startsWith("g1")) return false;
  const five: number[] = [];
  for (const c of s.slice(2)) {
    const i = CHARSET.indexOf(c);
    if (i < 0) return false;
    five.push(i);
  }
  if (five.length < 6 || polymod([...hrpExpand("g"), ...five]) !== 1) return false;
  try {
    return convertBits(five.slice(0, -6), 5, 8, false).length === 20;
  } catch {
    return false;
  }
}
