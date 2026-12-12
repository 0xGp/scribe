package session

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
)

// AccountState is what a session signature needs from the chain.
type AccountState struct {
	AccountNumber uint64
	Sequence      uint64
	AllowPaths    []string // empty if the answer does not include them
}

// ParseAccount reads account_number, sequence and allow_paths from the
// amino JSON of a session account (rpc.QuerySessionAccount).
//
// The exact nesting of the session account type was not captured from a
// live node, so this searches the JSON for those keys at any depth.
// Status: NOT VERIFIED against a live answer.
//
// Errors: not JSON, or no account_number / sequence found.
func ParseAccount(data []byte) (AccountState, error) {
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return AccountState{}, fmt.Errorf("session: account answer is not JSON: %w", err)
	}
	var st AccountState
	var haveNum, haveSeq bool
	var walk func(any)
	walk = func(x any) {
		switch t := x.(type) {
		case map[string]any:
			for k, val := range t {
				switch k {
				case "account_number":
					if n, ok := toUint(val); ok && !haveNum {
						st.AccountNumber, haveNum = n, true
					}
				case "sequence":
					if n, ok := toUint(val); ok && !haveSeq {
						st.Sequence, haveSeq = n, true
					}
				case "allow_paths":
					if arr, ok := val.([]any); ok && st.AllowPaths == nil {
						for _, p := range arr {
							if s, ok := p.(string); ok {
								st.AllowPaths = append(st.AllowPaths, s)
							}
						}
					}
				}
				walk(val)
			}
		case []any:
			for _, e := range t {
				walk(e)
			}
		}
	}
	walk(v)
	if !haveNum || !haveSeq {
		return AccountState{}, errors.New("session: account_number or sequence missing from account answer")
	}
	return st, nil
}

func toUint(v any) (uint64, bool) {
	switch x := v.(type) {
	case string:
		n, err := strconv.ParseUint(x, 10, 64)
		return n, err == nil
	case float64:
		if x >= 0 {
			return uint64(x), true
		}
	}
	return 0, false
}
