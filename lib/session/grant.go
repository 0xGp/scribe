package session

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Chain limits, from tm2/pkg/std/account.go (gno commit a9d308e).
const (
	MaxAllowPaths = 8
	MaxSessions   = 16
	MaxDuration   = 4 * 365 * 24 * time.Hour
	DefaultTTL    = 24 * time.Hour
	routeExec     = "vm/exec"
	wildcard      = "*"
)

// Policy is what a dApp asks the user to allow. The zero value of each limit
// is the safe one: no spending, no bank transfers, no scripts.
type Policy struct {
	Realms      []string      // realm paths the session may call, e.g. gno.land/r/x/tavern
	SpendLimit  string        // coins, e.g. "2000000ugnot"; empty = cannot spend. Network fees count against it.
	SpendPeriod time.Duration // limit resets every period; 0 = lifetime cap
	TTL         time.Duration // how long the session lives; 0 = DefaultTTL
	BankSend    bool          // also allow plain coin transfers
	AnyRealm    bool          // allow calls to every realm (vm/exec); shown as a warning
}

var realmPath = regexp.MustCompile(`^gno\.land/r/[a-z0-9_./-]+[a-z0-9_]$`)
var coins = regexp.MustCompile(`^(\d+[a-zA-Z/][a-zA-Z0-9/:._-]*)(,\d+[a-zA-Z/][a-zA-Z0-9/:._-]*)*$`)

// AllowPaths turns the policy into the session's allow_paths entries.
//
// Errors: no permission at all, a malformed realm path, or more than
// MaxAllowPaths entries. The wildcard "*" and vm/run are never produced:
// a dApp that needs them should not use a session.
func (p Policy) AllowPaths() ([]string, error) {
	var out []string
	if p.AnyRealm {
		out = append(out, routeExec)
	} else {
		for _, r := range p.Realms {
			if !realmPath.MatchString(r) {
				return nil, fmt.Errorf("session: %q is not a realm path (want gno.land/r/...)", r)
			}
			out = append(out, routeExec+":"+r)
		}
	}
	if p.BankSend {
		out = append(out, "bank/send")
	}
	if len(out) == 0 {
		return nil, errors.New("session: policy allows nothing; name at least one realm")
	}
	if len(out) > MaxAllowPaths {
		return nil, fmt.Errorf("session: %d permissions, chain allows at most %d", len(out), MaxAllowPaths)
	}
	return out, nil
}

// BuildGrant returns the MsgCreateSession (amino JSON) the user signs once
// with their main wallet.
//
// Input: the user's address, the session key, the policy, and the current
// time (the chain checks expiry against block time; allow some margin).
// Errors: invalid address, policy, spend limit, or TTL beyond MaxDuration.
func BuildGrant(creator string, key *Key, p Policy, now time.Time) (map[string]any, error) {
	if err := ValidAddress(creator); err != nil {
		return nil, err
	}
	paths, err := p.AllowPaths()
	if err != nil {
		return nil, err
	}
	if p.SpendLimit != "" && !coins.MatchString(p.SpendLimit) {
		return nil, fmt.Errorf("session: spend limit %q is not a coins string like 2000000ugnot", p.SpendLimit)
	}
	ttl := p.TTL
	if ttl == 0 {
		ttl = DefaultTTL
	}
	if ttl < 0 || ttl > MaxDuration {
		return nil, fmt.Errorf("session: ttl %s outside (0, %s]", ttl, MaxDuration)
	}
	msg := map[string]any{
		"@type":       "/auth.m_create_session",
		"creator":     creator,
		"session_key": key.PubKeyJSON(),
		"expires_at":  strconv.FormatInt(now.Add(ttl).Unix(), 10),
		"allow_paths": paths,
	}
	// spend_limit and spend_period are omitempty in amino: leave them out
	// when empty so the sign bytes match the chain's.
	if p.SpendLimit != "" {
		msg["spend_limit"] = p.SpendLimit
	}
	if p.SpendPeriod > 0 {
		msg["spend_period"] = strconv.FormatInt(int64(p.SpendPeriod/time.Second), 10)
	}
	return msg, nil
}

// BuildRevoke returns the MsgRevokeSession that ends this session.
func BuildRevoke(creator string, key *Key) map[string]any {
	return map[string]any{
		"@type":       "/auth.m_revoke_session",
		"creator":     creator,
		"session_key": key.PubKeyJSON(),
	}
}

// Guard mirrors the chain's session check (gno.land/pkg/gnoland/app.go:
// sessionAlwaysDenied + entryMatchesMsg) so a dApp refuses an out-of-scope
// message before signing, instead of paying gas for a rejected transaction.
//
// Errors: the message is always denied to sessions (auth messages,
// add_package), or no allow_paths entry matches it.
func Guard(allowPaths []string, msg map[string]any) error {
	typ, _ := msg["@type"].(string)
	route, kind := routeType(typ)
	if route == "auth" || (route == "vm" && (kind == "add_package" || kind == "enable_package" || kind == "reject_package")) {
		return fmt.Errorf("session: %s can never be signed by a session key", typ)
	}
	pkg, _ := msg["pkg_path"].(string)
	for _, e := range allowPaths {
		if e == wildcard {
			return nil
		}
		rt, path, hasPath := strings.Cut(e, ":")
		if rt != route+"/"+kind {
			continue
		}
		if !hasPath {
			return nil
		}
		// exact path or a sub-path guarded by "/" (prefix-attack defense)
		if pkg == path || strings.HasPrefix(pkg, path+"/") {
			return nil
		}
	}
	target := typ
	if pkg != "" {
		target += " on " + pkg
	}
	return fmt.Errorf("session: %s is outside this session's permissions %v", target, allowPaths)
}

// routeType maps an amino message type to the chain's Route()/Type().
func routeType(aminoType string) (route, kind string) {
	switch aminoType {
	case "/vm.m_call":
		return "vm", "exec"
	case "/vm.m_run":
		return "vm", "run"
	case "/vm.m_addpkg":
		return "vm", "add_package"
	case "/bank.MsgSend":
		return "bank", "send"
	case "/bank.MsgMultiSend":
		return "bank", "multisend"
	}
	if strings.HasPrefix(aminoType, "/auth.") {
		return "auth", strings.TrimPrefix(aminoType, "/auth.")
	}
	return "unknown", aminoType
}
