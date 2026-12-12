// Package gnoclient connects scribe to gno's official Go client
// (gno.land/pkg/gnoclient): it turns generated runtime.Calls into vm.MsgCalls,
// previews the exact transaction with clear signing, and only signs and
// broadcasts once the preview is approved.
//
// Status: NOT VERIFIED. This file could not be compiled in the environment it
// was written in (the Go module mirror was unreachable). Run `go mod tidy &&
// go build ./...` in this folder first.
package gnoclient

import (
	"errors"
	"fmt"

	"github.com/0xGp/scribe/lib/clearsign"
	"github.com/0xGp/scribe/lib/runtime"

	"github.com/gnolang/gno/gno.land/pkg/gnoclient"
	"github.com/gnolang/gno/gno.land/pkg/sdk/vm"
	"github.com/gnolang/gno/tm2/pkg/amino"
	ctypes "github.com/gnolang/gno/tm2/pkg/bft/rpc/core/types"
	"github.com/gnolang/gno/tm2/pkg/crypto"
	"github.com/gnolang/gno/tm2/pkg/std"
)

// ErrRejected is returned when the confirm callback refuses the preview.
var ErrRejected = errors.New("scribe: transaction rejected after preview")

// ToMsgCall converts a generated call into a vm.MsgCall from caller.
//
// Errors: Send or MaxDep is not a valid coins string.
func ToMsgCall(caller crypto.Address, c runtime.Call) (vm.MsgCall, error) {
	msg := vm.MsgCall{Caller: caller, PkgPath: c.PkgPath, Func: c.Func, Args: c.Args}
	var err error
	if c.Send != "" {
		if msg.Send, err = std.ParseCoins(c.Send); err != nil {
			return msg, fmt.Errorf("scribe: send %q: %w", c.Send, err)
		}
	}
	if c.MaxDep != "" {
		if msg.MaxDeposit, err = std.ParseCoins(c.MaxDep); err != nil {
			return msg, fmt.Errorf("scribe: max deposit %q: %w", c.MaxDep, err)
		}
	}
	return msg, nil
}

// Preview builds the unsigned transaction exactly as gnoclient would and
// describes it in plain words.
func Preview(cfg gnoclient.BaseTxCfg, caller crypto.Address, reg clearsign.Registry, calls ...runtime.Call) (clearsign.Preview, error) {
	msgs, err := toMsgs(caller, calls)
	if err != nil {
		return clearsign.Preview{}, err
	}
	tx, err := gnoclient.NewCallTx(cfg, msgs...)
	if err != nil {
		return clearsign.Preview{}, err
	}
	bz, err := amino.MarshalJSON(tx)
	if err != nil {
		return clearsign.Preview{}, err
	}
	return clearsign.Decode(bz, reg)
}

// CallSafely previews the calls, asks confirm, and only then signs and
// broadcasts them in one transaction. A preview with a danger warning is
// still passed to confirm; the caller decides.
func CallSafely(c *gnoclient.Client, cfg gnoclient.BaseTxCfg, reg clearsign.Registry,
	confirm func(clearsign.Preview) bool, calls ...runtime.Call,
) (*ctypes.ResultBroadcastTxCommit, error) {
	info, err := c.Signer.Info()
	if err != nil {
		return nil, err
	}
	caller := info.GetAddress()
	p, err := Preview(cfg, caller, reg, calls...)
	if err != nil {
		return nil, err
	}
	if !confirm(p) {
		return nil, ErrRejected
	}
	msgs, err := toMsgs(caller, calls)
	if err != nil {
		return nil, err
	}
	return c.Call(cfg, msgs...)
}

func toMsgs(caller crypto.Address, calls []runtime.Call) ([]vm.MsgCall, error) {
	out := make([]vm.MsgCall, 0, len(calls))
	for _, call := range calls {
		m, err := ToMsgCall(caller, call)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}
