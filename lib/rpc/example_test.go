package rpc_test

import (
	"encoding/base64"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"

	"github.com/0xGp/scribe/lib/rpc"
	"github.com/0xGp/scribe/lib/runtime"
)

// Read many values in one request (multicall). Against a real node, pass its
// RPC URL, e.g. https://rpc.latest.testnets.gno.land:443.
func ExampleClient_QEvalMany() {
	node := fakeNode() // stands in for a Gno node in this example
	defer node.Close()

	res, err := rpc.New(node.URL).QEvalMany([]runtime.Query{
		{PkgPath: "gno.land/r/me/tavernbank", Expr: `TabOf("g1alice")`},
		{PkgPath: "gno.land/r/me/tavernbank", Expr: `TabOf("g1bob")`},
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, r := range res {
		fmt.Println(r.Query.Expr, "=>", r.Value)
	}
	// Output:
	// TabOf("g1alice") => (450 int64)
	// TabOf("g1bob") => (900 int64)
}

func fakeNode() *httptest.Server {
	answer := func(id, v string) string {
		return `{"jsonrpc":"2.0","id":"` + id + `","result":{"response":{"ResponseBase":{"Error":null,"Data":"` +
			base64.StdEncoding.EncodeToString([]byte(v)) + `","Log":""}}}}`
	}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "["+answer("0", "(450 int64)")+","+answer("1", "(900 int64)")+"]")
	}))
}
