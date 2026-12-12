// Chain I/O. SCAFFOLD: to be built on Monday-Tuesday (docs/workflow/hackathon-plan.md).

import type { SessionSignature, SignDoc } from "./session.js";

/**
 * Reads the session account's account number, sequence and allow_paths:
 * ABCI query auth/accounts/{master}/session/{sessionAddr}.
 *
 * TODO: implement with fetch + JSON-RPC abci_query, parse like
 * lib/session/account.go (ParseAccount).
 */
export async function fetchSessionAccount(
  _rpcUrl: string, _master: string, _sessionAddr: string,
): Promise<{ accountNumber: bigint; sequence: bigint; allowPaths: string[] }> {
  throw new Error("session-kit: fetchSessionAccount not implemented yet");
}

/**
 * Encodes the transaction (amino binary) with the session signature and
 * broadcasts it.
 *
 * TODO: build the std.Tx with @gnolang/tm2-js-client's encoders (the only
 * part that needs a dependency), set signature.session_addr, then
 * broadcast_tx_commit. Check whether tm2-js-client's Signature type carries
 * session_addr; if not, contribute it upstream.
 */
export async function broadcastSessionTx(_rpcUrl: string, _doc: SignDoc, _sig: SessionSignature): Promise<string> {
  throw new Error("session-kit: broadcastSessionTx not implemented yet");
}
