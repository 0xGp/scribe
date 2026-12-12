package main

import (
	"encoding/json"
	"flag"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/0xGp/scribe/lib/session"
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

// session sign prints a transaction gnokey can broadcast: every original
// field kept, signatures replaced by the one session signature, with its
// session_addr (the chain refuses a session signature without it).
func TestWithSessionSignature(t *testing.T) {
	in := []byte(`{"msg":[{"@type":"/vm.m_call","func":"Order"}],"fee":{"gas_wanted":"3000000","gas_fee":"6000ugnot"},"signatures":null,"memo":"hi"}`)
	sig := session.Signature{PubKey: map[string]any{"@type": "/tm.PubKeyEd25519", "value": "AAAA"}, Signature: "c2ln", SessionAddr: "g1session"}
	out, err := withSessionSignature(in, sig)
	if err != nil {
		t.Fatal(err)
	}
	var tx struct {
		Msg        []map[string]any    `json:"msg"`
		Memo       string              `json:"memo"`
		Fee        map[string]string   `json:"fee"`
		Signatures []session.Signature `json:"signatures"`
	}
	if err := json.Unmarshal(out, &tx); err != nil {
		t.Fatal(err)
	}
	if len(tx.Msg) != 1 || tx.Memo != "hi" || tx.Fee["gas_fee"] != "6000ugnot" {
		t.Fatalf("fields lost: %s", out)
	}
	if len(tx.Signatures) != 1 || tx.Signatures[0].SessionAddr != "g1session" || tx.Signatures[0].Signature != "c2ln" {
		t.Fatalf("signature not set with session_addr: %s", out)
	}
	if _, err := withSessionSignature([]byte(`[1]`), sig); err == nil {
		t.Fatal("a non-object transaction must fail")
	}
}

func TestGasDefaultsCoverMeasuredUse(t *testing.T) {
	if grantGas < 1_359_112*13/10 || revokeGas < 934_733*13/10 {
		t.Fatalf("defaults need 30%% headroom over measured gas: grant %d, revoke %d", grantGas, revokeGas)
	}
}

// init writes the realms and network it is given, not a fixed template.
func TestInitConfig(t *testing.T) {
	c, err := initConfig("local", []string{"gno.land/r/scribe/tavernbank", "../../test/fixtures/foo20"})
	if err != nil {
		t.Fatal(err)
	}
	want := []RealmConfig{
		{Pkg: "gno.land/r/scribe/tavernbank", Out: "internal/gno/tavernbank/client.go", Package: "tavernbank"},
		{Src: "../../test/fixtures/foo20", Out: "internal/gno/foo20/client.go", Package: "foo20"},
	}
	if c.Network != "local" || len(c.Realms) != 2 || c.Realms[0] != want[0] || c.Realms[1] != want[1] {
		t.Fatalf("got %+v", c)
	}
	if c, _ := initConfig("onyx", nil); len(c.Realms) != 1 || c.Realms[0].Package != "wugnot" {
		t.Fatalf("no realm should give the wugnot example: %+v", c)
	}
	if _, err := initConfig("onyx", []string{"not a realm"}); err == nil {
		t.Fatal("a bad realm must fail")
	}
	for in, want := range map[string]string{"tavernbank": "tavernbank", "my-realm_v2": "myrealmv2", "2fa": "fa", "--": "realm"} {
		if got := goPackageName(in); got != want {
			t.Errorf("goPackageName(%q) = %q, want %q", in, got, want)
		}
	}
}
