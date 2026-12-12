package clearsign

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/0xGp/scribe/lib/abi"
)

// Descriptor tells a wallet how to show calls to one realm in plain words.
// It is modelled on ERC-7730 (clear-signing metadata for Ethereum contracts):
// the realm's author or a curator writes it once, and every wallet that reads
// it can show "Send 1,000 FOO to g1abc…" instead of raw arguments.
type Descriptor struct {
	PkgPath   string                `json:"pkg_path"`
	Name      string                `json:"name"`                // e.g. "Foo token"
	Verified  bool                  `json:"verified"`            // reviewed by a curator, not just generated
	Addresses map[string]string     `json:"addresses,omitempty"` // known address → label
	Functions map[string]FuncFormat `json:"functions"`
}

// FuncFormat describes one function.
type FuncFormat struct {
	Intent string        `json:"intent"`         // template, e.g. "Send {amount} to {to}"
	Risk   string        `json:"risk,omitempty"` // "", "approval", "admin", "irreversible"
	Params []ParamFormat `json:"params"`         // in argument order
}

// ParamFormat describes how to show one argument.
type ParamFormat struct {
	Name     string `json:"name"`
	Label    string `json:"label"`
	Format   string `json:"format,omitempty"`   // raw | address | amount | bool | timestamp
	Decimals int    `json:"decimals,omitempty"` // for amount
	Symbol   string `json:"symbol,omitempty"`   // for amount
}

// Registry holds descriptors by realm path.
type Registry map[string]Descriptor

// LoadRegistryFS reads every *.json descriptor at the root of fsys, e.g.
// the descriptors embedded in the scribe binary (package registry).
//
// Errors: a file cannot be read or is not a descriptor.
func LoadRegistryFS(fsys fs.FS) (Registry, error) {
	reg := Registry{}
	files, err := fs.Glob(fsys, "*.json")
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		b, err := fs.ReadFile(fsys, f)
		if err != nil {
			return nil, err
		}
		if err := reg.add(f, b); err != nil {
			return nil, err
		}
	}
	return reg, nil
}

// Merge returns a registry with r's descriptors, overridden by other's for
// the same realm (a project's own descriptors win over built-in ones).
func (r Registry) Merge(other Registry) Registry {
	out := Registry{}
	for k, v := range r {
		out[k] = v
	}
	for k, v := range other {
		out[k] = v
	}
	return out
}

// add parses one descriptor file into r.
func (r Registry) add(name string, b []byte) error {
	var d Descriptor
	if err := json.Unmarshal(b, &d); err != nil {
		return fmt.Errorf("clearsign: %s: %w", filepath.Base(name), err)
	}
	if d.PkgPath == "" {
		return fmt.Errorf("clearsign: %s: missing pkg_path", filepath.Base(name))
	}
	r[d.PkgPath] = d
	return nil
}

// LoadRegistry reads every *.json descriptor in dir.
//
// Errors: a file cannot be read or is not a descriptor.
func LoadRegistry(dir string) (Registry, error) {
	reg := Registry{}
	if dir == "" {
		return reg, nil
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		if err := reg.add(f, b); err != nil {
			return nil, err
		}
	}
	return reg, nil
}

// DescriptorFromABI writes a starter descriptor from a realm's interface,
// using doc comments and parameter names. Its Verified field is false: a
// person should review the intents and set formats (amount decimals,
// symbols) before marking it verified.
func DescriptorFromABI(r abi.Realm) Descriptor {
	d := Descriptor{PkgPath: r.PkgPath, Name: lastElem(r.PkgPath), Functions: map[string]FuncFormat{}}
	for _, f := range r.Funcs {
		if !f.Crossing {
			continue // only callable functions can appear in a transaction
		}
		ff := FuncFormat{}
		var parts []string
		for _, p := range f.Params {
			pf := ParamFormat{Name: p.Name, Label: humanize(p.Name), Format: "raw"}
			switch p.Type {
			case "address", "std.Address":
				pf.Format = "address"
			case "bool":
				pf.Format = "bool"
			}
			ff.Params = append(ff.Params, pf)
			parts = append(parts, fmt.Sprintf("%s {%s}", strings.ToLower(pf.Label), p.Name))
		}
		ff.Intent = humanize(f.Name)
		if len(parts) > 0 {
			ff.Intent += ": " + strings.Join(parts, ", ")
		}
		lname := strings.ToLower(f.Name)
		switch {
		case strings.Contains(lname, "approve"):
			ff.Risk = "approval"
		case strings.Contains(lname, "burn"), strings.Contains(lname, "delete"):
			ff.Risk = "irreversible"
		case strings.HasPrefix(lname, "set"), strings.Contains(lname, "owner"), strings.Contains(lname, "admin"), strings.Contains(lname, "mint"):
			ff.Risk = "admin"
		}
		d.Functions[f.Name] = ff
	}
	return d
}

// humanize turns "TransferFrom" or "spend_limit" into "Transfer from" / "Spend limit".
func humanize(s string) string {
	var b strings.Builder
	for i, r := range s {
		if r == '_' {
			b.WriteByte(' ')
			continue
		}
		if i > 0 && r >= 'A' && r <= 'Z' && s[i-1] >= 'a' && s[i-1] <= 'z' {
			b.WriteByte(' ')
			r = r - 'A' + 'a'
		}
		b.WriteRune(r)
	}
	out := b.String()
	if out == "" {
		return s
	}
	return strings.ToUpper(out[:1]) + out[1:]
}

func lastElem(p string) string {
	parts := strings.Split(p, "/")
	return parts[len(parts)-1]
}
