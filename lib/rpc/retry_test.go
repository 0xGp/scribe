package rpc

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/0xGp/scribe/lib/runtime"
)

// The Log a live Onyx node returns for a missing package (trimmed stack).
const liveMissingLog = "--= Error =--\nData: vm.InvalidPkgPathError{abciError:vm.abciError{}}\nMsg Traces:\n    0  /gnoroot/gno.land/pkg/sdk/vm/errors.go:89 - package not found: gno.land/r/missing\nStack Trace:\n    0  /gnoroot/tm2/pkg/errors/errors.go:93\n    1  /gnoroot/gno.land/pkg/sdk/vm/errors.go:89\n--= /Error =--\n"

func missingAnswer(w io.Writer) {
	b, _ := json.Marshal(liveMissingLog)
	io.WriteString(w, `{"result":{"response":{"ResponseBase":{"Error":{"@type":"/vm.InvalidPkgPathError"},"Data":null,"Log":`+string(b)+`}}}}`)
}

// B5: a node refusal is one readable line; the full log stays available.
func TestQueryErrorIsShort(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { missingAnswer(w) }))
	defer srv.Close()
	_, err := New(srv.URL).QueryFuncs("gno.land/r/missing")
	want := "rpc: query vm/qfuncs failed: package not found: gno.land/r/missing"
	if err == nil || err.Error() != want {
		t.Fatalf("got %q, want %q", err, want)
	}
	var qe *QueryError
	if !errors.As(err, &qe) || qe.Path != "vm/qfuncs" || !strings.Contains(qe.Log, "Stack Trace") {
		t.Fatalf("full log not kept: %+v", qe)
	}
}

func TestShortLog(t *testing.T) {
	cases := map[string]string{
		liveMissingLog:           "package not found: gno.land/r/missing",
		"package not found":      "package not found",
		"\n\nfirst line\nsecond": "first line",
		"--= Error =--\nData: insufficient fee error\nMsg Traces:\n    0  gno/tm2/pkg/std/errors.go:137 - insufficient fees; got: {Gas-Wanted: 20000000, Gas-Fee 10000ugnot}\n": "insufficient fees; got: {Gas-Wanted: 20000000, Gas-Fee 10000ugnot}",
		"--= Error =--\nData: something odd\n--= /Error =--": "something odd",
		"": "(no log)",
		"--= Error =--\nMsg Traces:\n    0  /gnoroot/tm2/pkg/errors/errors.go:103 - VM panic: gno.land/r/x:0:0: name Nope not declared:\n--- preprocess stack ---\n": "VM panic: gno.land/r/x:0:0: name Nope not declared",
	}
	for in, want := range cases {
		if got := shortLog(in); got != want {
			t.Errorf("shortLog(%q) = %q, want %q", in, got, want)
		}
	}
}

// slowNode answers after delay for the first `slow` requests, then at once.
func slowNode(slow int32, delay time.Duration, answer func(io.Writer)) (*httptest.Server, *int32) {
	var n int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&n, 1) <= slow {
			time.Sleep(delay)
		}
		answer(w)
	}))
	return srv, &n
}

func fastClient(url string) *Client {
	c := New(url)
	c.HTTP.Timeout = 50 * time.Millisecond
	return c
}

func funcsAnswer(w io.Writer) {
	io.WriteString(w, `{"result":{"response":{"ResponseBase":{"Error":null,"Data":"W10=","Log":""}}}}`)
}

// B2: one slow answer is retried.
func TestRetryOnTimeout(t *testing.T) {
	srv, n := slowNode(1, 200*time.Millisecond, funcsAnswer)
	defer srv.Close()
	b, err := fastClient(srv.URL).QueryFuncs("gno.land/r/x")
	if err != nil || string(b) != "[]" {
		t.Fatalf("got %q, %v", b, err)
	}
	if got := atomic.LoadInt32(n); got != 2 {
		t.Fatalf("requests = %d, want 2", got)
	}
}

func TestRetriesRunOut(t *testing.T) {
	srv, n := slowNode(10, 200*time.Millisecond, funcsAnswer)
	defer srv.Close()
	_, err := fastClient(srv.URL).QueryFuncs("gno.land/r/x")
	if err == nil || !strings.Contains(err.Error(), "timed out after 2 tries") {
		t.Fatalf("got %v", err)
	}
	if got := atomic.LoadInt32(n); got != 2 {
		t.Fatalf("requests = %d, want 2 (1 retry)", got)
	}
}

// A refusal is an answer, not a network problem: never retried.
func TestNoRetryOnRefusal(t *testing.T) {
	srv, n := slowNode(0, 0, missingAnswer)
	defer srv.Close()
	if _, err := fastClient(srv.URL).QueryFuncs("gno.land/r/missing"); err == nil {
		t.Fatal("want error")
	}
	if got := atomic.LoadInt32(n); got != 1 {
		t.Fatalf("requests = %d, want 1", got)
	}
}

func TestBatchRetryOnTimeout(t *testing.T) {
	srv, n := slowNode(1, 200*time.Millisecond, func(w io.Writer) {
		io.WriteString(w, `[{"id":"0","result":{"response":{"ResponseBase":{"Error":null,"Data":"KDEgaW50KQ==","Log":""}}}}]`)
	})
	defer srv.Close()
	res, err := fastClient(srv.URL).QEvalMany([]runtime.Query{{PkgPath: "gno.land/r/x", Expr: "One()"}})
	if err != nil || len(res) != 1 || res[0].Err != nil || res[0].Value != "(1 int)" {
		t.Fatalf("got %+v, %v", res, err)
	}
	if got := atomic.LoadInt32(n); got != 2 {
		t.Fatalf("requests = %d, want 2", got)
	}
}

// Onyx's gateway sometimes answers "502 Bad Gateway" as HTML (2026-12-12).
func gatewayNode(bad int32, status int) (*httptest.Server, *int32) {
	var n int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&n, 1) <= bad {
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(status)
			io.WriteString(w, "<html><body><h1>502 Bad Gateway</h1></body></html>")
			return
		}
		funcsAnswer(w)
	}))
	return srv, &n
}

func TestRetryOnBadGateway(t *testing.T) {
	retryDelay = 0
	srv, n := gatewayNode(1, http.StatusBadGateway)
	defer srv.Close()
	b, err := New(srv.URL).QueryFuncs("gno.land/r/x")
	if err != nil || string(b) != "[]" {
		t.Fatalf("got %q, %v", b, err)
	}
	if got := atomic.LoadInt32(n); got != 2 {
		t.Fatalf("requests = %d, want 2", got)
	}
}

func TestBadGatewayRunsOut(t *testing.T) {
	retryDelay = 0
	srv, n := gatewayNode(10, http.StatusServiceUnavailable)
	defer srv.Close()
	_, err := New(srv.URL).QueryFuncs("gno.land/r/x")
	if err == nil || !strings.Contains(err.Error(), "HTTP 503") || strings.Contains(err.Error(), "invalid character") {
		t.Fatalf("want a clear HTTP 503 error, got %v", err)
	}
	if got := atomic.LoadInt32(n); got != 2 {
		t.Fatalf("requests = %d, want 2", got)
	}
}

// Other HTTP errors with a non-JSON body are reported, not retried.
func TestHTTPErrorNotJSON(t *testing.T) {
	srv, n := gatewayNode(10, http.StatusForbidden)
	defer srv.Close()
	_, err := New(srv.URL).QueryFuncs("gno.land/r/x")
	if err == nil || !strings.Contains(err.Error(), "HTTP 403") {
		t.Fatalf("got %v", err)
	}
	if got := atomic.LoadInt32(n); got != 1 {
		t.Fatalf("requests = %d, want 1", got)
	}
}
