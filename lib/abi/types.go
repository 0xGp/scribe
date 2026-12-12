package abi

import (
	"fmt"
	"regexp"
)

// GoType says how a Gno parameter type appears in a generated Go client and
// which runtime encoder turns a Go value into the MsgCall string argument.
type GoType struct {
	Go      string // Go type in generated code, e.g. "int64", "runtime.Address"
	Encoder string // runtime function that encodes it, e.g. "runtime.Int64"
}

var byteArray = regexp.MustCompile(`^\[(\d+)\]byte$`)

// MapType maps a Gno parameter type to its Go client type.
//
// The supported set follows what MsgCall accepts (vm convertArgToGno):
// bool, the sized and unsized ints and uints, float32/float64, string,
// address, []byte and [N]byte.
//
// Errors: the type cannot be passed as a MsgCall argument (structs,
// pointers, maps, other slices, interfaces). Callers should skip such
// functions or expose them through MsgRun instead.
func MapType(gnoType string) (GoType, error) {
	switch gnoType {
	case "bool":
		return GoType{"bool", "runtime.Bool"}, nil
	case "string":
		return GoType{"string", "runtime.String"}, nil
	case "address", "std.Address":
		return GoType{"runtime.Address", "runtime.EncodeAddress"}, nil
	case "int", "int64":
		return GoType{"int64", "runtime.Int64"}, nil
	case "int8", "int16", "int32":
		return GoType{gnoType, "runtime.Int64"}, nil // widened in the encoder call
	case "uint", "uint64":
		return GoType{"uint64", "runtime.Uint64"}, nil
	case "uint8", "uint16", "uint32", "byte":
		return GoType{gnoType, "runtime.Uint64"}, nil
	case "float32", "float64":
		return GoType{"float64", "runtime.Float64"}, nil
	case "[]byte", "[]uint8":
		return GoType{"[]byte", "runtime.Bytes"}, nil
	}
	if byteArray.MatchString(gnoType) {
		return GoType{"[]byte", "runtime.Bytes"}, nil
	}
	return GoType{}, fmt.Errorf("abi: type %q cannot be passed to MsgCall", gnoType)
}

// Supported reports whether every parameter of f can be encoded.
// It returns the first unsupported type, if any.
func (f Func) Supported() (bool, string) {
	for _, p := range f.Params {
		if _, err := MapType(p.Type); err != nil {
			return false, p.Type
		}
	}
	return true, ""
}
