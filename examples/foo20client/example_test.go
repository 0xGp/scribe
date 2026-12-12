package foo20client_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/0xGp/scribe/examples/foo20client"
	"github.com/0xGp/scribe/lib/clearsign"
	"github.com/0xGp/scribe/lib/runtime"
)

const me runtime.Address = "g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5"
const friend runtime.Address = "g1us8428u2a5satrlxzagqqa5m6vmuze025anjlj"

// The full loop: a typed call built by the generated client is previewed in
// plain words by clear signing, before anything is signed.
func Example() {
	foo := foo20client.New()

	call := foo.Transfer(friend, 1_000*10_000) // 1,000 FOO (4 decimals)
	tx, _ := json.Marshal(map[string]any{"msg": []any{call.Msg(me)}})

	reg, _ := clearsign.LoadRegistry("../../registry")
	preview, _ := clearsign.Decode(tx, reg)
	fmt.Println(preview.Actions[0].Title)

	fmt.Println(foo.BalanceOf(friend))
	// Output:
	// Send 1,000 FOO to g1us8428u2a5satrlxzagqqa5m6vmuze025anjlj
	// gno.land/r/demo/defi/foo20.BalanceOf("g1us8428u2a5satrlxzagqqa5m6vmuze025anjlj")
}

func TestApproveBuildsArgsInOrder(t *testing.T) {
	c := foo20client.At("gno.land/r/me/foo20fork").Approve(friend, 42, runtime.WithSend("1ugnot"))
	if c.PkgPath != "gno.land/r/me/foo20fork" || c.Func != "Approve" ||
		strings.Join(c.Args, ",") != string(friend)+",42" || c.Send != "1ugnot" {
		t.Fatalf("call: %+v", c)
	}
}
