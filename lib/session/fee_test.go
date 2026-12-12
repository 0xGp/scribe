package session

import "testing"

func TestFee(t *testing.T) {
	cases := []struct {
		gas    int64
		price  GasPrice
		margin int
		want   string
	}{
		{1_000_000, DefaultGasPrice, 0, "1000ugnot"}, // the chain's minimum
		{1_000_000, DefaultGasPrice, DefaultFeeMargin, "2000ugnot"},
		{2_000_000, DefaultGasPrice, DefaultFeeMargin, "4000ugnot"},
		{1_500, DefaultGasPrice, 0, "2ugnot"},           // rounds up, never under the minimum
		{20_000_000, DefaultGasPrice, 25, "25000ugnot"}, // the tavernbank deploy
		{1_000_000, GasPrice{Gas: 100, Amount: 3, Denom: "ugnot"}, 0, "30000ugnot"},
	}
	for _, c := range cases {
		got, err := Fee(c.gas, c.price, c.margin)
		if err != nil || got != c.want {
			t.Errorf("Fee(%d, %+v, %d) = %q, %v; want %q", c.gas, c.price, c.margin, got, err, c.want)
		}
	}
	// The old default paid 1 GNOT for 1M gas: 1000x the minimum.
	if got, _ := Fee(1_000_000, DefaultGasPrice, DefaultFeeMargin); got == "1000000ugnot" {
		t.Fatal("default fee must not be 1 GNOT")
	}
	for _, bad := range []struct {
		gas   int64
		price GasPrice
	}{
		{0, DefaultGasPrice},
		{-1, DefaultGasPrice},
		{1000, GasPrice{Gas: 0, Amount: 1, Denom: "ugnot"}},
		{1000, GasPrice{Gas: 1000, Amount: 1}},
	} {
		if _, err := Fee(bad.gas, bad.price, 0); err == nil {
			t.Errorf("Fee(%d, %+v) must fail", bad.gas, bad.price)
		}
	}
	if _, err := Fee(1000, DefaultGasPrice, -1); err == nil {
		t.Error("negative margin must fail")
	}
}

// The node's answer to the auth/gasprice query (Onyx, 2026-12-12).
func TestParseGasPrice(t *testing.T) {
	p, err := ParseGasPrice([]byte(`{"gas":"1000","price":"1ugnot"}`))
	if err != nil || p != DefaultGasPrice {
		t.Fatalf("got %+v, %v", p, err)
	}
	for _, bad := range []string{`{}`, `{"gas":"0","price":"1ugnot"}`, `{"gas":"1000","price":"ugnot"}`, `not json`} {
		if _, err := ParseGasPrice([]byte(bad)); err == nil {
			t.Errorf("ParseGasPrice(%s) must fail", bad)
		}
	}
}
