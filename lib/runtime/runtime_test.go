package runtime

import "testing"

func TestEncoders(t *testing.T) {
	cases := map[string]string{
		Int64(-5):               "-5",
		Uint64(7):               "7",
		Bool(true):              "true",
		Float64(0.5):            "0.5",
		Bytes([]byte("hi")):     "aGk=",
		Literal("a\"b"):         `"a\"b"`,
		Literal(Address("g1x")): `"g1x"`,
		Literal(int8(3)):        "3",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("got %q want %q", got, want)
		}
	}
}

func TestAddressValidate(t *testing.T) {
	if err := Address("g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5").Validate(); err != nil {
		t.Fatal(err)
	}
	if Address("0xabc").Validate() == nil {
		t.Fatal("ethereum address must be rejected")
	}
}

func TestMsgShape(t *testing.T) {
	m := Call{PkgPath: "gno.land/r/x", Func: "F"}.Msg("g1me")
	if m["@type"] != "/vm.m_call" || len(m["args"].([]string)) != 0 {
		t.Fatalf("msg: %v", m)
	}
}
