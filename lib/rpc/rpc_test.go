package rpc

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/0xGp/scribe/lib/runtime"
)

// The fake node answers in the tm2 ResultABCIQuery shape:
// result.response.ResponseBase.{Error,Data,Log}.
func TestQueryFuncs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var req struct {
			Method string
			Params struct{ Path, Data string }
		}
		json.Unmarshal(body, &req)
		data, _ := base64.StdEncoding.DecodeString(req.Params.Data)
		if req.Method != "abci_query" || req.Params.Path != "vm/qfuncs" || string(data) != "gno.land/r/x" {
			http.Error(w, "bad request: "+string(body), 400)
			return
		}
		answer := base64.StdEncoding.EncodeToString([]byte(`[{"FuncName":"Ping"}]`))
		io.WriteString(w, `{"jsonrpc":"2.0","id":"scribe","result":{"response":{"ResponseBase":{"Error":null,"Data":"`+answer+`","Events":null,"Log":"","Info":""},"Key":null,"Value":null,"Proof":null,"Height":"0"}}}`)
	}))
	defer srv.Close()
	got, err := New(srv.URL).QueryFuncs("gno.land/r/x")
	if err != nil || string(got) != `[{"FuncName":"Ping"}]` {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestQueryError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"result":{"response":{"ResponseBase":{"Error":{"@type":"/vm.InvalidPkgPathError"},"Data":null,"Log":"package not found"}}}}`)
	}))
	defer srv.Close()
	_, err := New(srv.URL).QueryFuncs("gno.land/r/missing")
	if err == nil || !strings.Contains(err.Error(), "package not found") {
		t.Fatalf("want query error, got %v", err)
	}
}

// The fake node answers a JSON-RPC batch out of order, with one failed query.
func TestQEvalMany(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var reqs []struct {
			ID     string
			Params struct{ Path, Data string }
		}
		if err := json.NewDecoder(r.Body).Decode(&reqs); err != nil || len(reqs) != 2 {
			http.Error(w, "want a batch of 2", 400)
			return
		}
		ok := base64.StdEncoding.EncodeToString([]byte("(42 int64)"))
		io.WriteString(w, `[{"jsonrpc":"2.0","id":"1","result":{"response":{"ResponseBase":{"Error":{"@type":"/vm.x"},"Data":null,"Log":"unknown func"}}}},`+
			`{"jsonrpc":"2.0","id":"0","result":{"response":{"ResponseBase":{"Error":null,"Data":"`+ok+`","Log":""}}}}]`)
	}))
	defer srv.Close()
	res, err := New(srv.URL).QEvalMany([]runtime.Query{
		{PkgPath: "gno.land/r/a/b", Expr: `TabOf("g1x")`},
		{PkgPath: "gno.land/r/a/b", Expr: "Nope()"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res[0].Value != "(42 int64)" || res[0].Err != nil {
		t.Fatalf("first: %+v", res[0])
	}
	if res[1].Err == nil || !strings.Contains(res[1].Err.Error(), "unknown func") {
		t.Fatalf("second should fail alone: %+v", res[1])
	}
}
