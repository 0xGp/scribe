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

// A live node (Onyx, gno v1.8) spells the builtin realm type out as its
// sealed interface, not ".uverse.realm". Crossing functions must still be
// recognized, or every write function of a live realm is skipped.
func TestFromQFuncsLiveRealmType(t *testing.T) {
	b, err := os.ReadFile("../../test/fixtures/qfuncs_wugnot_onyx.json")
	if err != nil {
		t.Fatal(err)
	}
	r, err := FromQFuncs("gno.land/r/gnoland/wugnot", b)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Transfer", "Approve", "TransferFrom", "Deposit", "Withdraw"} {
		f, ok := r.Func(name)
		if !ok || !f.Crossing {
			t.Fatalf("%s: want crossing, got %+v", name, f)
		}
		if ok, typ := f.Supported(); !ok {
			t.Fatalf("%s: unsupported param %s", name, typ)
		}
	}
	tr, _ := r.Func("Transfer")
	if len(tr.Params) != 2 {
		t.Fatalf("Transfer params without cur: %+v", tr.Params)
	}
	if bal, _ := r.Func("BalanceOf"); bal.Crossing {
		t.Fatal("BalanceOf is a query")
	}
}

func TestIsRealmType(t *testing.T) {
	yes := []string{"realm", ".uverse.realm",
		"interface {.seal func(); Address func() .uverse.address; Previous func() .uverse.realm; String func() string}"}
	no := []string{"string", "interface {}", "interface {String func() string}",
		"interface {Previous func() .uverse.realm}"} // no .seal: user code can't declare it
	for _, s := range yes {
		if !IsRealmType(s) {
			t.Errorf("want realm: %q", s)
		}
	}
	for _, s := range no {
		if IsRealmType(s) {
			t.Errorf("not realm: %q", s)
		}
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
