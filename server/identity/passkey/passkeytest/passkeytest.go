// Package passkeytest is a software passkey for the tests: an authenticator and the browser
// in front of it. Each door's tests register and sign in with it, with no hardware. It is no
// part of any binary: the seam check keeps it out of the product's code.
package passkeytest

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"testing"

	"github.com/fxamacker/cbor/v2"
)

// Authenticator is one discoverable ES256 passkey. A test changes a field to have it answer
// for another relying party, from another origin, or without verifying its user.
type Authenticator struct {
	ID         []byte
	UserHandle []byte // set by Create
	Count      uint32
	RPID       string
	Origin     string
	Backup     bool // backup eligible, and backed up
	Unverified bool // the user was there and was not verified

	key *ecdsa.PrivateKey
}

// New is an authenticator with a new key, for one relying party at one origin.
func New(t testing.TB, rpID, origin string) *Authenticator {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	id := make([]byte, 16)
	rand.Read(id)
	return &Authenticator{key: key, ID: id, RPID: rpID, Origin: origin, Backup: true}
}

var b64 = base64.RawURLEncoding

func (a *Authenticator) flags(attested bool) byte {
	f := byte(0x01) // user present
	if !a.Unverified {
		f |= 0x04
	}
	if a.Backup {
		f |= 0x08 | 0x10
	}
	if attested {
		f |= 0x40
	}
	return f
}

// PublicKey is the passkey's key as a registration gives it and a door stores it.
func (a *Authenticator) PublicKey(t testing.TB) []byte {
	t.Helper()
	x, y := a.key.PublicKey.X.FillBytes(make([]byte, 32)), a.key.PublicKey.Y.FillBytes(make([]byte, 32))
	mode, err := cbor.CTAP2EncOptions().EncMode() // an authenticator's own form, and one form
	if err != nil {
		t.Fatal(err)
	}
	cose, err := mode.Marshal(map[int]any{1: 2, 3: -7, -1: 1, -2: x, -3: y})
	if err != nil {
		t.Fatal(err)
	}
	return cose
}

func (a *Authenticator) authData(t testing.TB, attested bool) []byte {
	rp := sha256.Sum256([]byte(a.RPID))
	out := append([]byte{}, rp[:]...)
	out = append(out, a.flags(attested))
	out = binary.BigEndian.AppendUint32(out, a.Count)
	if attested {
		out = append(out, make([]byte, 16)...) // AAGUID
		out = binary.BigEndian.AppendUint16(out, uint16(len(a.ID)))
		out = append(out, a.ID...)
		out = append(out, a.PublicKey(t)...)
	}
	return out
}

func clientData(t testing.TB, kind string, challenge, origin string) []byte {
	b, err := json.Marshal(map[string]any{"type": kind, "challenge": challenge, "origin": origin, "crossOrigin": false})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// options reads the challenge, and for a registration the user handle, from begin's options.
func options(t testing.TB, raw json.RawMessage) (challenge string, userID []byte) {
	t.Helper()
	var o struct {
		PublicKey struct {
			Challenge string `json:"challenge"`
			User      struct {
				ID string `json:"id"`
			} `json:"user"`
		} `json:"publicKey"`
	}
	if err := json.Unmarshal(raw, &o); err != nil {
		t.Fatal(err)
	}
	if o.PublicKey.User.ID != "" {
		var err error
		if userID, err = b64.DecodeString(o.PublicKey.User.ID); err != nil {
			t.Fatal(err)
		}
	}
	return o.PublicKey.Challenge, userID
}

// Create answers a registration's options, and takes their user handle as its own.
func (a *Authenticator) Create(t testing.TB, raw json.RawMessage) []byte {
	t.Helper()
	challenge, userID := options(t, raw)
	a.UserHandle = userID
	att, err := cbor.Marshal(map[string]any{"fmt": "none", "attStmt": map[string]any{}, "authData": a.authData(t, true)})
	if err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(map[string]any{
		"id": b64.EncodeToString(a.ID), "rawId": b64.EncodeToString(a.ID), "type": "public-key",
		"response": map[string]any{
			"clientDataJSON":    b64.EncodeToString(clientData(t, "webauthn.create", challenge, a.Origin)),
			"attestationObject": b64.EncodeToString(att),
		},
		"clientExtensionResults": map[string]any{},
	})
	return body
}

// Get answers a sign-in's options.
func (a *Authenticator) Get(t testing.TB, raw json.RawMessage) []byte {
	t.Helper()
	challenge, _ := options(t, raw)
	auth := a.authData(t, false)
	cd := clientData(t, "webauthn.get", challenge, a.Origin)
	h := sha256.Sum256(cd)
	digest := sha256.Sum256(append(append([]byte{}, auth...), h[:]...))
	sig, err := ecdsa.SignASN1(rand.Reader, a.key, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(map[string]any{
		"id": b64.EncodeToString(a.ID), "rawId": b64.EncodeToString(a.ID), "type": "public-key",
		"response": map[string]any{
			"clientDataJSON":    b64.EncodeToString(cd),
			"authenticatorData": b64.EncodeToString(auth),
			"signature":         b64.EncodeToString(sig),
			"userHandle":        b64.EncodeToString(a.UserHandle),
		},
		"clientExtensionResults": map[string]any{},
	})
	return body
}
