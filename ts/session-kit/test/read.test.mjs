// read and inspect against a fake node; the qfuncs answer is the real one
// from Onyx (test/fixtures/qfuncs_wugnot_onyx.json).
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { read, inspect, resolveRpc, isRealmType, shortLog } from "../dist/index.js";

const WUGNOT = "gno.land/r/gnoland/wugnot";
const qfuncs = readFileSync(new URL("../../../test/fixtures/qfuncs_wugnot_onyx.json", import.meta.url), "utf8");
const b64 = (s) => Buffer.from(s, "utf8").toString("base64");
const ok = (id, data) => ({ jsonrpc: "2.0", id, result: { response: { ResponseBase: { Error: null, Data: b64(data), Log: "" } } } });
const refused = (id, log) => ({ jsonrpc: "2.0", id, result: { response: { ResponseBase: { Error: { "@type": "/vm.InvalidPkgPathError" }, Data: null, Log: log } } } });
const json = (body, status = 200) => new Response(JSON.stringify(body), { status, headers: { "content-type": "application/json" } });

function fakeNode(handler) {
  const calls = [];
  const f = async (url, init) => { const body = JSON.parse(init.body); calls.push({ url, body }); return handler(body, calls.length); };
  return { f, calls };
}

test("read: one batch, values and errors in order", async () => {
  const node = fakeNode((body) => json([
    refused("1", "--= Error =--\nMsg Traces:\n    0  /gnoroot/x.go:103 - VM panic: name Nope not declared:\n"),
    ok("0", "(2866652509 int64)\n"),
  ]));
  const res = await read(WUGNOT, ["TotalSupply()", "Nope()"], { fetch: node.f });
  assert.equal(node.calls.length, 1, "one HTTP request");
  assert.equal(node.calls[0].url, "https://rpc.latest.testnets.gno.land:443");
  assert.equal(Buffer.from(node.calls[0].body[0].params.data, "base64").toString(), `${WUGNOT}.TotalSupply()`);
  assert.deepEqual(res, [
    { expr: "TotalSupply()", value: "(2866652509 int64)" },
    { expr: "Nope()", error: "VM panic: name Nope not declared" },
  ]);
});

test("read: unicode arguments survive base64", async () => {
  const node = fakeNode((body) => json([ok("0", '("ok" string)')]));
  await read("gno.land/r/x", ['Hello("Gnome 🍺 tavern")'], { fetch: node.f });
  assert.equal(Buffer.from(node.calls[0].body[0].params.data, "base64").toString(), 'gno.land/r/x.Hello("Gnome 🍺 tavern")');
});

test("inspect: same calls and queries as Go on the live wugnot answer", async () => {
  const node = fakeNode((body) => json(ok("scribe", qfuncs)));
  const r = await inspect(WUGNOT, { fetch: node.f, net: "mainnet" });
  assert.equal(node.calls[0].url, "https://rpc.gno.land:443");
  assert.deepEqual(r.calls.map((f) => f.name), ["Approve", "Deposit", "Transfer", "TransferFrom", "Withdraw"]);
  assert.deepEqual(r.queries.map((f) => f.name), ["Allowance", "BalanceOf", "Render", "TotalSupply"]);
  const t = r.calls.find((f) => f.name === "Transfer");
  assert.deepEqual(t.params, [{ name: "to", type: "string" }, { name: "amount", type: "int64" }], "cur realm is dropped");
});

test("inspect: a missing realm is one readable error", async () => {
  const node = fakeNode(() => json(refused("scribe", "--= Error =--\nData: vm.InvalidPkgPathError{}\nMsg Traces:\n    0  /gnoroot/errors.go:89 - package not found: gno.land/r/missing\nStack Trace:\n    0  /x.go:1\n")));
  await assert.rejects(inspect("gno.land/r/missing", { fetch: node.f }), /package not found: gno.land\/r\/missing$/);
});

test("gateway errors: retried once, then reported clearly", async () => {
  const flaky = fakeNode((body, n) => (n === 1 ? new Response("<html>502</html>", { status: 502, headers: { "content-type": "text/html" } }) : json([ok("0", "(1 int)")])));
  assert.deepEqual(await read("gno.land/r/x", ["One()"], { fetch: flaky.f }), [{ expr: "One()", value: "(1 int)" }]);
  assert.equal(flaky.calls.length, 2);
  const down = fakeNode(() => new Response("<html>502</html>", { status: 502, headers: { "content-type": "text/html" } }));
  await assert.rejects(read("gno.land/r/x", ["One()"], { fetch: down.f }), /HTTP 502; it may be down/);
  assert.equal(down.calls.length, 2);
});

test("resolveRpc, isRealmType, shortLog", () => {
  assert.equal(resolveRpc(), "https://rpc.latest.testnets.gno.land:443");
  assert.equal(resolveRpc("local"), "http://127.0.0.1:26657");
  assert.equal(resolveRpc("http://my-node:26657"), "http://my-node:26657");
  assert.throws(() => resolveRpc("moon"), /unknown network/);
  assert.ok(isRealmType("interface {.seal func(); Previous func() .uverse.realm}"));
  assert.ok(!isRealmType("interface {Previous func() .uverse.realm}"));
  assert.equal(shortLog(""), "(no log)");
});
