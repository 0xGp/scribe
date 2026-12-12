package session_test

import (
	"fmt"
	"log"
	"time"

	"github.com/0xGp/scribe/lib/session"
)

const user = "g1skl80cuz8zq3lul9pgz5pc35l2pfzgxgfpsqkx"

// A dApp asks for a narrow grant. The user signs the returned
// MsgCreateSession once with their wallet.
func ExampleBuildGrant() {
	key, err := session.NewKey()
	if err != nil {
		log.Fatal(err)
	}
	grant, err := session.BuildGrant(user, key, session.Policy{
		Realms:      []string{"gno.land/r/me/tavernbank"},
		SpendLimit:  "5000000ugnot", // network fees count against it
		SpendPeriod: 24 * time.Hour,
		TTL:         12 * time.Hour,
	}, time.Now())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(grant["@type"], grant["allow_paths"], grant["spend_limit"], grant["spend_period"])
	// Output: /auth.m_create_session [vm/exec:gno.land/r/me/tavernbank] 5000000ugnot 86400
}

// After the grant, every action is checked and signed by the session key:
// no wallet popup. Out-of-scope messages are refused before signing.
func ExampleKey_GuardedSign() {
	key, _ := session.NewKey()
	allow := []string{"vm/exec:gno.land/r/me/tavernbank"}
	order := map[string]any{"@type": "/vm.m_call", "caller": user, "send": "", "max_deposit": "",
		"pkg_path": "gno.land/r/me/tavernbank", "func": "Order", "args": []string{"ale", "450"}}
	doc := session.SignDoc{ChainID: "onyx-1", AccountNumber: 41, Sequence: 7,
		GasWanted: 2_000_000, GasFee: "1000000ugnot", Msgs: []map[string]any{order}}

	sig, err := key.GuardedSign(allow, doc)
	fmt.Println(err == nil, sig.SessionAddr == key.Address())

	doc.Msgs[0] = map[string]any{"@type": "/vm.m_call", "pkg_path": "gno.land/r/demo/defi/foo20", "func": "Transfer"}
	_, err = key.GuardedSign(allow, doc)
	fmt.Println(err)
	// Output:
	// true true
	// session: /vm.m_call on gno.land/r/demo/defi/foo20 is outside this session's permissions [vm/exec:gno.land/r/me/tavernbank]
}
