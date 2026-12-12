package rpc

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/0xGp/scribe/lib/runtime"
)

// Result is one answer of a multicall. Err is set when that query failed;
// the others still return (one failing read does not sink the batch).
type Result struct {
	Query runtime.Query
	Value string
	Err   error
}

// QEvalMany runs many read-only queries in one HTTP request, using a
// JSON-RPC batch, like Ethereum's Multicall does for eth_call.
// The tm2 node accepts batches (tm2/pkg/bft/rpc/lib/server/handlers.go),
// up to a size the node operator configures.
//
// Output: one Result per query, in the same order.
// Errors: the request as a whole failed (network, node refused the batch).
func (c *Client) QEvalMany(queries []runtime.Query) ([]Result, error) {
	if len(queries) == 0 {
		return nil, nil
	}
	reqs := make([]map[string]any, len(queries))
	for i, q := range queries {
		reqs[i] = map[string]any{
			"jsonrpc": "2.0", "id": strconv.Itoa(i), "method": "abci_query",
			"params": map[string]any{
				"path": "vm/qeval",
				"data": base64.StdEncoding.EncodeToString([]byte(q.String())),
			},
		}
	}
	body, _ := json.Marshal(reqs)
	resp, err := c.HTTP.Post(c.URL, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("rpc: %w", err)
	}
	defer resp.Body.Close()

	var answers []struct {
		ID json.RawMessage `json:"id"`
		rpcResp
	}
	if err := json.NewDecoder(resp.Body).Decode(&answers); err != nil {
		return nil, fmt.Errorf("rpc: decode batch answer (node may refuse batches): %w", err)
	}
	out := make([]Result, len(queries))
	for i, q := range queries {
		out[i] = Result{Query: q, Err: fmt.Errorf("rpc: no answer for query %d", i)}
	}
	for _, a := range answers {
		var id string
		if err := json.Unmarshal(a.ID, &id); err != nil {
			continue
		}
		i, err := strconv.Atoi(id)
		if err != nil || i < 0 || i >= len(out) {
			continue
		}
		data, err := a.rpcResp.data("vm/qeval")
		out[i] = Result{Query: queries[i], Value: string(data), Err: err}
	}
	return out, nil
}

// QueryGasPrice returns the node's minimum gas price as JSON, e.g.
// {"gas":"1000","price":"1ugnot"} (auth/gasprice). session.ParseGasPrice
// reads it.
func (c *Client) QueryGasPrice() ([]byte, error) {
	return c.ABCIQuery("auth/gasprice", nil)
}

// QuerySessionAccount returns the amino JSON of one session account of
// master: /auth/accounts/{master}/session/{sessionAddr}. It holds the
// session's account number and sequence, which session signatures use.
func (c *Client) QuerySessionAccount(master, sessionAddr string) ([]byte, error) {
	return c.ABCIQuery("auth/accounts/"+master+"/session/"+sessionAddr, nil)
}

// QuerySessions lists master's sessions: /auth/accounts/{master}/sessions.
func (c *Client) QuerySessions(master string) ([]byte, error) {
	return c.ABCIQuery("auth/accounts/"+master+"/sessions", nil)
}
