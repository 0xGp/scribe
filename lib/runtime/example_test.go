package runtime_test

import (
	"fmt"

	"github.com/0xGp/scribe/lib/runtime"
)

// A generated client returns Calls like this one. Msg gives the amino JSON
// message to preview (clearsign.Decode) and sign.
func ExampleCall_Msg() {
	call := runtime.Call{
		PkgPath: "gno.land/r/demo/defi/foo20",
		Func:    "Transfer",
		Args:    []string{runtime.EncodeAddress("g1us8428u2a5satrlxzagqqa5m6vmuze025anjlj"), runtime.Int64(10_000_000)},
	}.Apply(runtime.WithMaxDeposit("100000ugnot"))
	m := call.Msg("g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5")
	fmt.Println(m["@type"], m["func"], m["args"], m["max_deposit"])
	// Output: /vm.m_call Transfer [g1us8428u2a5satrlxzagqqa5m6vmuze025anjlj 10000000] 100000ugnot
}
