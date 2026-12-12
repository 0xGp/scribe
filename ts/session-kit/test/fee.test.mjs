// feeFor must match lib/session/fee_test.go case for case.
import { test } from "node:test";
import assert from "node:assert/strict";
import { feeFor, DEFAULT_GAS_PRICE, DEFAULT_FEE_MARGIN } from "../dist/index.js";

test("same fees as Go", () => {
  assert.equal(feeFor(1_000_000, DEFAULT_GAS_PRICE, 0), "1000ugnot");
  assert.equal(feeFor(1_000_000), "2000ugnot");
  assert.equal(feeFor(2_000_000, DEFAULT_GAS_PRICE, DEFAULT_FEE_MARGIN), "4000ugnot");
  assert.equal(feeFor(1_500, DEFAULT_GAS_PRICE, 0), "2ugnot");
  assert.equal(feeFor(20_000_000, DEFAULT_GAS_PRICE, 25), "25000ugnot");
  assert.equal(feeFor(1_000_000, { gas: 100, amount: 3, denom: "ugnot" }, 0), "30000ugnot");
  assert.equal(feeFor(2_000_000n), "4000ugnot");
});

test("refuses bad input", () => {
  assert.throws(() => feeFor(0));
  assert.throws(() => feeFor(-1));
  assert.throws(() => feeFor(1000, { gas: 0, amount: 1, denom: "ugnot" }));
  assert.throws(() => feeFor(1000, { gas: 1000, amount: 1, denom: "" }));
  assert.throws(() => feeFor(1000, DEFAULT_GAS_PRICE, -1));
});
