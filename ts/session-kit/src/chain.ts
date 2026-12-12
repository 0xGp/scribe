// scribe-session-kit/chain: talk to a Gno node as a session key.
//
// The official clients (gno-js-client 4.1, tm2-js-client 4.0) can create,
// revoke and read sessions from the main wallet, but their Wallet always
// signs with the main key (session_addr ""). This module adds the missing
// part: sending transactions signed by a session key. It reuses their
// protobuf encoders and session queries, so only the session signature is
// ours.
//
//   import { SessionClient } from "scribe-session-kit/chain";
//   const client = await SessionClient.connect({ rpcUrl, master, key });
//   const { hash } = await client.call("gno.land/r/me/tavernbank", "Order", ["ale", "450"]);

import { GnoJSONRPCProvider, MsgCall, MsgSend } from "@gnolang/gno-js-client";
import { Tx, TransactionEndpoint } from "@gnolang/tm2-js-client";
import type { SessionKey } from "./key.js";
import { guard, guardedSign, type Msg, type SessionSignature, type SignDoc } from "./session.js";
import { feeFor } from "./fee.js";

/** The node calls this module needs; GnoJSONRPCProvider satisfies it. */
export interface ChainProvider {
  getStatus(): Promise<{ node_info: { network: string } }>;
  getSession(master: string, sessionAddr: string): Promise<{
    account_number?: string; sequence?: string; expires_at?: number;
    allow_paths?: string[]; spend_limit?: string; spend_used?: string;
  }>;
  sendTransaction(txBase64: string, endpoint: TransactionEndpoint.BROADCAST_TX_COMMIT): Promise<unknown>;
}

/** What the chain says about a session right now. */
export interface SessionState {
  accountNumber: bigint;
  sequence: bigint;
  allowPaths: string[];
  expiresAt: number; // unix seconds; 0 = never
  spendLimit: string;
  spendUsed: string;
}

/** Reads a session account (auth/accounts/{master}/session/{sessionAddr}). */
export async function fetchSessionAccount(p: ChainProvider, master: string, sessionAddr: string): Promise<SessionState> {
  const s = await p.getSession(master, sessionAddr);
  return {
    accountNumber: BigInt(s.account_number ?? "0"),
    sequence: BigInt(s.sequence ?? "0"),
    allowPaths: s.allow_paths ?? [],
    expiresAt: s.expires_at ?? 0,
    spendLimit: s.spend_limit ?? "",
    spendUsed: s.spend_used ?? "",
  };
}

/** Wraps an amino JSON message in the protobuf Any the transaction carries. */
export function msgToAny(msg: Msg): { type_url: string; value: Uint8Array } {
  switch (msg["@type"]) {
    case "/vm.m_call":
      return {
        type_url: "/vm.m_call",
        value: MsgCall.encode({
          caller: String(msg.caller ?? ""),
          send: String(msg.send ?? ""),
          max_deposit: String(msg.max_deposit ?? ""),
          pkg_path: String(msg.pkg_path ?? ""),
          func: String(msg.func ?? ""),
          args: Array.isArray(msg.args) ? msg.args.map(String) : [],
        }).finish(),
      };
    case "/bank.MsgSend":
      return {
        type_url: "/bank.MsgSend",
        value: MsgSend.encode({
          from_address: String(msg.from_address ?? ""),
          to_address: String(msg.to_address ?? ""),
          amount: String(msg.amount ?? ""),
        }).finish(),
      };
  }
  throw new Error(`session-kit: ${msg["@type"]} is not supported for session transactions`);
}

/** tm2 PubKeyEd25519 protobuf: message { bytes value = 1 } (tm2/pkg/crypto/ed25519/ed25519.proto). */
export function ed25519PubKeyAny(pub: Uint8Array): { type_url: string; value: Uint8Array } {
  if (pub.length !== 32) throw new Error("session-kit: ed25519 public key must be 32 bytes");
  return { type_url: "/tm.PubKeyEd25519", value: new Uint8Array([0x0a, 0x20, ...pub]) };
}

/** Builds the signed transaction (std.Tx with a session signature). */
export function buildSessionTx(doc: SignDoc, sig: SessionSignature): Tx {
  const pub = Uint8Array.from(atob(sig.pub_key.value), (c) => c.charCodeAt(0));
  return {
    messages: doc.msgs.map(msgToAny),
    fee: { gas_wanted: BigInt(doc.gasWanted), gas_fee: doc.gasFee },
    signatures: [{
      pub_key: ed25519PubKeyAny(pub),
      signature: Uint8Array.from(atob(sig.signature), (c) => c.charCodeAt(0)),
      session_addr: sig.session_addr,
    }],
    memo: doc.memo ?? "",
  };
}

/** Encodes a transaction as the base64 string broadcast_tx_* expects. */
export function encodeTx(tx: Tx): string {
  const bz = Tx.encode(tx).finish();
  let s = "";
  for (const b of bz) s += String.fromCharCode(b);
  return btoa(s);
}

export interface CallOptions {
  send?: string;        // coins sent with the call, e.g. "1000000ugnot"
  maxDeposit?: string;  // storage deposit cap
  gasWanted?: number;   // default DEFAULT_SESSION_GAS (3,000,000)
  gasFee?: string;      // default feeFor(gasWanted): chain minimum + 100%; counts against the session's spend limit
  memo?: string;
}

/**
 * Default gas limit for a session-signed call. Measured on a gno v1.8.1
 * chain (2026-12-12): a small realm call (tavernbank Order) used about
 * 1.66M to 1.99M gas, so the old 2M default left no room. Override per
 * call with `gasWanted` for heavier realms.
 */
export const DEFAULT_SESSION_GAS = 3_000_000;

/**
 * A dApp's handle on one session: it reads the session's permissions and
 * sequence from the chain, refuses out-of-scope messages before signing,
 * signs with the session key, and broadcasts.
 */
export class SessionClient {
  private state: SessionState | null = null;
  private chainId: string | null = null;

  constructor(
    private readonly provider: ChainProvider,
    readonly master: string,
    readonly key: SessionKey,
    private readonly defaults: { gasWanted: number; gasFee?: string } = { gasWanted: DEFAULT_SESSION_GAS },
  ) {}

  /** Connects to a node with gno-js-client's JSON-RPC provider. */
  static async connect(o: { rpcUrl: string; master: string; key: SessionKey; gasWanted?: number; gasFee?: string }): Promise<SessionClient> {
    const provider = (await GnoJSONRPCProvider.create(o.rpcUrl)) as unknown as ChainProvider;
    return new SessionClient(provider, o.master, o.key, { gasWanted: o.gasWanted ?? DEFAULT_SESSION_GAS, gasFee: o.gasFee });
  }

  /** Re-reads the session from the chain (permissions, sequence, expiry). */
  async refresh(): Promise<SessionState> {
    this.state = await fetchSessionAccount(this.provider, this.master, this.key.address);
    return this.state;
  }

  /** Calls a realm function as the session. */
  call(pkgPath: string, func: string, args: string[] = [], o: CallOptions = {}): Promise<{ hash: string; result: unknown }> {
    const msg: Msg = {
      "@type": "/vm.m_call", caller: this.master, send: o.send ?? "", max_deposit: o.maxDeposit ?? "",
      pkg_path: pkgPath, func, args,
    };
    return this.send([msg], o);
  }

  /**
   * Signs and broadcasts messages as the session (broadcast_tx_commit).
   * Errors: session expired, a message outside the session's permissions
   * (nothing is sent), or the chain refused the transaction.
   */
  async send(msgs: Msg[], o: CallOptions = {}): Promise<{ hash: string; result: unknown }> {
    const st = this.state ?? (await this.refresh());
    if (st.expiresAt && Date.now() / 1000 >= st.expiresAt) {
      throw new Error("session-kit: session expired; ask the user for a new grant");
    }
    for (const m of msgs) guard(st.allowPaths, m); // before any network call
    this.chainId ??= (await this.provider.getStatus()).node_info.network;
    const gasWanted = o.gasWanted ?? this.defaults.gasWanted;
    const doc: SignDoc = {
      chainId: this.chainId, accountNumber: st.accountNumber, sequence: st.sequence,
      gasWanted, gasFee: o.gasFee ?? this.defaults.gasFee ?? feeFor(gasWanted),
      msgs, memo: o.memo ?? "",
    };
    const sig = await guardedSign(this.key, st.allowPaths, doc);
    const txBase64 = encodeTx(buildSessionTx(doc, sig));
    try {
      const result = await this.provider.sendTransaction(txBase64, TransactionEndpoint.BROADCAST_TX_COMMIT);
      st.sequence += 1n;
      return { hash: txHash(result), result };
    } catch (e) {
      this.state = null; // sequence or permissions may have changed: re-read next time
      throw e;
    }
  }
}

function txHash(result: unknown): string {
  const r = result as { hash?: string } | undefined;
  return r?.hash ?? "";
}
