// SessionClient against a fake node: what gets signed, encoded and sent.
import { test } from "node:test";
import assert from "node:assert/strict";
import { Tx } from "@gnolang/tm2-js-client";
import { MsgCall } from "@gnolang/gno-js-client";
import { SessionKey, signBytes } from "../dist/index.js";
import { SessionClient, buildSessionTx, msgToAny } from "../dist/chain.js";

const MASTER = "g1skl80cuz8zq3lul9pgz5pc35l2pfzgxgfpsqkx";
const REALM = "gno.land/r/scribe/tavernbank";
const seed = new Uint8Array(32).fill(7);

function fakeNode({ allow = [`vm/exec:${REALM}`], expiresAt = 0, fail = false } = {}) {
  const node = {
    sent: [], sessionReads: 0,
    async getStatus() { return { node_info: { network: "onyx-1" } }; },
    async getSession(master, addr) {
      node.sessionReads++;
      assert.equal(master, MASTER);
      return { account_number: "41", sequence: "7", allow_paths: allow, expires_at: expiresAt, address: addr };
    },
    async sendTransaction(b64, endpoint) {
      assert.equal(endpoint, "broadcast_tx_commit");
      if (fail) throw new Error("unauthorized error");
      node.sent.push(b64);
      return { hash: "HASH" + node.sent.length };
    },
  };
  return node;
}

function decode(b64) {
  return Tx.decode(Uint8Array.from(atob(b64), (c) => c.charCodeAt(0)));
}

async function verify(key, tx, doc) {
  const pub = await crypto.subtle.importKey("raw", key.pubKey, { name: "Ed25519" }, false, ["verify"]);
  return crypto.subtle.verify({ name: "Ed25519" }, pub, tx.signatures[0].signature, signBytes(doc));
}

test("call: guarded, session-signed, decodable by tm2-js-client, sequence advances", async () => {
  const key = await SessionKey.fromSeed(seed);
  const node = fakeNode();
  const client = new SessionClient(node, MASTER, key);

  const r1 = await client.call(REALM, "Order", ["ale", "450"]);
  const r2 = await client.call(REALM, "Order", ["stout", "500"]);
  assert.deepEqual([r1.hash, r2.hash], ["HASH1", "HASH2"]);
  assert.equal(node.sessionReads, 1, "session read once, then sequence tracked locally");

  const tx = decode(node.sent[1]);
  assert.equal(tx.signatures[0].session_addr, key.address);
  assert.equal(tx.signatures[0].pub_key.type_url, "/tm.PubKeyEd25519");
  assert.deepEqual(MsgCall.decode(tx.messages[0].value).args, ["stout", "500"]);
  assert.equal(tx.fee.gas_fee, "6000ugnot", "default fee: chain minimum for 3M gas + 100%, not 1 GNOT");

  const doc = { chainId: "onyx-1", accountNumber: 41n, sequence: 8n, gasWanted: 3000000, gasFee: "6000ugnot",
    msgs: [{ "@type": "/vm.m_call", caller: MASTER, send: "", max_deposit: "", pkg_path: REALM, func: "Order", args: ["stout", "500"] }], memo: "" };
  assert.ok(await verify(key, tx, doc), "second tx is signed over sequence 8");
});

test("explicit fee and gas override the default", async () => {
  const node = fakeNode();
  const client = new SessionClient(node, MASTER, await SessionKey.fromSeed(seed));
  await client.call(REALM, "Order", ["ale", "450"], { gasWanted: 500_000 });
  await client.call(REALM, "Order", ["ale", "450"], { gasFee: "9ugnot" });
  assert.equal(decode(node.sent[0]).fee.gas_fee, "1000ugnot", "fee follows gasWanted");
  assert.equal(decode(node.sent[1]).fee.gas_fee, "9ugnot");
});

test("out-of-scope call never reaches the node", async () => {
  const node = fakeNode();
  const client = new SessionClient(node, MASTER, await SessionKey.fromSeed(seed));
  await assert.rejects(client.call("gno.land/r/demo/defi/foo20", "Transfer", [MASTER, "1"]), /outside this session/);
  assert.equal(node.sent.length, 0);
});

test("expired session is refused before signing", async () => {
  const node = fakeNode({ expiresAt: 1000 });
  const client = new SessionClient(node, MASTER, await SessionKey.fromSeed(seed));
  await assert.rejects(client.call(REALM, "Order", ["ale", "450"]), /expired/);
  assert.equal(node.sent.length, 0);
});

test("a refused broadcast makes the client re-read the session", async () => {
  const node = fakeNode({ fail: true });
  const client = new SessionClient(node, MASTER, await SessionKey.fromSeed(seed));
  await assert.rejects(client.call(REALM, "Order", ["ale", "450"]), /unauthorized/);
  await assert.rejects(client.call(REALM, "Order", ["ale", "450"]), /unauthorized/);
  assert.equal(node.sessionReads, 2);
});

test("msgToAny refuses messages a session can't send", () => {
  assert.throws(() => msgToAny({ "@type": "/auth.m_create_session" }), /not supported/);
});

test("buildSessionTx keeps memo and fee", async () => {
  const key = await SessionKey.fromSeed(seed);
  const doc = { chainId: "x", accountNumber: 1, sequence: 0, gasWanted: 5, gasFee: "2ugnot", memo: "tab",
    msgs: [{ "@type": "/bank.MsgSend", from_address: MASTER, to_address: MASTER, amount: "1ugnot" }] };
  const tx = buildSessionTx(doc, { pub_key: key.pubKeyJSON(), signature: btoa("x".repeat(64)), session_addr: key.address });
  assert.equal(tx.memo, "tab");
  assert.equal(tx.fee.gas_wanted, 5n);
});
