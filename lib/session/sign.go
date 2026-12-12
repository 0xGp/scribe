package session

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
)

// SignDoc is what a Gno signature covers (tm2/pkg/std/doc.go SignDoc).
// For a session signature, AccountNumber and Sequence are the session
// account's own, read with rpc.QuerySessionAccount.
type SignDoc struct {
	ChainID       string
	AccountNumber uint64
	Sequence      uint64
	GasWanted     int64
	GasFee        string           // one coin, e.g. "1000000ugnot"
	Msgs          []map[string]any // amino JSON messages
	Memo          string
}

var oneCoin = regexp.MustCompile(`^(\d+)([a-zA-Z/][a-zA-Z0-9/:._-]*)$`)

// SignBytes returns the exact bytes a Gno key signs.
//
// The chain builds them as amino JSON of the sign document, with the fee
// spelled {"amount":[{"denom","amount"}],"gas"} (the Ledger-compatible
// form), then sorts keys by Go's json.Unmarshal + json.Marshal round trip.
// This does the same with the standard library.
//
// Errors: invalid gas fee, or a message that does not encode.
//
// Status: matches the gno source; NOT VERIFIED against a signature made by
// gnokey yet (see test/features/session-kit.md row 4).
func SignBytes(d SignDoc) ([]byte, error) {
	m := oneCoin.FindStringSubmatch(d.GasFee)
	if m == nil {
		return nil, fmt.Errorf("session: gas fee %q is not one coin like 1000000ugnot", d.GasFee)
	}
	if len(d.Msgs) == 0 {
		return nil, errors.New("session: nothing to sign")
	}
	msgs := make([]any, len(d.Msgs))
	for i, msg := range d.Msgs {
		msgs[i] = normalize(msg)
	}
	payload := map[string]any{
		"chain_id":       d.ChainID,
		"account_number": strconv.FormatUint(d.AccountNumber, 10),
		"sequence":       strconv.FormatUint(d.Sequence, 10),
		"fee": map[string]any{
			"amount": []any{map[string]any{"denom": m[2], "amount": m[1]}},
			"gas":    strconv.FormatInt(d.GasWanted, 10),
		},
		"msgs": msgs,
		"memo": d.Memo,
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, err
	}
	return json.Marshal(v)
}

// normalize applies amino's omitempty rules that matter for sign bytes:
// MsgCall.args is omitempty, so an empty list must be left out.
func normalize(msg map[string]any) map[string]any {
	out := make(map[string]any, len(msg))
	for k, v := range msg {
		out[k] = v
	}
	if a, ok := out["args"]; ok {
		switch x := a.(type) {
		case []string:
			if len(x) == 0 {
				delete(out, "args")
			}
		case []any:
			if len(x) == 0 {
				delete(out, "args")
			}
		case nil:
			delete(out, "args")
		}
	}
	return out
}

// Signature is a session signature in amino JSON form (std.Signature with
// session_addr set), ready to put in a transaction's "signatures" list.
type Signature struct {
	PubKey      map[string]any `json:"pub_key"`
	Signature   string         `json:"signature"` // base64
	SessionAddr string         `json:"session_addr"`
}

// Sign signs the document with the session key.
//
// Errors: the sign bytes cannot be built.
func (k *Key) Sign(d SignDoc) (Signature, error) {
	bz, err := SignBytes(d)
	if err != nil {
		return Signature{}, err
	}
	return Signature{
		PubKey:      k.PubKeyJSON(),
		Signature:   base64.StdEncoding.EncodeToString(ed25519.Sign(k.priv, bz)),
		SessionAddr: k.Address(),
	}, nil
}

// Verify checks a signature made by Sign; used by tests and servers.
func Verify(pub []byte, d SignDoc, sig Signature) bool {
	bz, err := SignBytes(d)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return false
	}
	raw, err := base64.StdEncoding.DecodeString(sig.Signature)
	return err == nil && ed25519.Verify(pub, bz, raw)
}

// GuardedSign checks every message against the grant with Guard, then signs.
// This is the call a dApp should use.
func (k *Key) GuardedSign(allowPaths []string, d SignDoc) (Signature, error) {
	for _, msg := range d.Msgs {
		if err := Guard(allowPaths, msg); err != nil {
			return Signature{}, err
		}
	}
	return k.Sign(d)
}
