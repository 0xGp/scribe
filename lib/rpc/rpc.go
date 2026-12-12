// Package rpc is a minimal client for the Gno node queries the SDK needs.
// It uses only net/http so the SDK stays free of the gno dependency tree.
package rpc

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"
)

// Client talks JSON-RPC to a Gno node, e.g. https://rpc.latest.testnets.gno.land:443
type Client struct {
	URL     string
	HTTP    *http.Client
	Retries int // extra tries when the node does not answer in time
}

// DefaultTimeout is how long one request may take. Public testnet nodes
// sometimes take over 15 seconds to answer.
const DefaultTimeout = 30 * time.Second

// New returns a client with DefaultTimeout and one retry on timeout.
// Every query this package sends is read-only, so retrying is safe.
func New(url string) *Client {
	return &Client{URL: url, HTTP: &http.Client{Timeout: DefaultTimeout}, Retries: 1}
}

// retryDelay is the pause before retrying a gateway error (502/503/504).
var retryDelay = time.Second

// post sends one JSON-RPC body. It retries when the node does not answer in
// time or the gateway in front of it fails (HTTP 502/503/504), which public
// testnet nodes sometimes do. Every query here is read-only, so a retry is
// safe. A refusal is an answer, so it is never retried. Any other HTTP
// error with a non-JSON body is reported with its status.
func (c *Client) post(body []byte) (*http.Response, error) {
	tries := c.Retries + 1
	if tries < 1 {
		tries = 1
	}
	var last error
	for i := 0; i < tries; i++ {
		resp, err := c.HTTP.Post(c.URL, "application/json", bytes.NewReader(body))
		if err != nil {
			var ne net.Error
			if !errors.As(err, &ne) || !ne.Timeout() {
				return nil, fmt.Errorf("rpc: %w", err)
			}
			last = fmt.Errorf("rpc: node did not answer in %s, timed out after %d tries (raise --timeout): %w", c.HTTP.Timeout, tries, err)
			continue
		}
		switch {
		case resp.StatusCode == http.StatusBadGateway || resp.StatusCode == http.StatusServiceUnavailable || resp.StatusCode == http.StatusGatewayTimeout:
			resp.Body.Close()
			last = fmt.Errorf("rpc: node gateway answered HTTP %s after %d tries; the node may be down or overloaded, try again later", resp.Status, tries)
			if i+1 < tries {
				time.Sleep(retryDelay)
			}
			continue
		case resp.StatusCode >= 400 && !strings.Contains(resp.Header.Get("Content-Type"), "json"):
			resp.Body.Close()
			return nil, fmt.Errorf("rpc: node answered HTTP %s, not JSON-RPC", resp.Status)
		}
		return resp, nil
	}
	return nil, last
}

// QueryError is a query the node answered with an error, e.g. a realm that
// does not exist. Error() is one line; Log is the node's full answer,
// stack trace included.
type QueryError struct {
	Path string // e.g. "vm/qfuncs"
	Msg  string // e.g. "package not found: gno.land/r/x"
	Log  string
}

func (e *QueryError) Error() string { return "rpc: query " + e.Path + " failed: " + e.Msg }

// shortLog picks the readable line out of a tm2 error log: the message of
// its first trace ("... errors.go:89 - package not found: ..."), else the
// Data line, else the first non-empty line.
func shortLog(log string) string {
	lines := strings.Split(log, "\n")
	for i, l := range lines {
		if strings.TrimSpace(l) != "Msg Traces:" || i+1 >= len(lines) {
			continue
		}
		if _, msg, ok := strings.Cut(lines[i+1], " - "); ok && strings.TrimSpace(msg) != "" {
			return strings.TrimRight(strings.TrimSpace(msg), ": ") // gno ends some messages with ":"
		}
	}
	for _, l := range lines {
		if d, ok := strings.CutPrefix(strings.TrimSpace(l), "Data: "); ok {
			return d
		}
	}
	for _, l := range lines {
		if t := strings.TrimSpace(l); t != "" && !strings.HasPrefix(t, "--=") {
			return t
		}
	}
	return "(no log)"
}

type rpcResp struct {
	Result *struct {
		Response struct {
			ResponseBase struct {
				Error json.RawMessage `json:"Error"`
				Data  []byte          `json:"Data"` // base64 in JSON
				Log   string          `json:"Log"`
			} `json:"ResponseBase"`
		} `json:"response"`
	} `json:"result"`
	Error *struct {
		Message string `json:"message"`
		Data    string `json:"data"`
	} `json:"error"`
}

// ABCIQuery runs an ABCI query such as path "vm/qfuncs" with data
// "gno.land/r/demo/defi/foo20" and returns the answer bytes.
//
// Errors: the node cannot be reached, answers an RPC error, or the query
// itself fails (the node's log is included).
func (c *Client) ABCIQuery(path string, data []byte) ([]byte, error) {
	body, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0", "id": "scribe", "method": "abci_query",
		"params": map[string]any{"path": path, "data": base64.StdEncoding.EncodeToString(data)},
	})
	resp, err := c.post(body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var r rpcResp
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, fmt.Errorf("rpc: decode answer: %w", err)
	}
	return r.data(path)
}

// data extracts the query answer, or the RPC or query error.
func (r rpcResp) data(path string) ([]byte, error) {
	if r.Error != nil {
		return nil, fmt.Errorf("rpc: %s %s", r.Error.Message, r.Error.Data)
	}
	if r.Result == nil {
		return nil, errors.New("rpc: empty answer")
	}
	rb := r.Result.Response.ResponseBase
	if len(rb.Error) > 0 && string(rb.Error) != "null" {
		return nil, &QueryError{Path: path, Msg: shortLog(rb.Log), Log: rb.Log}
	}
	return rb.Data, nil
}

// QueryFuncs returns the vm/qfuncs JSON for a realm: its exported functions.
func (c *Client) QueryFuncs(pkgPath string) ([]byte, error) {
	return c.ABCIQuery("vm/qfuncs", []byte(pkgPath))
}

// QEval evaluates a read-only expression on a realm, e.g. BalanceOf("g1…").
func (c *Client) QEval(pkgPath, expr string) (string, error) {
	b, err := c.ABCIQuery("vm/qeval", []byte(pkgPath+"."+expr))
	return string(b), err
}
