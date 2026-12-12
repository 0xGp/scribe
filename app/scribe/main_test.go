package main

import (
	"flag"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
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

// inDir runs the test from dir (for scribe.json and ./registry lookups).
func inDir(t *testing.T, dir string) {
	t.Helper()
	old, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(old) })
}

func TestParseTarget(t *testing.T) {
	if got, _ := parseTarget("../../test/fixtures/foo20"); got.Dir == "" {
		t.Fatalf("folder: %+v", got)
	}
	if got, _ := parseTarget("../../test/fixtures/qfuncs_tavernbank.json"); got.Funcs == "" {
		t.Fatalf("qfuncs file: %+v", got)
	}
	if got, _ := parseTarget("gno.land/r/gnoland/wugnot"); got.Pkg != "gno.land/r/gnoland/wugnot" {
		t.Fatalf("realm path: %+v", got)
	}
	if _, err := parseTarget("nope"); err == nil {
		t.Fatal("a bare word is not a realm")
	}
}

func TestResolveNetwork(t *testing.T) {
	t.Setenv("SCRIBE_RPC_URL", "")
	netName = ""
	defer func() { netName = "" }()
	if n, _ := resolveNetwork("", nil); n.ChainID != "onyx-1" {
		t.Fatalf("default: %+v", n)
	}
	if n, _ := resolveNetwork("", &Config{Network: "mainnet"}); n.ChainID != "gnoland-1" {
		t.Fatalf("config: %+v", n)
	}
	t.Setenv("SCRIBE_RPC_URL", "http://env:26657")
	if n, _ := resolveNetwork("", &Config{Network: "mainnet"}); n.RPC != "http://env:26657" {
		t.Fatalf("env beats config: %+v", n)
	}
	netName = "local"
	if n, _ := resolveNetwork("", nil); n.RPC != "http://127.0.0.1:26657" || n.ChainID != "dev" {
		t.Fatalf("--net beats env: %+v", n)
	}
	if n, _ := resolveNetwork("http://flag:1", nil); n.RPC != "http://flag:1" {
		t.Fatalf("--rpc beats all: %+v", n)
	}
	netName = "moon"
	if _, err := resolveNetwork("", nil); err == nil {
		t.Fatal("unknown network must fail")
	}
}

// scribe.json → gen writes every client; gen --check passes, then fails
// once a client is edited or the realm changes.
func TestGenAllAndCheck(t *testing.T) {
	src, _ := filepath.Abs("../../test/fixtures/foo20")
	inDir(t, t.TempDir())
	os.WriteFile(ConfigFile, []byte(`{"realms":[{"src":"`+src+`","out":"gen/foo20/client.go"}]}`), 0o644)
	cfg, err := loadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if err := genAll(cfg, Network{}, true); err == nil || !strings.Contains(err.Error(), "gen/foo20/client.go") {
		t.Fatalf("check before gen must list the missing client, got %v", err)
	}
	if err := genAll(cfg, Network{}, false); err != nil {
		t.Fatal(err)
	}
	if err := genAll(cfg, Network{}, true); err != nil {
		t.Fatalf("fresh clients must pass --check: %v", err)
	}
	os.WriteFile("gen/foo20/client.go", []byte("package foo20\n"), 0o644)
	if err := genAll(cfg, Network{}, true); err == nil {
		t.Fatal("edited client must fail --check")
	}
}

func TestLoadConfigValidates(t *testing.T) {
	inDir(t, t.TempDir())
	if c, err := loadConfig(); c != nil || err != nil {
		t.Fatalf("no scribe.json: %v %v", c, err)
	}
	os.WriteFile(ConfigFile, []byte(`{"realms":[{"pkg":"gno.land/r/a","src":"x","out":"a.go"}]}`), 0o644)
	if _, err := loadConfig(); err == nil {
		t.Fatal("pkg and src together must fail")
	}
}

func TestInspectText(t *testing.T) {
	r, err := Target{Dir: "../../test/fixtures/foo20"}.load(Network{})
	if err != nil {
		t.Fatal(err)
	}
	out := inspectText(r)
	for _, want := range []string{"Calls (", "Transfer(to address, amount int64)", "Queries (", "BalanceOf(owner address) int64"} {
		if !strings.Contains(out, want) {
			t.Errorf("inspect output lacks %q:\n%s", want, out)
		}
	}
}

// decode describes known realms with no --registry flag.
func TestDecodeRegistryBuiltIn(t *testing.T) {
	inDir(t, t.TempDir()) // no ./registry here
	reg, err := decodeRegistry("")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := reg["gno.land/r/demo/defi/foo20"]; !ok {
		t.Fatal("built-in foo20 descriptor missing")
	}
	if _, err := decodeRegistry("does-not-exist"); err == nil {
		t.Fatal("a missing --registry folder must fail")
	}
}
