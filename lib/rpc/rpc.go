// Package rpc is a minimal client for the Gno node queries the SDK needs.
// It uses only net/http so the SDK stays free of the gno dependency tree.
package rpc

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// Client talks JSON-RPC to a Gno node, e.g. https://rpc.latest.testnets.gno.land:443
type Client struct {
	URL  string
	HTTP *http.Client
}

// New returns a client with a 30-second timeout. Public testnet nodes
// sometimes take over 15 seconds to answer; set HTTP to change it.
func New(url string) *Client {
	return &Client{URL: url, HTTP: &http.Client{Timeout: 30 * time.Second}}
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
	resp, err := c.HTTP.Post(c.URL, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("rpc: %w", err)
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
		return nil, fmt.Errorf("rpc: query %s failed: %s", path, rb.Log)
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
