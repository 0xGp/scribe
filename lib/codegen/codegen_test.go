package codegen

import (
	"os"
	"strings"
	"testing"

	"github.com/0xGp/scribe/lib/abi"
)

func TestGenerateTavernbankFromQFuncs(t *testing.T) {
	b, err := os.ReadFile("../../test/fixtures/qfuncs_tavernbank.json")
	if err != nil {
		t.Fatal(err)
	}
	r, err := abi.FromQFuncs("gno.land/r/scribe/tavernbank", b)
	if err != nil {
		t.Fatal(err)
	}
	src, err := Generate(r, Options{})
	if err != nil {
		t.Fatalf("%v\n%s", err, src)
	}
	s := string(src)
	for _, want := range []string{
		"package tavernbank",
		"func (c *Client) Order(item string, pennies int64, opts ...runtime.CallOpt) runtime.Call",
		"func (c *Client) TabOf(patron runtime.Address) runtime.Query",
		"Register: parameter cfg has type *gno.land/r/x.Config",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in generated code:\n%s", want, s)
		}
	}
}

func TestKeywordParamsAndVersionedPath(t *testing.T) {
	r := abi.Realm{PkgPath: "gno.land/r/nt/grc20reg/v0", Funcs: []abi.Func{{
		Name: "Set", Crossing: true,
		Params: []abi.Param{{Name: "type", Type: "string"}, {Name: "c", Type: "int8"}},
	}}}
	src, err := Generate(r, Options{})
	if err != nil {
		t.Fatalf("%v\n%s", err, src)
	}
	s := string(src)
	if !strings.Contains(s, "package grc20reg") || !strings.Contains(s, "type_ string, c_ int8") || !strings.Contains(s, "runtime.Int64(int64(c_))") {
		t.Fatalf("generated:\n%s", s)
	}
}
