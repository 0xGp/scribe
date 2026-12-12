package main

import (
	"flag"
	"io"
	"reflect"
	"testing"
)

func TestParseInterspersed(t *testing.T) {
	fs := flag.NewFlagSet("multicall", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	pkg := fs.String("pkg", "", "")
	v := fs.Bool("v", false, "")
	got, err := parseInterspersed(fs, []string{"--pkg", "gno.land/r/x", `A()`, "-v", `B("g1")`})
	if err != nil || *pkg != "gno.land/r/x" || !*v || !reflect.DeepEqual(got, []string{`A()`, `B("g1")`}) {
		t.Fatalf("got %v %v pkg=%q v=%v", got, err, *pkg, *v)
	}
	if _, err := parseInterspersed(fs, []string{`A()`, "--nope"}); err == nil {
		t.Fatal("unknown flag after an expression must fail")
	}
}
