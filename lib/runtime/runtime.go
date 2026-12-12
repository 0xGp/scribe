// Package runtime is the small, dependency-free layer that generated
// clients build on. A generated method returns a Call (a transaction message
// to sign) or a Query (a read-only vm/qeval expression). Turning a Call into
// a signed transaction is left to an adapter, such as adapters/gnoclient,
// so that this module stays free of the gno dependency tree.
package runtime

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
)

// Call is one MsgCall: a call to a crossing function of a realm.
// Its fields map one-to-one to vm.MsgCall.
type Call struct {
	PkgPath string   `json:"pkg_path"`
	Func    string   `json:"func"`
	Args    []string `json:"args,omitempty"`
	Send    string   `json:"send,omitempty"`        // coins sent with the call, e.g. "1000000ugnot"
	MaxDep  string   `json:"max_deposit,omitempty"` // storage deposit cap, e.g. "500000ugnot"
}

// CallOpt changes a Call before it is returned, e.g. to attach coins.
type CallOpt func(*Call)

// WithSend attaches coins to the call, e.g. WithSend("1000000ugnot").
func WithSend(coins string) CallOpt { return func(c *Call) { c.Send = coins } }

// WithMaxDeposit caps the storage deposit the call may take.
func WithMaxDeposit(coins string) CallOpt { return func(c *Call) { c.MaxDep = coins } }

// Apply runs opts on c and returns it.
func (c Call) Apply(opts ...CallOpt) Call {
	for _, o := range opts {
		o(&c)
	}
	return c
}

// Msg returns the call as the amino JSON message a Gno transaction carries,
// with "@type": "/vm.m_call". Caller is the signer's address.
// The output can be fed to clearsign.Decode for a preview before signing.
// "args" is left out when empty, as amino does (omitempty), so the message
// produces the same sign bytes as the chain.
func (c Call) Msg(caller Address) map[string]any {
	m := map[string]any{
		"@type":       "/vm.m_call",
		"caller":      string(caller),
		"send":        c.Send,
		"max_deposit": c.MaxDep,
		"pkg_path":    c.PkgPath,
		"func":        c.Func,
	}
	if len(c.Args) > 0 {
		m["args"] = c.Args
	}
	return m
}

// Query is a read-only call answered by the vm/qeval query, e.g.
// BalanceOf("g1...").
type Query struct {
	PkgPath string `json:"pkg_path"`
	Expr    string `json:"expr"`
}

// String returns "pkgpath.Expr", the form `gnokey query vm/qeval` takes.
func (q Query) String() string { return q.PkgPath + "." + q.Expr }

// Address is a Gno bech32 address, e.g. g1...
type Address string

// Validate checks the address looks like a Gno user or realm address:
// prefix g1 and 40 characters. It does not verify the bech32 checksum.
func (a Address) Validate() error {
	s := string(a)
	if !strings.HasPrefix(s, "g1") || len(s) != 40 {
		return fmt.Errorf("runtime: %q is not a gno address (want g1 + 38 chars)", s)
	}
	return nil
}

// Encoders turn Go values into the string arguments MsgCall expects.
// Numbers use canonical decimal form, which the chain enforces.

// String encodes a string argument (passed as is).
func String(v string) string { return v }

// Bool encodes a bool as "true" or "false".
func Bool(v bool) string { return strconv.FormatBool(v) }

// Int64 encodes any signed integer.
func Int64(v int64) string { return strconv.FormatInt(v, 10) }

// Uint64 encodes any unsigned integer.
func Uint64(v uint64) string { return strconv.FormatUint(v, 10) }

// Float64 encodes a float in shortest round-trip form.
func Float64(v float64) string { return strconv.FormatFloat(v, 'g', -1, 64) }

// Bytes encodes []byte and [N]byte as standard base64.
func Bytes(v []byte) string { return base64.StdEncoding.EncodeToString(v) }

// EncodeAddress encodes an address argument.
func EncodeAddress(v Address) string { return string(v) }

// Literal returns v as a Gno source literal, for building Query expressions.
func Literal(v any) string {
	switch x := v.(type) {
	case string:
		return strconv.Quote(x)
	case Address:
		return strconv.Quote(string(x))
	case []byte:
		return fmt.Sprintf("[]byte(%s)", strconv.Quote(string(x)))
	case bool:
		return strconv.FormatBool(x)
	case float32, float64:
		return fmt.Sprintf("%v", x)
	default:
		return fmt.Sprintf("%d", x)
	}
}
