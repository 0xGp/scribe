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

	"github.com/0xGp/scribe/lib/abi"
	"github.com/0xGp/scribe/lib/clearsign"
	"github.com/0xGp/scribe/lib/codegen"
	"github.com/0xGp/scribe/lib/rpc"
)

const usage = `scribe: typed clients and clear signing for Gno realms

Usage:
  scribe abi        --src DIR | --funcs FILE | --rpc URL --pkg PATH
  scribe gen        (same inputs) [--out FILE] [--package NAME]
  scribe descriptor (same inputs) [--out FILE]
  scribe decode     TX.json|- [--registry DIR] [--json]
  scribe session grant  --creator ADDR --realm PATH [--realm ...] [--limit COINS] [--period 24h] [--ttl 24h] [--key-out FILE]
  scribe session sign   TX.json --key FILE (--rpc URL --master ADDR | --account-number N --sequence N --allow ENTRY)
  scribe session revoke --creator ADDR --key FILE
  scribe multicall      --rpc URL --pkg PATH EXPR [EXPR ...]

Commands that talk to a node also take --timeout 30s and -v (full node errors).
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "abi", "gen", "descriptor":
		err = runRealmCmd(os.Args[1], os.Args[2:])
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

// addNetFlags adds --timeout and -v (full node errors) to a command.
func addNetFlags(fs *flag.FlagSet) {
	fs.DurationVar(&rpcTimeout, "timeout", rpc.DefaultTimeout, "how long one node request may take (retried once on timeout)")
	fs.BoolVar(&verbose, "v", false, "print the node's full answer when a query fails")
}

// newRPC returns a node client that uses --timeout.
func newRPC(url string) *rpc.Client {
	c := rpc.New(url)
	c.HTTP.Timeout = rpcTimeout
	return c
}

// runRealmCmd loads a realm interface from one of three sources and prints
// it, generates a client, or generates a descriptor.
func runRealmCmd(cmd string, args []string) error {
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	src := fs.String("src", "", "realm source directory (.gno files)")
	funcs := fs.String("funcs", "", "file with vm/qfuncs JSON")
	rpcURL := fs.String("rpc", "", "node RPC URL to query vm/qfuncs")
	pkg := fs.String("pkg", "", "realm path, e.g. gno.land/r/demo/defi/foo20")
	out := fs.String("out", "", "output file (default stdout)")
	pkgName := fs.String("package", "", "Go package name for gen")
	addNetFlags(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	r, err := loadRealm(*src, *funcs, *rpcURL, *pkg)
	if err != nil {
		return err
	}
	var data []byte
	switch cmd {
	case "abi":
		data, err = json.MarshalIndent(r, "", "  ")
	case "descriptor":
		data, err = json.MarshalIndent(clearsign.DescriptorFromABI(r), "", "  ")
	case "gen":
		data, err = codegen.Generate(r, codegen.Options{Package: *pkgName})
	}
	if err != nil {
		return err
	}
	if cmd != "gen" {
		data = append(data, '\n')
	}
	return write(*out, data)
}

func loadRealm(src, funcs, rpcURL, pkg string) (abi.Realm, error) {
	switch {
	case src != "":
		return abi.FromSource(src, pkg)
	case funcs != "":
		if pkg == "" {
			return abi.Realm{}, errors.New("--funcs needs --pkg")
		}
		b, err := os.ReadFile(funcs)
		if err != nil {
			return abi.Realm{}, err
		}
		return abi.FromQFuncs(pkg, b)
	case rpcURL != "":
		if pkg == "" {
			return abi.Realm{}, errors.New("--rpc needs --pkg")
		}
		b, err := newRPC(rpcURL).QueryFuncs(pkg)
		if err != nil {
			return abi.Realm{}, err
		}
		return abi.FromQFuncs(pkg, b)
	}
	return abi.Realm{}, errors.New("give one of --src, --funcs or --rpc")
}

// runDecode prints the plain-language preview of a transaction.
// Exit status 3 means the preview carries a danger warning, so scripts can
// refuse to sign automatically.
func runDecode(args []string) error {
	fs := flag.NewFlagSet("decode", flag.ContinueOnError)
	regDir := fs.String("registry", "", "directory of descriptor JSON files")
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
	reg, err := clearsign.LoadRegistry(*regDir)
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
