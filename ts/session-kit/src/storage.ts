// Browser key storage. CryptoKey objects can be stored in IndexedDB as they
// are; a key created with extractable=false keeps its private part out of
// reach of page scripts. SCAFFOLD: untested in a browser.

import { SessionKey } from "./key.js";

const DB = "scribe-session-kit";
const STORE = "keys";

function open(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const req = indexedDB.open(DB, 1);
    req.onupgradeneeded = () => req.result.createObjectStore(STORE);
    req.onsuccess = () => resolve(req.result);
    req.onerror = () => reject(req.error);
  });
}

function tx<T>(mode: IDBTransactionMode, run: (s: IDBObjectStore) => IDBRequest<T>): Promise<T> {
  return open().then((db) => new Promise<T>((resolve, reject) => {
    const req = run(db.transaction(STORE, mode).objectStore(STORE));
    req.onsuccess = () => resolve(req.result);
    req.onerror = () => reject(req.error);
  }));
}

/** Saves a key pair under a name, e.g. the dApp origin + user address. */
export function saveKey(name: string, pair: { privateKey: CryptoKey; publicKey: CryptoKey }): Promise<IDBValidKey> {
  return tx("readwrite", (s) => s.put(pair, name));
}

/** Loads a saved key, or null. */
export async function loadKey(name: string): Promise<SessionKey | null> {
  const pair = await tx<{ privateKey: CryptoKey; publicKey: CryptoKey } | undefined>("readonly", (s) => s.get(name));
  return pair ? SessionKey.fromCryptoKeys(pair.privateKey, pair.publicKey) : null;
}

/** Deletes a key; call after revoking the session on-chain. */
export function deleteKey(name: string): Promise<undefined> {
  return tx("readwrite", (s) => s.delete(name));
}
