package session

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
)

// GasPrice is the chain's minimum fee: Amount of Denom per Gas units of gas.
// A transaction whose gas_fee is below gas_wanted × Amount / Gas is refused
// with "insufficient fees".
type GasPrice struct {
	Gas    int64
	Amount int64
	Denom  string
}

// DefaultGasPrice is Onyx's price (auth/gasprice, 2026-12-12): 1 ugnot per
// 1,000 gas. Read the live one with ParseGasPrice when a node is at hand.
var DefaultGasPrice = GasPrice{Gas: 1000, Amount: 1, Denom: "ugnot"}

// DefaultFeeMargin is the percent added on top of the minimum fee, so a
// transaction still goes through if the block gas price rises a little.
// Network fees count against a session's spend limit, so keep it modest.
const DefaultFeeMargin = 100

// Fee returns the gas_fee to pay for gasWanted at price p plus marginPercent,
// rounded up so it is never below the chain's minimum, e.g. "2000ugnot".
//
// Errors: gasWanted or p.Gas not positive, p.Amount negative, no denom, or a
// negative margin.
func Fee(gasWanted int64, p GasPrice, marginPercent int) (string, error) {
	switch {
	case gasWanted <= 0:
		return "", fmt.Errorf("session: gas wanted must be positive, got %d", gasWanted)
	case p.Gas <= 0 || p.Amount < 0 || p.Denom == "":
		return "", fmt.Errorf("session: invalid gas price %+v", p)
	case marginPercent < 0:
		return "", fmt.Errorf("session: fee margin must not be negative, got %d", marginPercent)
	}
	min := ceilDiv(gasWanted*p.Amount, p.Gas)
	fee := ceilDiv(min*int64(100+marginPercent), 100)
	return strconv.FormatInt(fee, 10) + p.Denom, nil
}

var priceCoin = regexp.MustCompile(`^([0-9]+)([a-z][a-z0-9/]*)$`)

// ParseGasPrice reads the node's answer to the auth/gasprice query,
// e.g. {"gas":"1000","price":"1ugnot"}.
//
// Errors: not that JSON, gas not positive, or price not one coin.
func ParseGasPrice(raw []byte) (GasPrice, error) {
	var v struct {
		Gas   json.Number `json:"gas"`
		Price string      `json:"price"`
	}
	if err := json.Unmarshal(raw, &v); err != nil {
		return GasPrice{}, fmt.Errorf("session: parse gas price: %w", err)
	}
	gas, err := v.Gas.Int64()
	if err != nil {
		if gas, err = strconv.ParseInt(v.Gas.String(), 10, 64); err != nil {
			return GasPrice{}, fmt.Errorf("session: gas price has no gas amount: %s", raw)
		}
	}
	m := priceCoin.FindStringSubmatch(v.Price)
	if gas <= 0 || m == nil {
		return GasPrice{}, fmt.Errorf("session: gas price %s is not like {\"gas\":\"1000\",\"price\":\"1ugnot\"}", raw)
	}
	amount, err := strconv.ParseInt(m[1], 10, 64)
	if err != nil {
		return GasPrice{}, fmt.Errorf("session: gas price amount: %w", err)
	}
	return GasPrice{Gas: gas, Amount: amount, Denom: m[2]}, nil
}

func ceilDiv(a, b int64) int64 { return (a + b - 1) / b }
