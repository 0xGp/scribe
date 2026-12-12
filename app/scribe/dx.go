package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/0xGp/scribe/lib/abi"
	"github.com/0xGp/scribe/lib/codegen"
)

// Network is a known Gno chain: its RPC endpoint and chain ID.
type Network struct {
	RPC     string
	ChainID string
}

// networks are the names --net accepts (docs.gno.land/resources/gnoland-networks).
var networks = map[string]Network{
	"onyx":    {RPC: "https://rpc.latest.testnets.gno.land:443", ChainID: "onyx-1"},
	"testnet": {RPC: "https://rpc.latest.testnets.gno.land:443", ChainID: "onyx-1"},
	"mainnet": {RPC: "https://rpc.gno.land:443", ChainID: "gnoland-1"},
	"local":   {RPC: "http://127.0.0.1:26657", ChainID: "dev"},
}

const defaultNetwork = "onyx"

// netName is the --net flag, shared by every command that talks to a node.
var netName string

// resolveNetwork picks the node to talk to, first match wins:
// --rpc URL, --net NAME|URL, $SCRIBE_RPC_URL, scribe.json "network", onyx.
// The chain ID comes from the named network ("" for a bare URL).
//
// Errors: an unknown network name.
func resolveNetwork(rpcFlag string, cfg *Config) (Network, error) {
	if rpcFlag != "" {
		return Network{RPC: rpcFlag}, nil
	}
	for _, v := range []string{netName, os.Getenv("SCRIBE_RPC_URL"), cfg.network()} {
		if v == "" {
			continue
		}
		if strings.Contains(v, "://") {
			return Network{RPC: v}, nil
		}
		n, ok := networks[strings.ToLower(v)]
		if !ok {
			return Network{}, fmt.Errorf("unknown network %q: use onyx, mainnet, local or a URL", v)
		}
		return n, nil
	}
	return networks[defaultNetwork], nil
}

// Target is where a realm's interface comes from.
type Target struct {
	Dir   string // .gno source folder
	Funcs string // saved vm/qfuncs JSON file
	Pkg   string // realm path; read from the chain when Dir and Funcs are empty
}

// parseTarget reads a positional target: an existing folder is source, an
// existing .json file is saved qfuncs, anything like gno.land/... is a
// realm on the chain.
//
// Errors: none of those.
func parseTarget(arg string) (Target, error) {
	if st, err := os.Stat(arg); err == nil {
		if st.IsDir() {
			return Target{Dir: arg}, nil
		}
		if strings.HasSuffix(arg, ".json") {
			return Target{Funcs: arg}, nil
		}
	}
	if strings.HasPrefix(arg, "gno.land/") || strings.Count(arg, "/") >= 2 && !strings.HasPrefix(arg, ".") {
		return Target{Pkg: arg}, nil
	}
	return Target{}, fmt.Errorf("%q is not a realm folder, a qfuncs .json file or a realm path like gno.land/r/demo/foo", arg)
}

// load reads the realm interface for t, asking net's node when t is a
// realm path.
func (t Target) load(net Network) (abi.Realm, error) {
	switch {
	case t.Dir != "":
		return abi.FromSource(t.Dir, t.Pkg)
	case t.Funcs != "":
		if t.Pkg == "" {
			return abi.Realm{}, errors.New("a qfuncs file needs --pkg")
		}
		b, err := os.ReadFile(t.Funcs)
		if err != nil {
			return abi.Realm{}, err
		}
		return abi.FromQFuncs(t.Pkg, b)
	case t.Pkg != "":
		b, err := newRPC(net.RPC).QueryFuncs(t.Pkg)
		if err != nil {
			return abi.Realm{}, err
		}
		return abi.FromQFuncs(t.Pkg, b)
	}
	return abi.Realm{}, errors.New("no realm: give a folder, a realm path, or --src/--funcs/--pkg")
}

// ConfigFile is the project config `scribe init` writes.
const ConfigFile = "scribe.json"

// Config is scribe.json: the network and the realms to generate clients for.
type Config struct {
	Network string        `json:"network,omitempty"`
	Realms  []RealmConfig `json:"realms"`
}

// RealmConfig is one client to generate: from Src (a folder) or Pkg (chain).
type RealmConfig struct {
	Pkg     string `json:"pkg,omitempty"`
	Src     string `json:"src,omitempty"`
	Out     string `json:"out"`
	Package string `json:"package,omitempty"`
}

func (c *Config) network() string {
	if c == nil {
		return ""
	}
	return c.Network
}

// loadConfig reads scribe.json from the current folder; nil when absent.
//
// Errors: the file exists but is not valid.
func loadConfig() (*Config, error) {
	b, err := os.ReadFile(ConfigFile)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("%s: %w", ConfigFile, err)
	}
	for i, r := range c.Realms {
		if (r.Pkg == "") == (r.Src == "") || r.Out == "" {
			return nil, fmt.Errorf("%s: realms[%d] needs \"out\" and exactly one of \"pkg\" or \"src\"", ConfigFile, i)
		}
	}
	return &c, nil
}

// runInit writes a starter scribe.json: one entry per realm given (a
// realm path or a source folder), or the wugnot example when none is.
// --net is saved as the project's network.
//
// Errors: scribe.json exists (without --force); a realm argument is not a
// realm path or folder; --net is not a known network or URL.
func runInit(args []string) error {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	force := fs.Bool("force", false, "overwrite an existing scribe.json")
	network := fs.String("net", defaultNetwork, "network to save: onyx, mainnet, local or a URL")
	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return err
	}
	if _, ok := networks[*network]; !ok && !strings.Contains(*network, "://") {
		return fmt.Errorf("unknown network %q (use onyx, mainnet, local or a URL)", *network)
	}
	if _, err := os.Stat(ConfigFile); err == nil && !*force {
		return fmt.Errorf("%s already exists (use --force to overwrite)", ConfigFile)
	}
	c, err := initConfig(*network, pos)
	if err != nil {
		return err
	}
	b, _ := json.MarshalIndent(c, "", "  ")
	if err := os.WriteFile(ConfigFile, append(b, '\n'), 0o644); err != nil {
		return err
	}
	next := "  edit the realms list (\"pkg\" for a deployed realm, \"src\" for a local folder)\n"
	if len(pos) > 0 {
		next = ""
	}
	fmt.Printf("wrote %s (realms: %d, network: %s)\n\nNext:\n%s  scribe gen            # generate every client\n  scribe gen --check    # in CI: fail if a client is out of date\n", ConfigFile, len(c.Realms), c.Network, next)
	return nil
}

// initConfig builds the scribe.json for runInit.
func initConfig(network string, realms []string) (Config, error) {
	c := Config{Network: network}
	if len(realms) == 0 {
		realms = []string{"gno.land/r/gnoland/wugnot"}
	}
	for _, arg := range realms {
		t, err := parseTarget(arg)
		if err != nil {
			return Config{}, err
		}
		if t.Funcs != "" {
			return Config{}, fmt.Errorf("%s: init takes a realm path or a source folder, not a qfuncs file", arg)
		}
		name := goPackageName(filepath.Base(strings.TrimRight(arg, "/")))
		rc := RealmConfig{Pkg: t.Pkg, Src: t.Dir, Out: "internal/gno/" + name + "/client.go", Package: name}
		c.Realms = append(c.Realms, rc)
	}
	return c, nil
}

// goPackageName turns a realm's last path element into a Go package name:
// lower-case letters and digits only, not starting with a digit.
func goPackageName(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' && b.Len() > 0 {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "realm"
	}
	return b.String()
}

// genAll generates every client listed in cfg. With check, it writes
// nothing and fails when a file is missing or differs.
func genAll(cfg *Config, net Network, check bool) error {
	if len(cfg.Realms) == 0 {
		return fmt.Errorf("%s lists no realms", ConfigFile)
	}
	var stale []string
	for _, rc := range cfg.Realms {
		t := Target{Pkg: rc.Pkg}
		if rc.Src != "" {
			t = Target{Dir: rc.Src}
		}
		r, err := t.load(net)
		if err != nil {
			return fmt.Errorf("%s: %w", rc.Pkg+rc.Src, err)
		}
		code, err := codegen.Generate(r, codegen.Options{Package: rc.Package})
		if err != nil {
			return err
		}
		if check {
			old, err := os.ReadFile(rc.Out)
			if err != nil || !bytes.Equal(old, code) {
				stale = append(stale, rc.Out)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(rc.Out), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(rc.Out, code, 0o644); err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "generated %s (%s)\n", rc.Out, r.PkgPath)
	}
	if len(stale) > 0 {
		return fmt.Errorf("out of date, run `scribe gen`:\n  %s", strings.Join(stale, "\n  "))
	}
	if check {
		if n := len(cfg.Realms); n == 1 {
			fmt.Fprintln(os.Stderr, "the client is up to date")
		} else {
			fmt.Fprintf(os.Stderr, "all %d clients are up to date\n", n)
		}
	}
	return nil
}

// inspectText prints a realm's interface for people: calls (sign a
// transaction) and queries (free reads), one per line.
func inspectText(r abi.Realm) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", r.PkgPath)
	var calls, queries, skipped []string
	for _, f := range r.Funcs {
		ps := make([]string, len(f.Params))
		for i, p := range f.Params {
			ps[i] = p.Name + " " + p.Type
		}
		sig := f.Name + "(" + strings.Join(ps, ", ") + ")"
		if len(f.Results) > 0 {
			rs := make([]string, len(f.Results))
			for i, p := range f.Results {
				rs[i] = p.Type
			}
			sig += " " + strings.Join(rs, ", ")
		}
		switch ok, typ := f.Supported(); {
		case !ok:
			skipped = append(skipped, sig+"   (can't pass "+typ+")")
		case f.Crossing:
			calls = append(calls, sig)
		default:
			queries = append(queries, sig)
		}
	}
	section := func(title, hint string, items []string) {
		if len(items) == 0 {
			return
		}
		fmt.Fprintf(&b, "\n%s (%d) %s\n", title, len(items), hint)
		for _, s := range items {
			fmt.Fprintf(&b, "  %s\n", s)
		}
	}
	section("Calls", "sign a transaction", calls)
	section("Queries", "free reads: scribe read", queries)
	section("Not callable from MsgCall", "use MsgRun", skipped)
	return b.String()
}
