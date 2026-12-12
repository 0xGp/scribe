// Command sessionvector writes test/fixtures/session_vector.json: a fixed
// session key, grant, sign document, sign bytes and signature produced by the
// Go session package. The TypeScript kit's tests must reproduce it exactly.
package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"log"
	"os"
	"time"

	"github.com/0xGp/scribe/lib/session"
)

func main() {
	seed := bytes.Repeat([]byte{7}, 32)
	key, err := session.KeyFromSeed(seed)
	if err != nil {
		log.Fatal(err)
	}
	user := "g1skl80cuz8zq3lul9pgz5pc35l2pfzgxgfpsqkx"
	policy := session.Policy{Realms: []string{"gno.land/r/scribe/tavernbank"}, SpendLimit: "5000000ugnot", SpendPeriod: 24 * time.Hour, TTL: 12 * time.Hour}
	grant, err := session.BuildGrant(user, key, policy, time.Unix(1765500000, 0))
	if err != nil {
		log.Fatal(err)
	}
	doc := session.SignDoc{
		ChainID: "onyx-1", AccountNumber: 12, Sequence: 3, GasWanted: 2000000, GasFee: "1000000ugnot",
		Msgs: []map[string]any{{"@type": "/vm.m_call", "caller": user, "send": "", "max_deposit": "",
			"pkg_path": "gno.land/r/scribe/tavernbank", "func": "Order", "args": []string{"ale & <stout>", "450"}}},
		Memo: "tab",
	}
	bz, err := session.SignBytes(doc)
	if err != nil {
		log.Fatal(err)
	}
	sig, err := key.Sign(doc)
	if err != nil {
		log.Fatal(err)
	}
	out := map[string]any{
		"seed_hex": hex.EncodeToString(seed), "address": key.Address(), "pubkey": key.PubKeyJSON(),
		"creator": user, "now_unix": 1765500000, "grant": grant,
		"doc": map[string]any{"chain_id": doc.ChainID, "account_number": doc.AccountNumber, "sequence": doc.Sequence,
			"gas_wanted": doc.GasWanted, "gas_fee": doc.GasFee, "msgs": doc.Msgs, "memo": doc.Memo},
		"sign_bytes": string(bz), "signature": sig,
	}
	b, _ := json.MarshalIndent(out, "", "  ")
	if err := os.WriteFile("test/fixtures/session_vector.json", append(b, '\n'), 0o644); err != nil {
		log.Fatal(err)
	}
}
