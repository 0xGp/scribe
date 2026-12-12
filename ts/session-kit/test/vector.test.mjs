// Cross-language check: the TS kit must reproduce, byte for byte, what the
// Go session package wrote to test/fixtures/session_vector.json.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { SessionKey, buildGrant, signBytes, guardedSign, guard, isAddress } from "../dist/index.js";

const v = JSON.parse(await readFile(new URL("../../../test/fixtures/session_vector.json", import.meta.url)));
const seed = Uint8Array.from(v.seed_hex.match(/../g), (h) => parseInt(h, 16));
const doc = {
  chainId: v.doc.chain_id, accountNumber: v.doc.account_number, sequence: v.doc.sequence,
  gasWanted: v.doc.gas_wanted, gasFee: v.doc.gas_fee, msgs: v.doc.msgs, memo: v.doc.memo,
};
const policy = { realms: ["gno.land/r/scribe/tavernbank"], spendLimit: "5000000ugnot", spendPeriodS: 86400, ttlS: 43200 };

test("same address and public key as Go", async () => {
  const key = await SessionKey.fromSeed(seed);
  assert.equal(key.address, v.address);
  assert.deepEqual(key.pubKeyJSON(), v.pubkey);
  assert.ok(isAddress(v.creator));
  assert.ok(!isAddress(v.creator.slice(0, -1) + "q"));
});

test("same grant as Go", async () => {
  const key = await SessionKey.fromSeed(seed);
  assert.deepEqual(buildGrant(v.creator, key, policy, v.now_unix), v.grant);
});

test("same sign bytes and signature as Go", async () => {
  const key = await SessionKey.fromSeed(seed);
  assert.equal(new TextDecoder().decode(signBytes(doc)), v.sign_bytes);
  const sig = await guardedSign(key, ["vm/exec:gno.land/r/scribe/tavernbank"], doc);
  assert.deepEqual(sig, v.signature);
});

test("guard refuses what the chain refuses", () => {
  const paths = ["vm/exec:gno.land/r/scribe/tavernbank"];
  assert.throws(() => guard(paths, { "@type": "/vm.m_call", pkg_path: "gno.land/r/scribe/tavernbankevil" }));
  assert.throws(() => guard(["*"], { "@type": "/auth.m_create_session" }));
  assert.doesNotThrow(() => guard(paths, { "@type": "/vm.m_call", pkg_path: "gno.land/r/scribe/tavernbank/sub" }));
});
