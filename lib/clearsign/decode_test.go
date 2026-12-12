package clearsign

import (
	"os"
	"strings"
	"testing"
)

func load(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("../../test/fixtures/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func registry(t *testing.T) Registry {
	t.Helper()
	reg, err := LoadRegistry("../../registry")
	if err != nil {
		t.Fatal(err)
	}
	return reg
}

func TestTransferWithDescriptor(t *testing.T) {
	p, err := Decode(load(t, "tx_transfer.json"), registry(t))
	if err != nil {
		t.Fatal(err)
	}
	a := p.Actions[0]
	if a.Title != "Send 1,000 FOO to g1us8428u2a5satrlxzagqqa5m6vmuze025anjlj" {
		t.Fatalf("title: %q", a.Title)
	}
	if !a.Verified || p.Fee != "1 GNOT" || p.Memo != "rent" {
		t.Fatalf("preview: %+v", p)
	}
	if p.MaxLevel() != "" {
		t.Fatalf("plain transfer should carry no warning, got %v", a.Warnings)
	}
}

func TestUnlimitedApproval(t *testing.T) {
	p, _ := Decode(load(t, "tx_approve_unlimited.json"), registry(t))
	if p.MaxLevel() != Danger {
		t.Fatal("unlimited approval must be danger")
	}
	if !strings.Contains(p.Actions[0].Title, "unlimited FOO") {
		t.Fatalf("title: %q", p.Actions[0].Title)
	}
}

func TestUnknownRealmIsRawAndWarns(t *testing.T) {
	p, _ := Decode(load(t, "tx_unknown_realm.json"), registry(t))
	a := p.Actions[0]
	if a.Verified || a.Title != "Call Claim on gno.land/r/someone/airdrop" {
		t.Fatalf("action: %+v", a)
	}
	text := p.Text()
	for _, want := range []string{"No description", "You send 5 GNOT"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in\n%s", want, text)
		}
	}
}

func TestSignDocSend(t *testing.T) {
	p, err := Decode(load(t, "signdoc_send.json"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if p.ChainID != "onyx-1" || p.Fee != "1 GNOT" || !strings.HasPrefix(p.Actions[0].Title, "Send 2.5 GNOT to ") {
		t.Fatalf("preview: %+v", p)
	}
}

func TestSessions(t *testing.T) {
	wild, _ := Decode(load(t, "tx_session_wildcard.json"), nil)
	if wild.MaxLevel() != Danger {
		t.Fatal("wildcard session must be danger")
	}
	scoped, _ := Decode(load(t, "tx_session_scoped.json"), nil)
	if scoped.MaxLevel() == Danger {
		t.Fatalf("scoped session should not be danger: %+v", scoped.Actions[0].Warnings)
	}
	text := scoped.Text()
	for _, want := range []string{"calls to gno.land/r/scribe/tavernbank (and realms under it)", "up to 2 GNOT every 1 day", "2026-12-17", "fees paid by the session count"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in\n%s", want, text)
		}
	}
}

func TestRunIsDanger(t *testing.T) {
	p, _ := Decode(load(t, "tx_run.json"), nil)
	if p.MaxLevel() != Danger || !strings.Contains(p.Text(), "up to 50 GNOT") {
		t.Fatalf("run preview:\n%s", p.Text())
	}
}

func TestBadInput(t *testing.T) {
	for _, in := range []string{"not json", `{"foo":1}`, `{"msg":[]}`, `42`} {
		if _, err := Decode([]byte(in), nil); err == nil {
			t.Errorf("%q should fail", in)
		}
	}
}

func TestFormatCoins(t *testing.T) {
	cases := map[string]string{
		"":                   "nothing",
		"1000000ugnot":       "1 GNOT",
		"1500000ugnot,3foo":  "1.5 GNOT, 3 foo",
		"1ugnot":             "0.000001 GNOT",
		"1234567000000ugnot": "1,234,567 GNOT",
	}
	for in, want := range cases {
		if got := FormatCoins(in); got != want {
			t.Errorf("FormatCoins(%q) = %q, want %q", in, got, want)
		}
	}
}

// Adena's DoContract takes {"type", "value"} messages; they decode like amino.
func TestDecodeWalletStyleMessages(t *testing.T) {
	amino := `{"@type":"/bank.MsgSend","from_address":"g1a","to_address":"g1b","amount":"1500000ugnot"}`
	wallet := `{"type":"/bank.MsgSend","value":{"from_address":"g1a","to_address":"g1b","amount":"1500000ugnot"}}`
	want, err := Decode([]byte(amino), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, in := range []string{wallet, "[" + wallet + "]", `{"messages":null,"msg":[` + wallet + `]}`} {
		got, err := Decode([]byte(in), nil)
		if err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		if got.Actions[0].Title != want.Actions[0].Title || got.Actions[0].Title != "Send 1.5 GNOT to g1b" {
			t.Fatalf("%s: got %q", in, got.Actions[0].Title)
		}
	}
}
