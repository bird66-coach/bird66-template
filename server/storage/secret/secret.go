// Package secret derives everything the instance secret stands behind: each database
// role's password and its SCRAM verifier, and the key that seals stored values.
//
// It runs no SQL and opens no connection. Every label below is fixed forever: changing
// one changes every role's password, or makes every sealed value unopenable.
//
// # Passwords
//
// A role's password is HKDF-SHA-256 of the secret with the role's name in the label,
// encoded as unpadded URL-safe base64: 43 characters of [A-Za-z0-9_-]. Normalising such a
// string for SCRAM leaves it unchanged, so the verifier computed here from the raw
// password is the one the driver's login proves. The verifier's salt is derived too, so
// an unchanged secret gives an unchanged verifier, and a run can tell a changed password
// from an unchanged one.
//
// # Sealed values
//
// A sealed value is a version byte (0x01), the sealing secret's key identifier (8 bytes),
// a random 12-byte nonce, and the AES-256-GCM output with its 16-byte tag. The additional
// data names what the value is, so a value moved to another column does not open. The key
// identifier says which secret sealed a value, so opening never tries two keys.
package secret

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
)

// Secrets is the instance secret and, during a rotation, the secret before it.
type Secrets struct {
	Current  []byte
	Previous []byte // nil outside a rotation
}

var (
	ErrMalformed  = errors.New("secret: not a sealed value")
	ErrUnknownKey = errors.New("secret: sealed under a secret this process does not hold")
	ErrOpen       = errors.New("secret: the sealed value does not open")
)

const (
	labelPassword = "instance role password v1 "
	labelSalt     = "instance scram salt v1 "
	labelKeyID    = "instance seal key id v1"
	labelSealKey  = "instance seal key v1"

	scramIterations = 4096

	version    byte = 0x01
	keyIDSize       = 8
	nonceSize       = 12
	tagSize         = 16
	headerSize      = 1 + keyIDSize + nonceSize
	minSealed       = headerSize + tagSize
)

// derive is HKDF-SHA-256 with no salt. An error is possible only for a length this
// package never asks for, or under a FIPS-only mode the instance never runs in.
func derive(secret []byte, label string, size int) []byte {
	out, err := hkdf.Key(sha256.New, secret, nil, label, size)
	if err != nil {
		panic(fmt.Sprintf("secret: key derivation failed, which only a FIPS-only mode or an impossible length can cause: %v", err))
	}
	return out
}

// Password is a role's password under a secret. role is the role's full name.
func Password(secret []byte, role string) string {
	return base64.RawURLEncoding.EncodeToString(derive(secret, labelPassword+role, 32))
}

// Verifier is the SCRAM-SHA-256 verifier of Password(secret, role), in the form Postgres
// stores.
func Verifier(secret []byte, role string) string {
	salt := derive(secret, labelSalt+role, 16)
	salted, err := pbkdf2.Key(sha256.New, Password(secret, role), salt, scramIterations, 32)
	if err != nil {
		panic(fmt.Sprintf("secret: key derivation failed, which only a FIPS-only mode or an impossible length can cause: %v", err))
	}
	clientKey := mac(salted, "Client Key")
	storedKey := sha256.Sum256(clientKey)
	serverKey := mac(salted, "Server Key")
	b64 := base64.StdEncoding.EncodeToString
	return fmt.Sprintf("SCRAM-SHA-256$%d:%s$%s:%s",
		scramIterations, b64(salt), b64(storedKey[:]), b64(serverKey))
}

func mac(key []byte, msg string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(msg))
	return h.Sum(nil)
}

// KeyID names the sealing key a secret derives.
func KeyID(secret []byte) []byte {
	return derive(secret, labelKeyID, keyIDSize)
}

func aead(secret []byte) cipher.AEAD {
	block, err := aes.NewCipher(derive(secret, labelSealKey, 32))
	if err != nil {
		panic(fmt.Sprintf("secret: a 32-byte key was refused: %v", err))
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		panic(fmt.Sprintf("secret: GCM was refused: %v", err))
	}
	return gcm
}

// Seal seals plaintext under the current secret, bound to aad.
func Seal(s Secrets, aad string, plaintext []byte) ([]byte, error) {
	out := make([]byte, headerSize, headerSize+len(plaintext)+tagSize)
	out[0] = version
	copy(out[1:], KeyID(s.Current))
	nonce := out[1+keyIDSize : headerSize]
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("secret: nonce: %w", err)
	}
	return aead(s.Current).Seal(out, nonce, plaintext, []byte(aad)), nil
}

// Open opens a sealed value with the secret its key identifier names.
func Open(s Secrets, aad string, sealed []byte) ([]byte, error) {
	_, plaintext, err := open(s, aad, sealed)
	return plaintext, err
}

// open returns the secret that sealed the value as well as its plaintext.
func open(s Secrets, aad string, sealed []byte) ([]byte, []byte, error) {
	if len(sealed) < minSealed || sealed[0] != version {
		return nil, nil, ErrMalformed
	}
	id := sealed[1 : 1+keyIDSize]
	var under []byte
	switch {
	case bytes.Equal(id, KeyID(s.Current)):
		under = s.Current
	case s.Previous != nil && bytes.Equal(id, KeyID(s.Previous)):
		under = s.Previous
	default:
		return nil, nil, ErrUnknownKey
	}
	plaintext, err := aead(under).Open(nil, sealed[1+keyIDSize:headerSize], sealed[headerSize:], []byte(aad))
	if err != nil {
		return nil, nil, ErrOpen
	}
	return under, plaintext, nil
}

// Reseal moves a sealed value to the current secret. A value already under it comes
// back byte for byte, with changed false.
func Reseal(s Secrets, aad string, sealed []byte) (out []byte, changed bool, err error) {
	under, plaintext, err := open(s, aad, sealed)
	if err != nil {
		return nil, false, err
	}
	if bytes.Equal(under, s.Current) {
		return sealed, false, nil
	}
	out, err = Seal(s, aad, plaintext)
	if err != nil {
		return nil, false, err
	}
	return out, true, nil
}
