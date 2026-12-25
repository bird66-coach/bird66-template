package member

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"strings"
	"time"

	"mentor.example/server/identity"
	storemember "mentor.example/server/storage/member"
)

// Session is a live sign-in, as a route that serves a member is given it.
type Session struct {
	Member storemember.MemberID
	// SignedInAt is the moment of the sign-in, which nothing moves.
	SignedInAt time.Time
}

// maxToken is the longest token that is read at all, in bytes.
const maxToken = 1024

// claims are the token's, and there are no others.
type claims struct {
	Issuer    string `json:"iss"`
	Audience  string `json:"aud"`
	Subject   string `json:"sub"`
	IssuedAt  int64  `json:"iat"`
	ExpiresAt int64  `json:"exp"`
}

// signer is one live key, with the one header a token signed by it carries.
type signer struct {
	key    ed25519.PrivateKey
	header string
}

// b64 refuses an encoding with stray trailing bits, so that a token has one form.
var b64 = base64.RawURLEncoding.Strict()

func newSigner(k storemember.SigningKey) (signer, bool) {
	if len(k.Seed) != ed25519.SeedSize {
		return signer{}, false
	}
	return signer{
		key:    ed25519.NewKeyFromSeed(k.Seed),
		header: b64.EncodeToString([]byte(`{"alg":"EdDSA","typ":"sign-in+jwt","kid":"` + k.ID + `"}`)),
	}, true
}

// token signs a sign-in token for a member with the newest live key: a compact JWS, valid
// for thirty days from now and never extended.
func (s *Service) token(ctx context.Context, id storemember.MemberID) (string, error) {
	keys, err := s.signers(ctx, true)
	if err != nil {
		return "", err
	}
	now := s.settings.Now()
	body, err := json.Marshal(claims{
		Issuer: s.settings.Origin, Audience: s.settings.Origin, Subject: string(id),
		IssuedAt: now.Unix(), ExpiresAt: now.Unix() + int64(TokenLifetime/time.Second),
	})
	if err != nil {
		return "", ErrUnavailable
	}
	signed := keys[0].header + "." + b64.EncodeToString(body)
	return signed + "." + b64.EncodeToString(ed25519.Sign(keys[0].key, []byte(signed))), nil
}

// Check reads a sign-in token and asks for its member's row. It returns ErrSignedOut for a
// token that is not good, or whose member is gone, and ErrUnavailable when the store does
// not answer.
//
// The header is never decoded. It is compared, as bytes, with the one header each live key
// writes, so the token's own word for its algorithm decides nothing.
func (s *Service) Check(ctx context.Context, token string) (Session, error) {
	parts := strings.Split(token, ".")
	if len(token) > maxToken || len(parts) != 3 {
		return Session{}, ErrSignedOut
	}
	keys, err := s.signers(ctx, false)
	if err != nil {
		return Session{}, err
	}
	sig, err := b64.DecodeString(parts[2])
	if err != nil {
		return Session{}, ErrSignedOut
	}
	good := false
	for _, k := range keys {
		if parts[0] == k.header {
			good = ed25519.Verify(k.key.Public().(ed25519.PublicKey), []byte(parts[0]+"."+parts[1]), sig)
			break
		}
	}
	if !good {
		return Session{}, ErrSignedOut
	}
	body, err := b64.DecodeString(parts[1])
	if err != nil {
		return Session{}, ErrSignedOut
	}
	var c claims
	if json.Unmarshal(body, &c) != nil {
		return Session{}, ErrSignedOut
	}
	now := s.settings.Now().Unix()
	switch {
	case c.Issuer != s.settings.Origin, c.Audience != s.settings.Origin:
		return Session{}, ErrSignedOut
	case c.IssuedAt > now, c.ExpiresAt <= now, c.ExpiresAt-c.IssuedAt > int64(TokenLifetime/time.Second):
		return Session{}, ErrSignedOut
	}
	id := storemember.MemberID(c.Subject)
	there, err := s.store.Exists(ctx, id)
	if err != nil {
		return Session{}, ErrUnavailable
	}
	if !there {
		return Session{}, ErrSignedOut
	}
	return Session{Member: id, SignedInAt: time.Unix(c.IssuedAt, 0).UTC()}, nil
}

// signers returns the live keys, the newest first. The store is read until it holds one,
// and what it held is then kept in memory. With mayMake set and no key there, one is
// made: that is the instance's first sign-in.
func (s *Service) signers(ctx context.Context, mayMake bool) ([]signer, error) {
	if held := s.keys.Load(); held != nil {
		return *held, nil
	}
	s.keysMu.Lock()
	defer s.keysMu.Unlock()
	if held := s.keys.Load(); held != nil {
		return *held, nil
	}
	rows, err := s.store.SigningKeys(ctx)
	if err != nil {
		return nil, ErrUnavailable
	}
	if len(rows) == 0 {
		if !mayMake {
			return nil, nil
		}
		k, err := newKey(s.settings.Now())
		if err != nil {
			return nil, ErrUnavailable
		}
		if err := s.store.AddSigningKey(ctx, k); err != nil {
			return nil, ErrUnavailable
		}
		s.settings.Log.Info("sign-in key created")
		rows = append(rows, k)
	}
	var out []signer
	for _, k := range rows {
		one, ok := newSigner(k)
		if !ok {
			return nil, ErrUnavailable
		}
		out = append(out, one)
	}
	s.keys.Store(&out)
	return out, nil
}

func newKey(now time.Time) (storemember.SigningKey, error) {
	id, err := identity.NewID()
	if err != nil {
		return storemember.SigningKey{}, err
	}
	seed := make([]byte, ed25519.SeedSize)
	if _, err := rand.Read(seed); err != nil {
		return storemember.SigningKey{}, err
	}
	return storemember.SigningKey{ID: id, Seed: seed, CreatedAt: now}, nil
}
