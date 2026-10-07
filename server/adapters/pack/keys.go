package pack

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"time"
)

// Key is a supplier public key the instance trusts.
type Key struct {
	ID      string    // the first 16 hex characters of the SHA-256 of the 32 key bytes
	Public  string    // 64 lowercase hex characters
	Retired time.Time // zero, or the UTC midnight of the retirement date
}

// SupplierKeys are the keys compiled into the instance. A manifest or statement verifies
// under a key only if its key id names the key, the signature verifies, and the key is not
// retired or the manifest was issued strictly before the key's retirement. Retiring a key
// does not guard against a stolen one, whose holder chooses issued_at: a stolen key's
// entry is deleted, never retired.
var SupplierKeys = []Key{
	// The supplier's first key, made with packsign keygen on 4 October 2026.
	{ID: "c2462389010d70c6", Public: "3ebf8eccc9a2439d914cf40a5ae2ed9d6dcadc5d096705eedd962a3ddcca442b"},
}

// KeyID is a public key's identifier: the first 16 hex characters of its SHA-256.
func KeyID(pub ed25519.PublicKey) string {
	sum := sha256.Sum256(pub)
	return hex.EncodeToString(sum[:])[:16]
}

// PublicKey returns the key table entry for pub, not retired.
func PublicKey(pub ed25519.PublicKey) Key {
	return Key{ID: KeyID(pub), Public: hex.EncodeToString(pub)}
}
