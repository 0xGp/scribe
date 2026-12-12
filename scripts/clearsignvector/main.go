// Command clearsignvector writes test/fixtures/clearsign_vector.json: the Go
// decoder's preview, text and warning level for every transaction fixture
// and a set of edge cases. The TypeScript decoder's tests must reproduce it
// exactly, so a dApp and a Go wallet show the same words for the same tx.
//
// Run from the repo root: go run ./scripts/clearsignvector
package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/0xGp/scribe/lib/clearsign"
	builtin "github.com/0xGp/scribe/registry"
)

// testDescriptor covers every format, risk and the unverified note.
const testDescriptor = `{
  "pkg_path": "gno.land/r/test/formats",
  "name": "Format test",
  "verified": false,
  "addresses": {"g1treasury": "Treasury"},
  "functions": {
    "Configure": {
      "intent": "Set {who} paused={paused} until {until}, cap {cap}, note {note}",
      "risk": "admin",
      "params": [
        {"name": "who", "label": "Who", "format": "address"},
        {"name": "paused", "label": "Paused", "format": "bool"},
        {"name": "until", "label": "Until", "format": "timestamp"},
        {"name": "cap", "label": "Cap", "format": "amount", "decimals": 6},
        {"name": "note", "label": "Note"}
      ]
    },
    "Burn": {"intent": "Burn {amount}", "risk": "irreversible",
      "params": [{"name": "amount", "label": "Amount", "format": "amount", "decimals": 2, "symbol": "TST"}]},
    "Approve": {"intent": "Approve {a} and {amount}", "risk": "approval",
      "params": [{"name": "a", "label": "Spender", "format": "address"},
                 {"name": "amount", "label": "Allowance", "format": "amount", "symbol": "TST"}]}
  }
}`

type namedInput struct{ name, input string }

// edgeCases exercise branches the fixtures do not.
var edgeCases = []namedInput{
	{"edge_formats_unverified", `{"msg":[{"@type":"/vm.m_call","caller":"g1me","send":"2500000ugnot","max_deposit":"100ugnot","pkg_path":"gno.land/r/test/formats","func":"Configure","args":["g1treasury","true","1797465600","1234567","hi <b>"]}],"fee":{"gas_wanted":"2000000","gas_fee":"4000ugnot"},"memo":"order #7","chain_id":"onyx-1"}`},
	{"edge_formats_odd_values", `[{"@type":"/vm.m_call","pkg_path":"gno.land/r/test/formats","func":"Configure","args":["g1other","false","soon","-1500","x","extra1","extra2"]}]`},
	{"edge_burn_and_approve_fewer_args", `{"msgs":[{"@type":"/vm.m_call","pkg_path":"gno.land/r/test/formats","func":"Burn","args":["5"]},{"@type":"/vm.m_call","pkg_path":"gno.land/r/test/formats","func":"Approve","args":["g1x","9223372036854775807"]},{"@type":"/vm.m_call","pkg_path":"gno.land/r/test/formats","func":"Approve","args":["g1x"]}],"chain_id":"onyx-1","fee":{"amount":[{"amount":"1000","denom":"ugnot"},{"amount":"5","denom":"foo"}],"gas":"100000"}}`},
	{"edge_unknown_function_number_args", `{"@type":"/vm.m_call","pkg_path":"gno.land/r/demo/defi/foo20","func":"Mint","args":[12, 1.5, true, null, {"b":1,"a":"<x>"}],"send":"0ugnot"}`},
	{"edge_addpkg_and_revokes", `{"msg":[{"@type":"/vm.m_addpkg","creator":"g1me","package":{"path":"gno.land/p/me/lib","files":[{"name":"lib.gno","body":"package lib"},{"name":"gnomod.toml","body":"x"}]},"send":"1ugnot","max_deposit":"25000000ugnot"},{"@type":"/vm.m_addpkg","creator":"g1me","package":{"path":"gno.land/r/me/app","files":[]}},{"@type":"/auth.m_revoke_session","creator":"g1me","session_key":{"@type":"/tm.PubKeyEd25519","value":"QUJDREVGR0hJSktMTU5PUFFSU1RVVldY"}},{"@type":"/auth.m_revoke_all_sessions","creator":"g1me"}]}`},
	{"edge_sessions", `[{"@type":"/auth.m_create_session","creator":"g1me","session_key":"short","expires_at":"0","allow_paths":["*","vm/run","vm/exec","bank/send","bank/multisend","weird/path"],"spend_limit":"","spend_period":"0"},{"@type":"/auth.m_create_session","creator":"g1me","session_key":{"value":"0123456789abcdef"},"expires_at":"later","allow_paths":[],"spend_limit":"5ugnot","spend_period":"0"},{"@type":"/auth.m_create_session","creator":"g1me","expires_at":"1797465600","spend_limit":"5ugnot","spend_period":"7200"},{"@type":"/auth.m_create_session","creator":"g1me","spend_limit":"0ugnot,0foo","spend_period":"90"},{"@type":"/auth.m_create_session","creator":"g1me","spend_limit":"1foo","spend_period":"120"}]`},
	{"edge_go_integer_scan", `[` + scanCases() + `]`},
	{"edge_run_with_max_send", `{"@type":"/vm.m_run","caller":"g1me","send":"7ugnot","max_send":"1000000ugnot","package":{"files":[{"name":"main.gno","body":"héllo"}]}}`},
	{"edge_unknown_type_long", `{"@type":"/x.m_strange","z":"` + strings.Repeat("a", 320) + `","a":"<&>"}`},
	{"edge_wallet_style", `[{"type":"/vm.m_call","value":{"caller":"g1me","pkg_path":"gno.land/r/demo/defi/foo20","func":"Transfer","args":["g1skl80cuz8zq3lul9pgz5pc35l2pfzgxgfpsqkx","10000"]}}]`},
	{"edge_coins_odd", `{"@type":"/bank.MsgSend","from_address":"g1a","to_address":"g1b","amount":"12 ugnot"}`},
	{"edge_fee_no_gas_fee", `{"msg":[{"@type":"/bank.MsgSend","from_address":"g1a","to_address":"g1b","amount":"1ugnot,2500ibc/atom"}],"fee":{"gas_wanted":"10"},"chain_id":7}`},
	{"error_not_json", `{nope`},
	{"error_number", `42`},
	{"error_no_messages_field", `{"chain_id":"x"}`},
	{"error_empty", `{"msg":[]}`},
	{"error_msg_not_object", `["x"]`},
	{"error_msg_not_array", `{"msg":"x"}`},
}

// scanCases builds sessions whose expiry and period use every integer form
// Go's fmt.Sscan reads: base prefixes, a leading 0 (octal), underscores,
// trailing text, signs, overflow and garbage.
func scanCases() string {
	vals := []string{"0x10", "010", "08", "1_000", "1__0", " 42abc", "+3600", "-60", "-0x3c", "0b101", "0o17", "0x", "-", "99999999999999999999", "9223372036854775807", "-62135596800", "-62135596801", "253402300800", "abc", "1797465600.5", "1e3"}
	var parts []string
	for _, v := range vals {
		parts = append(parts, `{"@type":"/auth.m_create_session","creator":"g1me","expires_at":"`+v+`","spend_limit":"1ugnot","spend_period":"`+v+`"}`)
	}
	parts = append(parts, `{"@type":"/vm.m_call","pkg_path":"gno.land/r/test/formats","func":"Configure","args":["g1x","yes","0x10","+1_000000","n"]}`)
	parts = append(parts, `{"@type":"/vm.m_call","pkg_path":"gno.land/r/demo/defi/foo20","func":"Nope","args":[2.5,3.5,-0.4,1e21,-0,0.5,{"b":[1,true],"a":"x"}]}`)
	return strings.Join(parts, ",")
}

type vectorCase struct {
	Name     string             `json:"name"`
	Input    string             `json:"input"`
	Preview  *clearsign.Preview `json:"preview,omitempty"`
	Text     string             `json:"text,omitempty"`
	MaxLevel string             `json:"max_level,omitempty"`
	Error    string             `json:"error,omitempty"`
}

func main() {
	reg, err := clearsign.LoadRegistryFS(builtin.FS)
	if err != nil {
		log.Fatal(err)
	}
	var td clearsign.Descriptor
	if err := json.Unmarshal([]byte(testDescriptor), &td); err != nil {
		log.Fatal(err)
	}
	reg[td.PkgPath] = td

	var inputs []namedInput
	files, _ := filepath.Glob("test/fixtures/*.json")
	sort.Strings(files)
	for _, f := range files {
		base := filepath.Base(f)
		if !strings.HasPrefix(base, "tx_") && !strings.HasPrefix(base, "signdoc_") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			log.Fatal(err)
		}
		inputs = append(inputs, namedInput{strings.TrimSuffix(base, ".json"), string(b)})
	}
	inputs = append(inputs, edgeCases...)

	var cases []vectorCase
	for _, in := range inputs {
		c := vectorCase{Name: in.name, Input: in.input}
		p, err := clearsign.Decode([]byte(in.input), reg)
		if err != nil {
			c.Error = err.Error()
		} else {
			c.Preview, c.Text, c.MaxLevel = &p, p.Text(), string(p.MaxLevel())
		}
		cases = append(cases, c)
	}

	type unitCase struct {
		Raw      string `json:"raw"`
		Decimals int    `json:"decimals"`
		Out      string `json:"out"`
	}
	var units []unitCase
	for _, u := range []struct {
		raw string
		dec int
	}{{"0", 0}, {"1", 6}, {"1000000", 6}, {"1500000", 6}, {"123456789012345678901234567890", 6}, {"-1500", 2}, {"-0", 3}, {"+42", 0}, {"999", 0}, {"1000", 0}, {"12x", 2}, {" 77 ", 1}, {"", 2}} {
		units = append(units, unitCase{u.raw, u.dec, clearsign.FormatUnits(u.raw, u.dec)})
	}
	type coinCase struct {
		In    string `json:"in"`
		Out   string `json:"out"`
		Empty bool   `json:"empty"`
	}
	var coins []coinCase
	for _, s := range []string{"", "  ", "1500000ugnot", "1ugnot,3foo", "0ugnot", "0ugnot,0foo", "00ugnot", "5", "ugnot", "1ugnot, 2gno.land/r/x:tok", "1 ugnot"} {
		coins = append(coins, coinCase{s, clearsign.FormatCoins(s), clearsign.CoinsEmpty(s)})
	}

	out := map[string]any{
		"comment":  "Generated by go run ./scripts/clearsignvector. The TypeScript decoder must reproduce every preview, text and error.",
		"registry": reg,
		"cases":    cases,
		"units":    units,
		"coins":    coins,
	}
	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("test/fixtures/clearsign_vector.json", append(b, '\n'), 0o644); err != nil {
		log.Fatal(err)
	}
	log.Printf("wrote %d cases", len(cases))
}
