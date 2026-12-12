package main

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/0xGp/scribe/lib/clearsign"
	"github.com/0xGp/scribe/lib/rpc"
	"github.com/0xGp/scribe/lib/runtime"
	"github.com/0xGp/scribe/lib/session"
)

// multiFlag collects a repeated flag such as --realm a --realm b.
type multiFlag []string

func (m *multiFlag) String() string     { return strings.Join(*m, ",") }
func (m *multiFlag) Set(v string) error { *m = append(*m, v); return nil }

// runSession handles `scribe session grant|sign|revoke`.
func runSession(args []string) error {
	if len(args) == 0 {
		return errors.New("session needs grant, sign or revoke")
	}
	switch args[0] {
	case "grant":
		return sessionGrant(args[1:])
	case "sign":
		return sessionSign(args[1:])
	case "revoke":
		return sessionRevoke(args[1:])
	}
	return fmt.Errorf("unknown session command %q", args[0])
}

// sessionGrant creates a session key, saves its seed to a file only the user
// can read, and prints the unsigned MsgCreateSession transaction plus its
// plain-language preview. The user signs that transaction once with their
// wallet (gnokey sign, or a browser wallet).
func sessionGrant(args []string) error {
	fs := flag.NewFlagSet("session grant", flag.ContinueOnError)
	creator := fs.String("creator", "", "your address (g1...)")
	var realms multiFlag
	fs.Var(&realms, "realm", "realm the session may call (repeatable)")
	limit := fs.String("limit", "", "spend limit, e.g. 2000000ugnot (empty: cannot spend, not even fees)")
	period := fs.Duration("period", 24*time.Hour, "spend limit resets every period (0: lifetime cap)")
	ttl := fs.Duration("ttl", session.DefaultTTL, "how long the session lives")
	bank := fs.Bool("bank-send", false, "also allow plain coin transfers")
	keyOut := fs.String("key-out", "session.key", "file to write the session key seed (hex, mode 0600)")
	fee := addFeeFlags(fs, grantGas)
	if err := fs.Parse(args); err != nil {
		return err
	}
	feeObj, err := fee.resolve()
	if err != nil {
		return err
	}
	if *limit == "" {
		*period = 0
		fmt.Fprintln(os.Stderr, "warning: no --limit: the session cannot pay network fees, so it cannot send transactions on a chain that charges fees")
	}
	key, err := session.NewKey()
	if err != nil {
		return err
	}
	msg, err := session.BuildGrant(*creator, key, session.Policy{
		Realms: realms, SpendLimit: *limit, SpendPeriod: *period, TTL: *ttl, BankSend: *bank,
	}, time.Now())
	if err != nil {
		return err
	}
	if err := os.WriteFile(*keyOut, []byte(hex.EncodeToString(key.Seed())+"\n"), 0o600); err != nil {
		return err
	}
	tx := map[string]any{"msg": []any{msg}, "fee": feeObj, "signatures": nil, "memo": ""}
	b, _ := json.MarshalIndent(tx, "", "  ")
	fmt.Println(string(b))
	p, err := clearsign.Decode(b, nil)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "\nSession key %s saved to %s\nThe user will see:\n\n%s", key.Address(), *keyOut, p.Text())
	return nil
}

// sessionSign signs a transaction with a saved session key, after checking
// every message against the session's permissions. Account number and
// sequence come from the chain (--rpc) or from flags.
func sessionSign(args []string) error {
	fs := flag.NewFlagSet("session sign", flag.ContinueOnError)
	keyFile := fs.String("key", "session.key", "session key seed file")
	master := fs.String("master", "", "the address that granted the session")
	rpcURL := fs.String("rpc", "", "node RPC, to read account number, sequence and permissions")
	chainID := fs.String("chain-id", "onyx-1", "chain ID")
	accNum := fs.Uint64("account-number", 0, "session account number (if no --rpc)")
	seq := fs.Uint64("sequence", 0, "session sequence (if no --rpc)")
	var allow multiFlag
	fs.Var(&allow, "allow", "session allow_paths entry (if no --rpc; repeatable)")
	sigOnly := fs.Bool("sig-only", false, "print only the session signature, not the signed transaction")
	addNetFlags(fs)
	var file string
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		file, args = args[0], args[1:]
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if file == "" {
		return errors.New("session sign needs a transaction file")
	}
	key, err := loadKey(*keyFile)
	if err != nil {
		return err
	}
	if *rpcURL != "" || netName != "" {
		net, err := resolveNetwork(*rpcURL, nil)
		if err != nil {
			return err
		}
		if net.ChainID != "" && !chainSet(fs) {
			*chainID = net.ChainID
		}
		raw, err := newRPC(net.RPC).QuerySessionAccount(*master, key.Address())
		if err != nil {
			return err
		}
		st, err := session.ParseAccount(raw)
		if err != nil {
			return err
		}
		*accNum, *seq = st.AccountNumber, st.Sequence
		if len(allow) == 0 {
			allow = st.AllowPaths
		}
	}
	if len(allow) == 0 {
		return errors.New("unknown session permissions: give --rpc or --allow")
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	var tx struct {
		Msg []map[string]any `json:"msg"`
		Fee struct {
			GasWanted json.Number `json:"gas_wanted"`
			GasFee    string      `json:"gas_fee"`
		} `json:"fee"`
		Memo string `json:"memo"`
	}
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.UseNumber()
	if err := dec.Decode(&tx); err != nil {
		return fmt.Errorf("read transaction: %w", err)
	}
	gas, err := tx.Fee.GasWanted.Int64()
	if err != nil {
		var s string
		if json.Unmarshal([]byte(`"`+tx.Fee.GasWanted.String()+`"`), &s) == nil {
			_, err = fmt.Sscan(s, &gas)
		}
		if err != nil {
			return fmt.Errorf("gas_wanted: %w", err)
		}
	}
	sig, err := key.GuardedSign(allow, session.SignDoc{
		ChainID: *chainID, AccountNumber: *accNum, Sequence: *seq,
		GasWanted: gas, GasFee: tx.Fee.GasFee, Msgs: tx.Msg, Memo: tx.Memo,
	})
	if err != nil {
		return err
	}
	if *sigOnly {
		b, _ := json.MarshalIndent(sig, "", "  ")
		fmt.Println(string(b))
		return nil
	}
	out, err := withSessionSignature(data, sig)
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return nil
}

// Gas defaults, measured on a gno v1.8.1 chain (2026-12-12): a grant used
// 1,359,112 gas and a revoke 934,733. The old 1M / 500k defaults ran out.
const (
	grantGas  = 2_000_000
	revokeGas = 1_500_000
)

// withSessionSignature returns the transaction data with its "signatures"
// set to the one session signature, ready for `gnokey broadcast`. The
// signature keeps its session_addr: without it the chain checks the
// signature against the master key and refuses it.
//
// Errors: data is not a JSON object.
func withSessionSignature(data []byte, sig session.Signature) ([]byte, error) {
	var tx map[string]json.RawMessage
	if err := json.Unmarshal(data, &tx); err != nil {
		return nil, fmt.Errorf("read transaction: %w", err)
	}
	s, err := json.Marshal([]session.Signature{sig})
	if err != nil {
		return nil, err
	}
	tx["signatures"] = s
	return json.MarshalIndent(tx, "", "  ")
}

// sessionRevoke prints the unsigned MsgRevokeSession for a saved key.
func sessionRevoke(args []string) error {
	fs := flag.NewFlagSet("session revoke", flag.ContinueOnError)
	keyFile := fs.String("key", "session.key", "session key seed file")
	creator := fs.String("creator", "", "the address that granted the session")
	fee := addFeeFlags(fs, revokeGas)
	if err := fs.Parse(args); err != nil {
		return err
	}
	feeObj, err := fee.resolve()
	if err != nil {
		return err
	}
	key, err := loadKey(*keyFile)
	if err != nil {
		return err
	}
	tx := map[string]any{"msg": []any{session.BuildRevoke(*creator, key)}, "fee": feeObj, "signatures": nil, "memo": ""}
	b, _ := json.MarshalIndent(tx, "", "  ")
	fmt.Println(string(b))
	return nil
}

// feeFlags are --gas-wanted, --gas-fee and --rpc for commands that print an
// unsigned transaction. With no --gas-fee, the fee is the chain's minimum
// for --gas-wanted plus session.DefaultFeeMargin, at the node's live gas
// price when --rpc is given, else at session.DefaultGasPrice (Onyx).
type feeFlags struct {
	gasWanted *int64
	gasFee    *string
	rpcURL    *string
}

func addFeeFlags(fs *flag.FlagSet, defaultGas int64) feeFlags {
	addNetFlags(fs)
	return feeFlags{
		gasWanted: fs.Int64("gas-wanted", defaultGas, "gas limit for the transaction"),
		gasFee:    fs.String("gas-fee", "", "fee to pay, e.g. 2000ugnot (default: chain minimum for --gas-wanted, plus 100%)"),
		rpcURL:    fs.String("rpc", "", "node RPC, to read the live gas price (optional)"),
	}
}

// resolve returns the transaction's fee object, and says on stderr how the
// fee was chosen, so the user sees what the transaction will cost.
func (f feeFlags) resolve() (map[string]any, error) {
	if *f.gasWanted <= 0 {
		return nil, fmt.Errorf("--gas-wanted must be positive, got %d", *f.gasWanted)
	}
	fee, source := *f.gasFee, "--gas-fee"
	if fee == "" {
		price, from := session.DefaultGasPrice, "default gas price (Onyx)"
		if *f.rpcURL != "" || netName != "" {
			net, err := resolveNetwork(*f.rpcURL, nil)
			if err != nil {
				return nil, err
			}
			raw, err := newRPC(net.RPC).QueryGasPrice()
			if err != nil {
				return nil, fmt.Errorf("read gas price: %w", err)
			}
			if price, err = session.ParseGasPrice(raw); err != nil {
				return nil, err
			}
			from = "node gas price"
		}
		var err error
		if fee, err = session.Fee(*f.gasWanted, price, session.DefaultFeeMargin); err != nil {
			return nil, err
		}
		source = fmt.Sprintf("%s %d%s per %d gas, plus %d%%", from, price.Amount, price.Denom, price.Gas, session.DefaultFeeMargin)
	}
	fmt.Fprintf(os.Stderr, "fee: %s for %d gas (%s)\n", fee, *f.gasWanted, source)
	return map[string]any{"gas_wanted": strconv.FormatInt(*f.gasWanted, 10), "gas_fee": fee}, nil
}

// chainSet reports whether --chain-id was given explicitly.
func chainSet(fs *flag.FlagSet) bool {
	set := false
	fs.Visit(func(f *flag.Flag) { set = set || f.Name == "chain-id" })
	return set
}

// parseInterspersed parses flags that may come before, between or after the
// positional arguments (Go's flag package stops at the first positional),
// so `multicall --rpc U --pkg P 'A()' -v` works. "--" ends the flags.
func parseInterspersed(fs *flag.FlagSet, args []string) ([]string, error) {
	var pos []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		args = fs.Args()
		if len(args) == 0 {
			return pos, nil
		}
		if args[0] == "--" {
			return append(pos, args[1:]...), nil
		}
		pos, args = append(pos, args[0]), args[1:]
	}
}

func loadKey(path string) (*session.Key, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	seed, err := hex.DecodeString(strings.TrimSpace(string(b)))
	if err != nil {
		return nil, fmt.Errorf("session key file: %w", err)
	}
	return session.KeyFromSeed(seed)
}

// runMulticall runs many read-only queries on one realm in one request:
// scribe multicall --rpc URL --pkg PATH 'TabOf("g1...")' 'Render("")'
func runMulticall(args []string) error {
	fs := flag.NewFlagSet("multicall", flag.ContinueOnError)
	rpcURL := fs.String("rpc", "", "node RPC URL")
	pkg := fs.String("pkg", "", "realm path")
	addNetFlags(fs)
	exprs, err := parseInterspersed(fs, args)
	if err != nil {
		return err
	}
	if *pkg == "" || len(exprs) == 0 {
		return errors.New("multicall needs --pkg and at least one expression (or: scribe read <pkg> 'Expr()')")
	}
	return readValues(*rpcURL, *pkg, exprs)
}

// runRead handles `scribe read <pkg> 'Expr()' ...`: multicall with the realm
// as the first argument.
func runRead(args []string) error {
	fs := flag.NewFlagSet("read", flag.ContinueOnError)
	rpcURL := fs.String("rpc", "", "node RPC URL (overrides --net)")
	addNetFlags(fs)
	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return err
	}
	if len(pos) < 2 {
		return errors.New("usage: scribe read <pkg> 'Expr()' ['Expr()' ...]   e.g. scribe read gno.land/r/gnoland/wugnot 'TotalSupply()'")
	}
	return readValues(*rpcURL, pos[0], pos[1:])
}

// readValues runs exprs on pkg in one batched request and prints each
// value or error.
func readValues(rpcFlag, pkg string, exprs []string) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	net, err := resolveNetwork(rpcFlag, cfg)
	if err != nil {
		return err
	}
	qs := make([]runtime.Query, len(exprs))
	for i, e := range exprs {
		qs[i] = runtime.Query{PkgPath: pkg, Expr: e}
	}
	res, err := newRPC(net.RPC).QEvalMany(qs)
	if err != nil {
		return err
	}
	for _, r := range res {
		if r.Err != nil {
			fmt.Printf("%s\n  error: %v\n", r.Query.Expr, r.Err)
			var qe *rpc.QueryError
			if verbose && errors.As(r.Err, &qe) {
				fmt.Printf("  node answer:\n    %s\n", strings.ReplaceAll(strings.TrimRight(qe.Log, "\n"), "\n", "\n    "))
			}
		} else {
			fmt.Printf("%s\n  %s\n", r.Query.Expr, strings.TrimSpace(r.Value))
		}
	}
	return nil
}
