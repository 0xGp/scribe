// Network fees, the same rule as lib/session/fee.go.
//
// A Gno chain refuses a transaction whose gas_fee is below
// gas_wanted × price / gas ("insufficient fees"). Fees paid by a session
// count against its spend limit, so pay the minimum plus a small margin,
// not a flat 1 GNOT.

/** Minimum fee: `amount` of `denom` per `gas` units of gas. */
export interface GasPrice { gas: number; amount: number; denom: string }

/** Onyx's price (auth/gasprice, 2026-12-12): 1 ugnot per 1,000 gas. */
export const DEFAULT_GAS_PRICE: GasPrice = { gas: 1000, amount: 1, denom: "ugnot" };

/** Percent added on top of the minimum, in case the block gas price rises. */
export const DEFAULT_FEE_MARGIN = 100;

/**
 * The gas_fee to pay for `gasWanted`, rounded up so it is never below the
 * chain's minimum, e.g. feeFor(2_000_000) === "4000ugnot".
 */
export function feeFor(gasWanted: number | bigint, price: GasPrice = DEFAULT_GAS_PRICE, marginPercent = DEFAULT_FEE_MARGIN): string {
  const gas = BigInt(gasWanted);
  if (gas <= 0n) throw new Error(`session-kit: gas wanted must be positive, got ${gasWanted}`);
  if (!(price.gas > 0) || !(price.amount >= 0) || !price.denom || !Number.isInteger(price.gas) || !Number.isInteger(price.amount)) {
    throw new Error(`session-kit: invalid gas price ${JSON.stringify(price)}`);
  }
  if (!(marginPercent >= 0) || !Number.isInteger(marginPercent)) throw new Error(`session-kit: fee margin must be a non-negative integer, got ${marginPercent}`);
  const min = ceilDiv(gas * BigInt(price.amount), BigInt(price.gas));
  return `${ceilDiv(min * BigInt(100 + marginPercent), 100n)}${price.denom}`;
}

function ceilDiv(a: bigint, b: bigint): bigint { return (a + b - 1n) / b; }
