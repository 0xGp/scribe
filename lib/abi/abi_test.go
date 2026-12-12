package abi

import (
	"os"
	"testing"
)

func TestFromSourceFoo20(t *testing.T) {
	r, err := FromSource("../../test/fixtures/foo20", "")
	if err != nil {
		t.Fatal(err)
	}
	if r.PkgPath != "gno.land/r/demo/defi/foo20" {
		t.Fatalf("pkg path from gnomod.toml: got %q", r.PkgPath)
	}
	tr, ok := r.Func("Transfer")
	if !ok || !tr.Crossing || len(tr.Params) != 2 || tr.Params[0].Type != "address" || tr.Params[1].Type != "int64" {
		t.Fatalf("Transfer: %+v", tr)
	}
	al, _ := r.Func("Allowance")
	if al.Crossing || len(al.Params) != 2 || al.Params[1].Name != "spender" {
		t.Fatalf("Allowance should be a 2-param query: %+v", al)
	}
	if _, ok := r.Func("init"); ok {
		t.Fatal("init must not be exported")
	}
	if _, ok := r.Func("checkErr"); ok {
		t.Fatal("unexported funcs must be skipped")
	}
	fc, _ := r.Func("Faucet")
	if fc.Doc == "" {
		t.Fatal("doc comment should be kept")
	}
}

func TestFromQFuncs(t *testing.T) {
	b, err := os.ReadFile("../../test/fixtures/qfuncs_tavernbank.json")
	if err != nil {
		t.Fatal(err)
	}
	r, err := FromQFuncs("gno.land/r/scribe/tavernbank", b)
	if err != nil {
		t.Fatal(err)
	}
	o, _ := r.Func("Order")
	if !o.Crossing || len(o.Params) != 2 {
		t.Fatalf("Order: %+v", o)
	}
	tab, _ := r.Func("TabOf")
	if tab.Crossing || len(tab.Results) != 1 {
		t.Fatalf("TabOf: %+v", tab)
	}
	reg, _ := r.Func("Register")
	if ok, typ := reg.Supported(); ok || typ == "" {
		t.Fatal("pointer param must be reported unsupported")
	}
}

func TestMapType(t *testing.T) {
	for _, ok := range []string{"bool", "string", "address", "int", "int8", "uint32", "float64", "[]byte", "[32]byte"} {
		if _, err := MapType(ok); err != nil {
			t.Errorf("%s should map: %v", ok, err)
		}
	}
	for _, bad := range []string{"*Config", "[]string", "map[string]int", "any", "func()"} {
		if _, err := MapType(bad); err == nil {
			t.Errorf("%s should not map", bad)
		}
	}
}
