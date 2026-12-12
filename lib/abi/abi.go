// Package abi describes the public interface of a Gno realm: its exported
// functions, their parameters, and whether a transaction can call them.
//
// It plays the role an ABI plays on Ethereum. Gno has no ABI file, so the
// interface is read either from the chain (the vm/qfuncs query) or from the
// realm's .gno source files.
package abi

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Realm is the interface of one Gno realm.
type Realm struct {
	PkgPath string `json:"pkg_path"`      // e.g. gno.land/r/demo/defi/foo20
	Doc     string `json:"doc,omitempty"` // package doc comment, when read from source
	Funcs   []Func `json:"funcs"`         // exported top-level functions, sorted by name
	Source  string `json:"source"`        // "qfuncs" or "source"
}

// Func is one exported top-level function of a realm.
type Func struct {
	Name     string  `json:"name"`
	Doc      string  `json:"doc,omitempty"` // doc comment, when read from source
	Params   []Param `json:"params"`        // without the leading `cur realm`
	Results  []Param `json:"results,omitempty"`
	Crossing bool    `json:"crossing"` // first param is `realm`: callable by MsgCall
}

// Param is a named, typed parameter or result.
type Param struct {
	Name string `json:"name"`
	Type string `json:"type"` // Gno type as written, e.g. "address", "int64", "[]byte"
}

// Callable reports whether a transaction (MsgCall) can call f.
// Gno only allows MsgCall on crossing functions; the rest are read with
// vm/qeval.
func (f Func) Callable() bool { return f.Crossing }

// Func returns the function with the given name.
func (r Realm) Func(name string) (Func, bool) {
	for _, f := range r.Funcs {
		if f.Name == name {
			return f, true
		}
	}
	return Func{}, false
}

// qfuncsEntry mirrors vm.FunctionSignature as returned by vm/qfuncs.
type qfuncsEntry struct {
	FuncName string
	Params   []struct{ Name, Type, Value string }
	Results  []struct{ Name, Type, Value string }
}

// FromQFuncs builds a Realm from the JSON answer of the vm/qfuncs query.
//
// Input: the realm path and the raw JSON bytes.
// Output: the Realm, functions sorted by name.
// Errors: the JSON is not a list of function signatures.
func FromQFuncs(pkgPath string, data []byte) (Realm, error) {
	var entries []qfuncsEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return Realm{}, fmt.Errorf("abi: parse qfuncs JSON: %w", err)
	}
	r := Realm{PkgPath: pkgPath, Source: "qfuncs"}
	for _, e := range entries {
		if e.FuncName == "" {
			return Realm{}, errors.New("abi: qfuncs entry without FuncName")
		}
		f := Func{Name: e.FuncName}
		for i, p := range e.Params {
			if i == 0 && IsRealmType(p.Type) {
				f.Crossing = true
				continue
			}
			f.Params = append(f.Params, Param{Name: p.Name, Type: p.Type})
		}
		for _, p := range e.Results {
			f.Results = append(f.Results, Param{Name: p.Name, Type: p.Type})
		}
		r.Funcs = append(r.Funcs, f)
	}
	r.sort()
	return r, nil
}

// IsRealmType reports whether a Gno type string is the builtin `realm` type,
// which marks a crossing function when it is the first parameter.
//
// Source code says `realm`; older nodes say `.uverse.realm`; live nodes
// (gno v1.8, Onyx) spell out its sealed interface:
// `interface {.seal func(); Address func() .uverse.address; ...}`.
// Only the builtin can have the `.seal` method (a leading dot is not a
// legal Go/Gno identifier), so `.seal` plus a `.uverse.realm` method is
// the realm interface and nothing a realm author could declare.
func IsRealmType(t string) bool {
	t = strings.TrimSpace(t)
	if t == "realm" || t == ".uverse.realm" {
		return true
	}
	return strings.HasPrefix(t, "interface {") &&
		strings.Contains(t, ".seal func()") &&
		strings.Contains(t, ".uverse.realm")
}

func (r *Realm) sort() {
	sort.Slice(r.Funcs, func(i, j int) bool { return r.Funcs[i].Name < r.Funcs[j].Name })
}
