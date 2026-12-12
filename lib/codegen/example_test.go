package codegen_test

import (
	"fmt"
	"log"
	"strings"

	"github.com/0xGp/scribe/lib/abi"
	"github.com/0xGp/scribe/lib/codegen"
)

// Generate a typed Go client for a realm. The CLI equivalent is
// `scribe gen --src DIR --package NAME --out FILE`.
func ExampleGenerate() {
	r, err := abi.FromSource("../../test/fixtures/foo20", "")
	if err != nil {
		log.Fatal(err)
	}
	src, err := codegen.Generate(r, codegen.Options{Package: "foo20"})
	if err != nil {
		log.Fatal(err)
	}
	for _, line := range strings.Split(string(src), "\n") {
		if strings.HasPrefix(line, "func (c *Client) Transfer(") || strings.HasPrefix(line, "func (c *Client) BalanceOf(") {
			fmt.Println(line)
		}
	}
	// Output:
	// func (c *Client) BalanceOf(owner runtime.Address) runtime.Query {
	// func (c *Client) Transfer(to runtime.Address, amount int64, opts ...runtime.CallOpt) runtime.Call {
}
