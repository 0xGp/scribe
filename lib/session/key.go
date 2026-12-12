// Package session lets a dApp use Gno's built-in session keys the way
// ERC-7715 (wallet_grantPermissions) apps use scoped permissions on Ethereum:
// the user signs one grant, then the dApp signs routine actions with a
// short-lived key, without a wallet popup each time.
//
// Flow:
//  1. NewKey creates an ed25519 session key on the user's device.
//  2. Policy + BuildGrant produce a MsgCreateSession limited to named realms,
//     a spend cap and an expiry. The user signs it once with their wallet,
//     after reading the clear-signing preview.
//  3. Guard checks each later message against the grant before signing, so
//     the dApp never sends something the chain would refuse.
//  4. Key.Sign signs the transaction's sign bytes as a session signature.
//  5. BuildRevoke ends the session.
//
// Broadcasting needs amino binary encoding, which lives in adapters/gnoclient
// (Go) or the browser kit, so this package stays standard-library only.
package session

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
)

// Key is an ed25519 session key. Keep it on the user's device; never send
// the private part to a server.
type Key struct {
	priv ed25519.PrivateKey
}

// NewKey creates a session key from the system's secure random source.
func NewKey() (*Key, error) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("session: generate key: %w", err)
	}
	return &Key{priv: priv}, nil
}

// KeyFromSeed rebuilds a key from its 32-byte seed (for storage and tests).
//
// Errors: the seed is not 32 bytes.
func KeyFromSeed(seed []byte) (*Key, error) {
	if len(seed) != ed25519.SeedSize {
		return nil, errors.New("session: seed must be 32 bytes")
	}
	return &Key{priv: ed25519.NewKeyFromSeed(seed)}, nil
}

// Seed returns the 32-byte seed. Treat it like a password.
func (k *Key) Seed() []byte { return k.priv.Seed() }

// PubKey returns the 32-byte public key.
func (k *Key) PubKey() []byte { return k.priv.Public().(ed25519.PublicKey) }

// PubKeyJSON returns the public key in amino JSON form, as session_key and
// pub_key fields expect: {"@type": "/tm.PubKeyEd25519", "value": base64}.
func (k *Key) PubKeyJSON() map[string]any {
	return map[string]any{
		"@type": "/tm.PubKeyEd25519",
		"value": base64.StdEncoding.EncodeToString(k.PubKey()),
	}
}

// Address returns the session account address: the first 20 bytes of
// SHA-256 of the public key, bech32 with prefix "g" (tm2 ed25519 rule).
func (k *Key) Address() string {
	sum := sha256.Sum256(k.PubKey())
	addr, _ := encodeBech32("g", sum[:20]) // cannot fail for 20 bytes
	return addr
}
