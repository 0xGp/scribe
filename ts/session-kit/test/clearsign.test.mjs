// The TypeScript decoder must show the same words as the Go one: every case
// in clearsign_vector.json was produced by lib/clearsign
// (go run ./scripts/clearsignvector).
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { decode, previewText, maxLevel, registryOf, formatUnits, formatCoins, coinsEmpty } from "../dist/index.js";

const vector = JSON.parse(readFileSync(new URL("../../../test/fixtures/clearsign_vector.json", import.meta.url), "utf8"));
const reg = vector.registry;

for (const c of vector.cases) {
  test(`same as Go: ${c.name}`, () => {
    if (c.error) {
      // Go and JS parsers word a syntax error differently; the rest is identical.
      const ok = (e) => (c.name === "error_not_json" ? e.message.startsWith("clearsign: not JSON: ") : e.message === c.error);
      assert.throws(() => decode(c.input, reg), ok);
      return;
    }
    const p = decode(c.input, reg);
    assert.deepEqual(JSON.parse(JSON.stringify(p)), c.preview);
    assert.equal(previewText(p), c.text);
    assert.equal(maxLevel(p), c.max_level ?? "");
  });
}

test("same as Go: formatUnits", () => {
  for (const u of vector.units) assert.equal(formatUnits(u.raw, u.decimals), u.out, JSON.stringify(u));
});

test("same as Go: formatCoins and coinsEmpty", () => {
  for (const c of vector.coins) {
    assert.equal(formatCoins(c.in), c.out, c.in);
    assert.equal(coinsEmpty(c.in), c.empty, c.in);
  }
});

test("decode takes parsed values and Adena-style messages", () => {
  const foo = reg["gno.land/r/demo/defi/foo20"];
  const msg = { type: "/vm.m_call", value: { caller: "g1me", pkg_path: foo.pkg_path, func: "Approve", args: ["g1spender", "9223372036854775807"] } };
  const p = decode([msg], registryOf(foo));
  assert.equal(p.actions[0].title, "Allow g1spender to spend unlimited FOO from your wallet");
  assert.equal(maxLevel(p), "danger");
  assert.ok(previewText(p).includes("[!!] Unlimited approval"));
});

test("no registry: arguments shown raw with a warning, nothing hidden", () => {
  const p = decode('{"@type":"/vm.m_call","pkg_path":"gno.land/r/x","func":"Do","args":["1","<b>"]}');
  assert.deepEqual(p.actions[0].fields.map((f) => f.value), ["gno.land/r/x", "Do", "1", "<b>"]);
  assert.equal(maxLevel(p), "warn");
});

test("registryOf refuses a descriptor without pkg_path", () => {
  assert.throws(() => registryOf({ name: "x" }), /pkg_path/);
});
