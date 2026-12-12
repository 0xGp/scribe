package abi_test

import (
	"fmt"
	"log"

	"github.com/0xGp/scribe/lib/abi"
)

// Read a realm's interface from its source folder. Crossing functions
// (first parameter `cur realm`) are the ones a transaction can call; the
// rest are read with vm/qeval.
func ExampleFromSource() {
	r, err := abi.FromSource("../../test/fixtures/foo20", "") // path read from gnomod.toml
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(r.PkgPath)
	for _, f := range r.Funcs {
		if f.Name == "Transfer" || f.Name == "BalanceOf" {
			fmt.Printf("%s callable=%v params=%v\n", f.Name, f.Callable(), f.Params)
		}
	}
	// Output:
	// gno.land/r/demo/defi/foo20
	// BalanceOf callable=false params=[{owner address}]
	// Transfer callable=true params=[{to address} {amount int64}]
}
