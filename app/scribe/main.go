// Command scribe is the command-line front end of the SDK.
//
//	scribe abi        --src DIR | --funcs FILE | --rpc URL --pkg PATH
//	scribe gen        (same inputs) [--out FILE] [--package NAME]
//	scribe descriptor (same inputs) [--out FILE]
//	scribe decode     TX.json [--registry DIR] [--json]
//	scribe session    grant | sign | revoke   (dApp session keys)
//	scribe multicall  --rpc URL --pkg PATH EXPR...
//
// abi prints a realm's interface as JSON. gen writes a typed Go client.
// descriptor writes a starter clear-signing descriptor. decode shows a
// transaction in plain words before it is signed (reads stdin if TX is "-").
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/0xGp/scribe/lib/clearsign"
	"github.com/0xGp/scribe/lib/codegen"
	"github.com/0xGp/scribe/lib/rpc"
	builtin "github.com/0xGp/scribe/registry"
)

const usage = `scribe: typed clients, clear signing and session keys for Gno.land

Explore and read (no key needed)
  scribe inspect <realm>                  what a realm can do: calls and queries
  scribe read    <pkg> 'Expr()' [...]     read values, many in one request
  scribe decode  <tx.json|->              what a transaction does, in plain words (exit 3 = danger)

Build
  scribe init [realm...] [--net N]        create scribe.json (network + realms)
  scribe gen     [<realm>] [-o FILE]      typed Go client; no <realm>: every realm in scribe.json
  scribe gen     --check                  CI: fail if a generated client is out of date
  scribe descriptor <realm> [-o FILE]     starter clear-signing descriptor for your realm
  scribe abi     <realm>                  realm interface as JSON

Session keys (approve once, no popup per action)
  scribe session grant  --creator ADDR --realm PATH [--limit COINS] [--ttl 12h] [--key-out FILE]
  scribe session sign   TX.json --key FILE --master ADDR
  scribe session revoke --creator ADDR --key FILE

<realm> is a folder of .gno files, or a realm path like gno.land/r/demo/foo.
Network: --net onyx|mainnet|local|URL (default: $SCRIBE_RPC_URL, scribe.json, else onyx).
Node flags: --timeout 30s, -v (full node errors). Old flags (--src, --rpc, --pkg, --out) still work.
Run "scribe <command> -h" for a command's flags.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "abi", "gen", "descriptor", "inspect":
		err = runRealmCmd(os.Args[1], os.Args[2:])
	case "read":
		err = runRead(os.Args[2:])
	case "init":
		err = runInit(os.Args[2:])
	case "decode":
		err = runDecode(os.Args[2:])
	case "session":
		err = runSession(os.Args[2:])
	case "multicall":
		err = runMulticall(os.Args[2:])
	case "-h", "--help", "help":
		fmt.Print(usage)
		return
	default:
		err = fmt.Errorf("unknown command %q\n\n%s", os.Args[1], usage)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "scribe:", err)
		var qe *rpc.QueryError
		if errors.As(err, &qe) {
			if verbose {
				fmt.Fprintln(os.Stderr, "\nnode answer:\n"+strings.TrimRight(qe.Log, "\n"))
			} else {
				fmt.Fprintln(os.Stderr, "(run with -v for the node's full answer)")
			}
		}
		os.Exit(1)
	}
}

// Network flags shared by every command that talks to a node.
var (
	verbose    bool
	rpcTimeout = rpc.DefaultTimeout
)

// addNetFlags adds --net, --timeout and -v (full node errors) to a command.
func addNetFlags(fs *flag.FlagSet) {
	fs.StringVar(&netName, "net", "", "network: onyx, mainnet, local or a URL (default $SCRIBE_RPC_URL, scribe.json, onyx)")
	fs.DurationVar(&rpcTimeout, "timeout", rpc.DefaultTimeout, "how long one node request may take (retried once on timeout)")
	fs.BoolVar(&verbose, "v", false, "print the node's full answer when a query fails")
}

// newRPC returns a node client that uses --timeout.
func newRPC(url string) *rpc.Client {
	c := rpc.New(url)
	c.HTTP.Timeout = rpcTimeout
	return c
}

// runRealmCmd handles abi, inspect, gen and descriptor. The realm is a
// positional target (folder or realm path) or the old --src/--funcs/--pkg
// flags. `gen` with no realm generates every client in scribe.json.
func runRealmCmd(cmd string, args []string) error {
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	src := fs.String("src", "", "realm source directory (.gno files)")
	funcs := fs.String("funcs", "", "file with vm/qfuncs JSON")
	rpcURL := fs.String("rpc", "", "node RPC URL (overrides --net)")
	pkg := fs.String("pkg", "", "realm path, e.g. gno.land/r/demo/defi/foo20")
	out := fs.String("out", "", "output file (default stdout)")
	fs.StringVar(out, "o", "", "output file (short for --out)")
	pkgName := fs.String("package", "", "Go package name for gen (default: last element of the realm path)")
	check := fs.Bool("check", false, "gen: write nothing; fail if a client in scribe.json is out of date")
	asJSON := fs.Bool("json", false, "inspect: print JSON (same as abi)")
	addNetFlags(fs)
	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return err
	}
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	net, err := resolveNetwork(*rpcURL, cfg)
	if err != nil {
		return err
	}
	t := Target{Dir: *src, Funcs: *funcs, Pkg: *pkg}
	switch {
	case len(pos) > 1:
		return fmt.Errorf("%s takes one realm, got %d", cmd, len(pos))
	case len(pos) == 1:
		pt, err := parseTarget(pos[0])
		if err != nil {
			return err
		}
		if pt.Pkg == "" {
			pt.Pkg = *pkg // --pkg names the realm of a folder or qfuncs file
		}
		t = pt
	case cmd == "gen" && t == (Target{}):
		if cfg == nil {
			return fmt.Errorf("gen needs a realm (folder or gno.land/... path), or a %s (run `scribe init`)", ConfigFile)
		}
		return genAll(cfg, net, *check)
	}
	if *check {
		return errors.New("--check works with scribe.json: run `scribe gen --check` with no realm")
	}
	r, err := t.load(net)
	if err != nil {
		return err
	}
	var data []byte
	switch {
	case cmd == "inspect" && !*asJSON:
		data = []byte(inspectText(r))
	case cmd == "abi" || cmd == "inspect":
		data, err = json.MarshalIndent(r, "", "  ")
		data = append(data, '\n')
	case cmd == "descriptor":
		data, err = json.MarshalIndent(clearsign.DescriptorFromABI(r), "", "  ")
		data = append(data, '\n')
	case cmd == "gen":
		data, err = codegen.Generate(r, codegen.Options{Package: *pkgName})
	}
	if err != nil {
		return err
	}
	return write(*out, data)
}

// runDecode prints the plain-language preview of a transaction.
// Exit status 3 means the preview carries a danger warning, so scripts can
// refuse to sign automatically.
func runDecode(args []string) error {
	fs := flag.NewFlagSet("decode", flag.ContinueOnError)
	regDir := fs.String("registry", "", "extra directory of descriptor JSON files (built-in ones and ./registry are always loaded)")
	asJSON := fs.Bool("json", false, "print the preview as JSON")
	// Allow flags after the file name too.
	var file string
	if len(args) > 0 && (args[0] == "-" || args[0][0] != '-') {
		file, args = args[0], args[1:]
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if file == "" && fs.NArg() > 0 {
		file = fs.Arg(0)
	}
	if file == "" {
		return errors.New("decode needs a transaction file, or - for stdin")
	}
	var data []byte
	var err error
	if file == "-" {
		data, err = io.ReadAll(os.Stdin)
	} else {
		data, err = os.ReadFile(file)
	}
	if err != nil {
		return err
	}
	reg, err := decodeRegistry(*regDir)
	if err != nil {
		return err
	}
	p, err := clearsign.Decode(data, reg)
	if err != nil {
		return err
	}
	if *asJSON {
		b, _ := json.MarshalIndent(p, "", "  ")
		fmt.Println(string(b))
	} else {
		fmt.Print(p.Text())
	}
	if p.MaxLevel() == clearsign.Danger {
		os.Exit(3)
	}
	return nil
}

func write(path string, data []byte) error {
	if path == "" {
		_, err := os.Stdout.Write(data)
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// decodeRegistry merges the descriptors decode uses: the ones built into
// scribe, then ./registry if it exists, then --registry (later ones win).
func decodeRegistry(dir string) (clearsign.Registry, error) {
	reg, err := clearsign.LoadRegistryFS(builtin.FS)
	if err != nil {
		return nil, err
	}
	for _, d := range []string{"registry", dir} {
		if d == "" {
			continue
		}
		if st, err := os.Stat(d); err != nil || !st.IsDir() {
			if d == dir {
				return nil, fmt.Errorf("--registry %s: not a folder", d)
			}
			continue
		}
		more, err := clearsign.LoadRegistry(d)
		if err != nil {
			return nil, err
		}
		reg = reg.Merge(more)
	}
	return reg, nil
}
