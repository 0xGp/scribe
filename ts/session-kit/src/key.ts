// Session keys with WebCrypto Ed25519 (browsers and Node 20+). In the
// browser, create keys non-extractable so page scripts cannot copy the
// private key; store the CryptoKey object in IndexedDB (see storage.ts).

import { encodeAddress } from "./bech32.js";

export interface PubKeyJSON {
  "@type": "/tm.PubKeyEd25519";
  value: string; // base64
}

export class SessionKey {
  private constructor(
    private readonly priv: CryptoKey,
    readonly pubKey: Uint8Array,
    readonly address: string,
  ) {}

  /** Creates a new key. extractable=false is the right choice in a browser. */
  static async generate(extractable = false): Promise<SessionKey> {
    const pair = (await crypto.subtle.generateKey({ name: "Ed25519" }, extractable, ["sign", "verify"])) as CryptoKeyPair;
    const pub = new Uint8Array(await crypto.subtle.exportKey("raw", pair.publicKey));
    return new SessionKey(pair.privateKey, pub, await addressOf(pub));
  }

  /** Rebuilds a key from a 32-byte seed (tests, CLI interop). */
  static async fromSeed(seed: Uint8Array): Promise<SessionKey> {
    if (seed.length !== 32) throw new Error("session: seed must be 32 bytes");
    const pkcs8 = new Uint8Array([0x30, 0x2e, 0x02, 0x01, 0x00, 0x30, 0x05, 0x06, 0x03, 0x2b, 0x65, 0x70, 0x04, 0x22, 0x04, 0x20, ...seed]);
    const priv = await crypto.subtle.importKey("pkcs8", pkcs8, { name: "Ed25519" }, true, ["sign"]);
    const jwk = await crypto.subtle.exportKey("jwk", priv);
    const pub = base64urlDecode(jwk.x!);
    return new SessionKey(priv, pub, await addressOf(pub));
  }

  /** Rebuilds a key from a stored CryptoKey pair. */
  static async fromCryptoKeys(privateKey: CryptoKey, publicKey: CryptoKey): Promise<SessionKey> {
    const pub = new Uint8Array(await crypto.subtle.exportKey("raw", publicKey));
    return new SessionKey(privateKey, pub, await addressOf(pub));
  }

  /** Public key in amino JSON form. */
  pubKeyJSON(): PubKeyJSON {
    return { "@type": "/tm.PubKeyEd25519", value: base64(this.pubKey) };
  }

  /** Signs raw bytes; returns base64. */
  async signBytes(bytes: Uint8Array): Promise<string> {
    return base64(new Uint8Array(await crypto.subtle.sign({ name: "Ed25519" }, this.priv, new Uint8Array(bytes))));
  }
}

/** tm2 ed25519 address rule: first 20 bytes of SHA-256(pubkey), bech32 "g". */
export async function addressOf(pub: Uint8Array): Promise<string> {
  const sum = new Uint8Array(await crypto.subtle.digest("SHA-256", new Uint8Array(pub)));
  return encodeAddress(sum.slice(0, 20));
}

export function base64(b: Uint8Array): string {
  let s = "";
  for (const x of b) s += String.fromCharCode(x);
  return btoa(s);
}

function base64urlDecode(s: string): Uint8Array {
  const b = atob(s.replace(/-/g, "+").replace(/_/g, "/") + "===".slice((s.length + 3) % 4));
  return Uint8Array.from(b, (c) => c.charCodeAt(0));
}
