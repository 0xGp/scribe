// Package clearsign turns a Gno transaction into a plain-language preview,
// so a person sees what they are approving before they sign it.
//
// It is the Gno counterpart of Ethereum clear signing (EIP-712 structured
// data and ERC-7730 display descriptors): instead of a blob of amino JSON,
// the signer reads "Send 1,000 FOO to g1abc…", and is warned about risky
// patterns such as unlimited approvals, arbitrary-code runs, and session keys
// that can act on every realm.
package clearsign

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Level is the weight of a warning.
type Level string

const (
	Info   Level = "info"
	Warn   Level = "warn"
	Danger Level = "danger"
)

// Warning is something the signer should know before signing.
type Warning struct {
	Level Level  `json:"level"`
	Text  string `json:"text"`
}

// Field is one labelled value in a preview.
type Field struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// Action is one message of the transaction, described in plain words.
type Action struct {
	Type     string    `json:"type"`  // amino type, e.g. /vm.m_call
	Title    string    `json:"title"` // e.g. "Send 1,000 FOO to g1abc…"
	Realm    string    `json:"realm,omitempty"`
	Verified bool      `json:"verified"` // described by a reviewed descriptor
	Fields   []Field   `json:"fields"`
	Warnings []Warning `json:"warnings,omitempty"`
}

// Preview is the whole transaction, described in plain words.
type Preview struct {
	ChainID  string    `json:"chain_id,omitempty"`
	Fee      string    `json:"fee,omitempty"`
	GasLimit string    `json:"gas_limit,omitempty"`
	Memo     string    `json:"memo,omitempty"`
	Actions  []Action  `json:"actions"`
	Warnings []Warning `json:"warnings,omitempty"` // transaction-level
}

// MaxLevel returns the highest warning level in the preview, or "" if none.
func (p Preview) MaxLevel() Level {
	rank := map[Level]int{Info: 1, Warn: 2, Danger: 3}
	best := Level("")
	check := func(ws []Warning) {
		for _, w := range ws {
			if rank[w.Level] > rank[best] {
				best = w.Level
			}
		}
	}
	check(p.Warnings)
	for _, a := range p.Actions {
		check(a.Warnings)
	}
	return best
}

// Decode reads a transaction and returns its preview.
//
// Input: amino JSON in any of these shapes: a std.Tx ({"msg": [...]}), a
// sign document ({"chain_id", "msgs": [...]}), a single message
// ({"@type": ...}) or a list of messages. Messages may also be wallet-style
// ({"type": "/vm.m_call", "value": {...}}, as Adena takes them). reg may be nil.
// Errors: the input is not JSON or has none of these shapes.
func Decode(data []byte, reg Registry) (Preview, error) {
	var raw any
	if err := json.Unmarshal(data, &raw); err != nil {
		return Preview{}, fmt.Errorf("clearsign: not JSON: %w", err)
	}
	var p Preview
	var msgs []any
	switch v := raw.(type) {
	case []any:
		msgs = v
	case map[string]any:
		switch {
		case v["msg"] != nil:
			msgs, _ = v["msg"].([]any)
		case v["msgs"] != nil:
			msgs, _ = v["msgs"].([]any)
		case v["@type"] != nil, isTyped(v):
			msgs = []any{v}
		default:
			return Preview{}, errors.New("clearsign: no msg, msgs or @type field")
		}
		p.ChainID = str(v["chain_id"])
		p.Memo = str(v["memo"])
		p.Fee, p.GasLimit = readFee(v["fee"])
	default:
		return Preview{}, errors.New("clearsign: want a JSON object or array")
	}
	if len(msgs) == 0 {
		return Preview{}, errors.New("clearsign: transaction has no messages")
	}
	for _, m := range msgs {
		mm, ok := m.(map[string]any)
		if !ok {
			return Preview{}, errors.New("clearsign: a message is not a JSON object")
		}
		p.Actions = append(p.Actions, decodeMsg(unwrapTyped(mm), reg))
	}
	if len(p.Actions) > 1 {
		p.Warnings = append(p.Warnings, Warning{Info, fmt.Sprintf("This transaction does %d things at once; all of them happen or none do.", len(p.Actions))})
	}
	return p, nil
}

// isTyped reports whether m is a wallet-style message, {"type": "/vm.m_call",
// "value": {...}}, the shape Adena's DoContract takes.
func isTyped(m map[string]any) bool {
	_, isMap := m["value"].(map[string]any)
	return m["@type"] == nil && str(m["type"]) != "" && isMap
}

// unwrapTyped turns a wallet-style message into amino JSON ({"@type": ...,
// fields...}); other messages are returned unchanged.
func unwrapTyped(m map[string]any) map[string]any {
	if !isTyped(m) {
		return m
	}
	out := map[string]any{"@type": m["type"]}
	for k, v := range m["value"].(map[string]any) {
		if k != "@type" {
			out[k] = v
		}
	}
	return out
}

func decodeMsg(m map[string]any, reg Registry) Action {
	typ := str(m["@type"])
	switch typ {
	case "/vm.m_call":
		return decodeCall(m, reg)
	case "/bank.MsgSend":
		a := Action{Type: typ, Verified: true}
		a.Title = fmt.Sprintf("Send %s to %s", FormatCoins(str(m["amount"])), str(m["to_address"]))
		a.Fields = []Field{{"From", str(m["from_address"])}, {"To", str(m["to_address"])}, {"Amount", FormatCoins(str(m["amount"]))}}
		return a
	case "/vm.m_addpkg":
		return decodeAddPkg(m)
	case "/vm.m_run":
		return decodeRun(m)
	case "/auth.m_create_session":
		return decodeCreateSession(m)
	case "/auth.m_revoke_session":
		return Action{Type: typ, Verified: true, Title: "Revoke one session key",
			Fields: []Field{{"Account", str(m["creator"])}, {"Session key", pubKeyShort(m["session_key"])}}}
	case "/auth.m_revoke_all_sessions":
		return Action{Type: typ, Verified: true, Title: "Revoke all your session keys",
			Fields: []Field{{"Account", str(m["creator"])}}}
	}
	return Action{Type: typ, Title: "Unknown message " + typ,
		Fields:   []Field{{"Raw", compactJSON(m)}},
		Warnings: []Warning{{Danger, "This wallet does not know this message type. Do not sign unless you know exactly what it does."}}}
}

func decodeCall(m map[string]any, reg Registry) Action {
	pkg, fn := str(m["pkg_path"]), str(m["func"])
	args := strSlice(m["args"])
	send := str(m["send"])
	a := Action{Type: "/vm.m_call", Realm: pkg}

	d, hasDesc := reg[pkg]
	ff, hasFunc := d.Functions[fn]
	if hasDesc && hasFunc {
		a.Verified = d.Verified
		values := map[string]string{}
		for i, pf := range ff.Params {
			if i >= len(args) {
				break
			}
			v := formatArg(args[i], pf, d)
			values[pf.Name] = v
			a.Fields = append(a.Fields, Field{pf.Label, v})
			if ff.Risk == "approval" && pf.Format == "amount" && isHuge(args[i]) {
				a.Warnings = append(a.Warnings, Warning{Danger, "Unlimited approval: the spender could take all of this token you ever hold."})
			}
		}
		for i := len(ff.Params); i < len(args); i++ {
			a.Fields = append(a.Fields, Field{fmt.Sprintf("Extra argument %d", i+1), args[i]})
			a.Warnings = append(a.Warnings, Warning{Warn, "The call has more arguments than its description lists."})
		}
		a.Title = fill(ff.Intent, values)
		a.Fields = append([]Field{{"Realm", d.Name + " (" + pkg + ")"}, {"Function", fn}}, a.Fields...)
		switch ff.Risk {
		case "approval":
			a.Warnings = append(a.Warnings, Warning{Warn, "This gives another address the right to move your tokens."})
		case "admin":
			a.Warnings = append(a.Warnings, Warning{Warn, "This is an admin action on the realm."})
		case "irreversible":
			a.Warnings = append(a.Warnings, Warning{Warn, "This cannot be undone."})
		}
		if !d.Verified {
			a.Warnings = append(a.Warnings, Warning{Info, "This description was generated, not reviewed."})
		}
	} else {
		a.Title = fmt.Sprintf("Call %s on %s", fn, pkg)
		a.Fields = []Field{{"Realm", pkg}, {"Function", fn}}
		for i, v := range args {
			a.Fields = append(a.Fields, Field{fmt.Sprintf("Argument %d", i+1), v})
		}
		a.Warnings = append(a.Warnings, Warning{Warn, "No description for this realm: the arguments are shown raw. Check the realm path carefully."})
	}
	if !CoinsEmpty(send) {
		a.Fields = append(a.Fields, Field{"Coins sent with the call", FormatCoins(send)})
		a.Warnings = append(a.Warnings, Warning{Warn, fmt.Sprintf("You send %s to the realm with this call.", FormatCoins(send))})
	}
	if dep := str(m["max_deposit"]); !CoinsEmpty(dep) {
		a.Fields = append(a.Fields, Field{"Storage deposit up to", FormatCoins(dep)})
	}
	if caller := str(m["caller"]); caller != "" {
		a.Fields = append(a.Fields, Field{"Signer", caller})
	}
	return a
}

func decodeAddPkg(m map[string]any) Action {
	pkg, _ := m["package"].(map[string]any)
	path := str(pkg["path"])
	files, _ := pkg["files"].([]any)
	a := Action{Type: "/vm.m_addpkg", Realm: path, Verified: true}
	kind := "package"
	if strings.Contains(path, "/r/") {
		kind = "realm"
	}
	a.Title = fmt.Sprintf("Deploy %s %s", kind, path)
	a.Fields = []Field{{"Path", path}, {"Files", strings.Join(fileNames(files), ", ")}, {"Creator", str(m["creator"])}}
	if s := str(m["send"]); !CoinsEmpty(s) {
		a.Fields = append(a.Fields, Field{"Coins sent", FormatCoins(s)})
	}
	if s := str(m["max_deposit"]); !CoinsEmpty(s) {
		a.Fields = append(a.Fields, Field{"Storage deposit up to", FormatCoins(s)})
	}
	a.Warnings = []Warning{{Info, "Deployed code is permanent and public."}}
	return a
}

func decodeRun(m map[string]any) Action {
	pkg, _ := m["package"].(map[string]any)
	files, _ := pkg["files"].([]any)
	a := Action{Type: "/vm.m_run", Title: "Run a custom script as you"}
	size := 0
	for _, f := range files {
		if fm, ok := f.(map[string]any); ok {
			size += len(str(fm["body"]))
		}
	}
	a.Fields = []Field{{"Files", strings.Join(fileNames(files), ", ")}, {"Code size", plural(size, "byte")}, {"Signer", str(m["caller"])}}
	maxSend := str(m["max_send"])
	if CoinsEmpty(maxSend) {
		a.Fields = append(a.Fields, Field{"Can move coins out of your account", "no"})
	} else {
		a.Fields = append(a.Fields, Field{"Can move coins out of your account", "up to " + FormatCoins(maxSend)})
	}
	if s := str(m["send"]); !CoinsEmpty(s) {
		a.Fields = append(a.Fields, Field{"Coins sent", FormatCoins(s)})
	}
	a.Warnings = []Warning{{Danger, "This runs arbitrary code with your identity. It can call any realm as you. Only sign if you trust where the script came from, and read it first."}}
	return a
}

func decodeCreateSession(m map[string]any) Action {
	a := Action{Type: "/auth.m_create_session", Title: "Give a session key permission to act for you", Verified: true}
	a.Fields = []Field{{"Account", str(m["creator"])}, {"Session key", pubKeyShort(m["session_key"])}}

	exp := str(m["expires_at"])
	if exp == "" || exp == "0" {
		a.Fields = append(a.Fields, Field{"Expires", "never (until you revoke it)"})
		a.Warnings = append(a.Warnings, Warning{Warn, "This session never expires."})
	} else {
		var sec int64
		if _, err := fmt.Sscan(exp, &sec); err == nil {
			a.Fields = append(a.Fields, Field{"Expires", time.Unix(sec, 0).UTC().Format("2006-01-02 15:04 UTC")})
		} else {
			a.Fields = append(a.Fields, Field{"Expires", exp})
		}
	}

	paths := strSlice(m["allow_paths"])
	for _, p := range paths {
		a.Fields = append(a.Fields, Field{"Allowed", describeAllowPath(p)})
		switch {
		case p == "*":
			a.Warnings = append(a.Warnings, Warning{Danger, "The session can do anything your account can (except manage sessions)."})
		case p == "vm/run":
			a.Warnings = append(a.Warnings, Warning{Danger, "The session can run arbitrary code as you."})
		case p == "vm/exec":
			a.Warnings = append(a.Warnings, Warning{Warn, "The session can call any realm as you."})
		}
	}

	limit, period := str(m["spend_limit"]), str(m["spend_period"])
	switch {
	case CoinsEmpty(limit):
		a.Fields = append(a.Fields, Field{"Spending", "none (it cannot spend coins, including fees)"})
		a.Warnings = append(a.Warnings, Warning{Info, "With no spending allowed, the session cannot pay network fees, so it cannot send transactions on a chain that charges fees."})
	case period == "" || period == "0":
		a.Fields = append(a.Fields, Field{"Spending", "up to " + FormatCoins(limit) + " in total"})
	default:
		var sec int64
		fmt.Sscan(period, &sec)
		a.Fields = append(a.Fields, Field{"Spending", "up to " + FormatCoins(limit) + " every " + humanDuration(sec)})
	}
	if !CoinsEmpty(limit) {
		a.Warnings = append(a.Warnings, Warning{Info, "Network fees paid by the session count against its spending limit."})
	}
	return a
}

func describeAllowPath(p string) string {
	switch {
	case p == "*":
		return "everything"
	case p == "vm/exec":
		return "calls to any realm"
	case strings.HasPrefix(p, "vm/exec:"):
		path := strings.TrimPrefix(p, "vm/exec:")
		return "calls to " + path + " (and realms under it)"
	case p == "vm/run":
		return "running custom scripts"
	case p == "bank/send":
		return "sending coins"
	case p == "bank/multisend":
		return "sending coins to many addresses"
	}
	return p + " (unrecognised)"
}

func humanDuration(sec int64) string {
	switch {
	case sec%86400 == 0:
		return plural(int(sec/86400), "day")
	case sec%3600 == 0:
		return plural(int(sec/3600), "hour")
	case sec%60 == 0:
		return plural(int(sec/60), "minute")
	}
	return plural(int(sec), "second")
}

func formatArg(v string, pf ParamFormat, d Descriptor) string {
	switch pf.Format {
	case "address":
		if label, ok := d.Addresses[v]; ok {
			return label + " (" + v + ")"
		}
		return v
	case "amount":
		if isHuge(v) {
			return "unlimited " + pf.Symbol
		}
		s := FormatUnits(v, pf.Decimals)
		if pf.Symbol != "" {
			s += " " + pf.Symbol
		}
		return s
	case "bool":
		if v == "true" {
			return "yes"
		}
		return "no"
	case "timestamp":
		var sec int64
		if _, err := fmt.Sscan(v, &sec); err == nil {
			return time.Unix(sec, 0).UTC().Format("2006-01-02 15:04 UTC")
		}
	}
	return v
}

// fill replaces {name} placeholders in an intent template.
func fill(tmpl string, values map[string]string) string {
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return len(keys[i]) > len(keys[j]) })
	for _, k := range keys {
		tmpl = strings.ReplaceAll(tmpl, "{"+k+"}", values[k])
	}
	return tmpl
}

func readFee(v any) (fee, gas string) {
	f, ok := v.(map[string]any)
	if !ok {
		return "", ""
	}
	if gf := str(f["gas_fee"]); gf != "" { // std.Tx form
		return FormatCoins(gf), str(f["gas_wanted"])
	}
	if amts, ok := f["amount"].([]any); ok { // sign-document form
		var parts []string
		for _, a := range amts {
			if am, ok := a.(map[string]any); ok {
				parts = append(parts, str(am["amount"])+str(am["denom"]))
			}
		}
		return FormatCoins(strings.Join(parts, ",")), str(f["gas"])
	}
	return "", str(f["gas_wanted"])
}

func pubKeyShort(v any) string {
	m, ok := v.(map[string]any)
	if !ok {
		return str(v)
	}
	k := str(m["value"])
	if len(k) > 16 {
		k = k[:8] + "…" + k[len(k)-6:]
	}
	return k
}

func fileNames(files []any) []string {
	var out []string
	for _, f := range files {
		if fm, ok := f.(map[string]any); ok {
			out = append(out, str(fm["name"]))
		}
	}
	return out
}

func str(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case float64:
		return fmt.Sprintf("%.0f", x)
	default:
		b, _ := json.Marshal(x)
		return string(b)
	}
}

func strSlice(v any) []string {
	arr, _ := v.([]any)
	out := make([]string, 0, len(arr))
	for _, x := range arr {
		out = append(out, str(x))
	}
	return out
}

func compactJSON(v any) string {
	b, _ := json.Marshal(v)
	if len(b) > 300 {
		return string(b[:300]) + "…"
	}
	return string(b)
}
