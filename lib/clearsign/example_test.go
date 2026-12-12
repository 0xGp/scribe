package clearsign_test

import (
	"fmt"
	"log"

	"github.com/0xGp/scribe/lib/clearsign"
)

// Show a transaction in plain words before signing. A wallet would render
// Preview.Actions; a script can refuse when MaxLevel is Danger.
func ExampleDecode() {
	reg, err := clearsign.LoadRegistry("../../registry")
	if err != nil {
		log.Fatal(err)
	}
	tx := []byte(`{"msg":[{"@type":"/vm.m_call","caller":"g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5",
	  "send":"","pkg_path":"gno.land/r/demo/defi/foo20","func":"Approve",
	  "args":["g1u7y667z64x2h7vc6fmpcprgey4ck233jaww9zq","9223372036854775807"]}],
	  "fee":{"gas_wanted":"2000000","gas_fee":"1000000ugnot"},"memo":""}`)
	p, err := clearsign.Decode(tx, reg)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(p.Actions[0].Title)
	fmt.Println(p.MaxLevel())
	// Output:
	// Allow g1u7y667z64x2h7vc6fmpcprgey4ck233jaww9zq to spend unlimited FOO from your wallet
	// danger
}
