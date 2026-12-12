package session

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/0xGp/scribe/lib/clearsign"
)

const user = "g1skl80cuz8zq3lul9pgz5pc35l2pfzgxgfpsqkx" // real address from the foo20 realm source

func testKey(t *testing.T) *Key {
	t.Helper()
	k, err := KeyFromSeed(bytes.Repeat([]byte{7}, 32))
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestBech32RoundTripOnRealAddress(t *testing.T) {
	if err := ValidAddress(user); err != nil {
		t.Fatal(err)
	}
	_, data, _ := decodeBech32(user)
	again, _ := encodeBech32("g", data)
	if again != user {
		t.Fatalf("round trip: %s", again)
	}
	bad := user[:len(user)-1] + "q"
	if ValidAddress(bad) == nil {
		t.Fatal("bad checksum accepted")
	}
}

func TestKeyAddress(t *testing.T) {
	k := testKey(t)
	if err := ValidAddress(k.Address()); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(k.Address(), "g1") || len(k.Address()) != 40 {
		t.Fatalf("address: %s", k.Address())
	}
}

func TestGrantIsScopedAndPreviewSafe(t *testing.T) {
	now := time.Unix(1_765_500_000, 0)
	p := Policy{Realms: []string{"gno.land/r/scribe/tavernbank"}, SpendLimit: "2000000ugnot", SpendPeriod: 24 * time.Hour, TTL: 12 * time.Hour}
	msg, err := BuildGrant(user, testKey(t), p, now)
	if err != nil {
		t.Fatal(err)
	}
	if msg["expires_at"] != "1765543200" || msg["spend_period"] != "86400" {
		t.Fatalf("grant: %v", msg)
	}
	// The grant goes through the same clear-signing preview users see.
	tx, _ := json.Marshal(map[string]any{"msg": []any{msg}})
	prev, err := clearsign.Decode(tx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if prev.MaxLevel() == clearsign.Danger {
		t.Fatalf("a scoped grant must not be danger: %+v", prev.Actions[0].Warnings)
	}
	if !strings.Contains(prev.Text(), "up to 2 GNOT every 1 day") {
		t.Fatalf("preview:\n%s", prev.Text())
	}
}

func TestPolicyRefusals(t *testing.T) {
	k := testKey(t)
	now := time.Now()
	cases := map[string]Policy{
		"nothing allowed": {},
		"bad realm":       {Realms: []string{"gno.land/p/demo/avl"}},
		"bad limit":       {Realms: []string{"gno.land/r/x/y"}, SpendLimit: "2 GNOT"},
		"too long":        {Realms: []string{"gno.land/r/x/y"}, TTL: MaxDuration + time.Hour},
		"too many": {Realms: []string{"gno.land/r/a/a", "gno.land/r/a/b", "gno.land/r/a/c", "gno.land/r/a/d",
			"gno.land/r/a/e", "gno.land/r/a/f", "gno.land/r/a/g", "gno.land/r/a/h", "gno.land/r/a/i"}},
	}
	for name, p := range cases {
		if _, err := BuildGrant(user, k, p, now); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
	if _, err := BuildGrant("g1notanaddress", k, Policy{Realms: []string{"gno.land/r/x/y"}}, now); err == nil {
		t.Error("bad creator accepted")
	}
}

func TestGuard(t *testing.T) {
	paths := []string{"vm/exec:gno.land/r/scribe/tavernbank"}
	call := func(pkg string) map[string]any {
		return map[string]any{"@type": "/vm.m_call", "pkg_path": pkg, "func": "Order"}
	}
	if err := Guard(paths, call("gno.land/r/scribe/tavernbank")); err != nil {
		t.Fatal(err)
	}
	if err := Guard(paths, call("gno.land/r/scribe/tavernbank/sub")); err != nil {
		t.Fatal("sub-realm should match:", err)
	}
	if Guard(paths, call("gno.land/r/scribe/tavernbankevil")) == nil {
		t.Fatal("prefix attack must be refused")
	}
	if Guard(paths, map[string]any{"@type": "/bank.MsgSend"}) == nil {
		t.Fatal("bank send not granted")
	}
	if Guard([]string{"*"}, map[string]any{"@type": "/auth.m_create_session"}) == nil {
		t.Fatal("auth messages are always denied")
	}
	if Guard([]string{"*"}, map[string]any{"@type": "/vm.m_addpkg"}) == nil {
		t.Fatal("add_package is always denied")
	}
}

func TestSignBytesAndSignature(t *testing.T) {
	k := testKey(t)
	doc := SignDoc{
		ChainID: "onyx-1", AccountNumber: 12, Sequence: 3, GasWanted: 2_000_000, GasFee: "1000000ugnot",
		Msgs: []map[string]any{{"@type": "/vm.m_call", "caller": user, "send": "", "max_deposit": "",
			"pkg_path": "gno.land/r/scribe/tavernbank", "func": "Faucet", "args": []string{}}},
		Memo: "a<b",
	}
	bz, err := SignBytes(doc)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"account_number":"12","chain_id":"onyx-1","fee":{"amount":[{"amount":"1000000","denom":"ugnot"}],"gas":"2000000"},"memo":"a` + "\\u003c" + `b","msgs":[{"@type":"/vm.m_call","caller":"` + user + `","func":"Faucet","max_deposit":"","pkg_path":"gno.land/r/scribe/tavernbank","send":""}],"sequence":"3"}`
	if string(bz) != want {
		t.Fatalf("sign bytes:\n got %s\nwant %s", bz, want)
	}
	sig, err := k.GuardedSign([]string{"vm/exec:gno.land/r/scribe/tavernbank"}, doc)
	if err != nil {
		t.Fatal(err)
	}
	if sig.SessionAddr != k.Address() || !Verify(k.PubKey(), doc, sig) {
		t.Fatal("signature does not verify")
	}
	doc.Sequence = 4
	if Verify(k.PubKey(), doc, sig) {
		t.Fatal("signature must not cover a different sequence")
	}
	if _, err := k.GuardedSign([]string{"vm/exec:gno.land/r/other/x"}, doc); err == nil {
		t.Fatal("guard must refuse out-of-scope call")
	}
}

func TestParseAccount(t *testing.T) {
	st, err := ParseAccount([]byte(`{"BaseAccount":{"address":"g1x","account_number":"57","sequence":"9"},"allow_paths":["vm/exec:gno.land/r/a/b"]}`))
	if err != nil || st.AccountNumber != 57 || st.Sequence != 9 || len(st.AllowPaths) != 1 {
		t.Fatalf("%+v %v", st, err)
	}
	if _, err := ParseAccount([]byte(`{"x":1}`)); err == nil {
		t.Fatal("missing fields must fail")
	}
}
