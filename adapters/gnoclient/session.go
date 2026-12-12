package gnoclient

// Session-signed transactions. Status: NOT VERIFIED. Written against
// tm2/pkg/std (gno commit a9d308e), not compiled in the environment it was
// written in. Run `go mod tidy && go build ./...` here first.

import (
	"encoding/base64"
	"fmt"

	"github.com/0xGp/scribe/lib/runtime"
	"github.com/0xGp/scribe/lib/session"

	"github.com/gnolang/gno/gno.land/pkg/gnoclient"
	"github.com/gnolang/gno/tm2/pkg/amino"
	"github.com/gnolang/gno/tm2/pkg/crypto"
	"github.com/gnolang/gno/tm2/pkg/crypto/ed25519"
	"github.com/gnolang/gno/tm2/pkg/std"
)

// SessionTx builds the std.Tx for calls made by master through a session
// key, signed with sig (from session.Key.GuardedSign over the same calls,
// fee and memo). The result is ready for amino binary encoding and
// broadcast_tx_commit.
//
// Errors: a call does not convert, or the signature's key or session
// address does not parse.
func SessionTx(cfg gnoclient.BaseTxCfg, master crypto.Address, sig session.Signature, calls ...runtime.Call) (*std.Tx, error) {
	msgs, err := toMsgs(master, calls)
	if err != nil {
		return nil, err
	}
	tx, err := gnoclient.NewCallTx(cfg, msgs...)
	if err != nil {
		return nil, err
	}
	pub, err := base64.StdEncoding.DecodeString(fmt.Sprint(sig.PubKey["value"]))
	if err != nil || len(pub) != 32 {
		return nil, fmt.Errorf("scribe: session public key: %v", err)
	}
	var pk ed25519.PubKeyEd25519
	copy(pk[:], pub)
	raw, err := base64.StdEncoding.DecodeString(sig.Signature)
	if err != nil {
		return nil, fmt.Errorf("scribe: session signature: %w", err)
	}
	sessionAddr, err := crypto.AddressFromBech32(sig.SessionAddr)
	if err != nil {
		return nil, fmt.Errorf("scribe: session address: %w", err)
	}
	tx.Signatures = []std.Signature{{PubKey: pk, Signature: raw, SessionAddr: sessionAddr}}
	return tx, nil
}

// EncodeTx returns the amino binary bytes to broadcast.
func EncodeTx(tx *std.Tx) ([]byte, error) { return amino.Marshal(tx) }

// TODO(Mon 14 Dec): broadcast EncodeTx's bytes with the node client's
// BroadcastTxCommit, and add a test against gnodev that a session-signed
// Order succeeds and an out-of-scope call is refused by the chain.
