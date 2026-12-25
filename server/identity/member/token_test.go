package member

import (
	"bytes"
	"context"
	"crypto"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	mathrand "math/rand"
	"strings"
	"sync"
	"testing"
	"time"

	"mentor.example/server/storage/dbtest"
	storemember "mentor.example/server/storage/member"
	"mentor.example/server/storage/migrate"
	"mentor.example/server/storage/roles"
	"mentor.example/server/storage/secret"
)

// signedIn is a world with one member signed in, and that member's token.
func signedIn(t *testing.T) (*world, string) {
	t.Helper()
	w := open(t)
	held, code := w.coded(t, alice)
	return w, w.verify(t, held, code, nil)
}

func enc(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }

func dec(t *testing.T, s string) string {
	t.Helper()
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestTheToken(t *testing.T) {
	w, token := signedIn(t)
	live := w.store.Keys[storemember.SignInToken][0]
	key := ed25519.NewKeyFromSeed(live.Private)
	parts := strings.Split(token, ".")
	if got, want := dec(t, parts[0]), `{"alg":"EdDSA","typ":"sign-in+jwt","kid":"`+live.ID+`"}`; got != want {
		t.Errorf("the header is %s, want %s", got, want)
	}
	at := w.clock().Unix()
	member := w.store.Rows[alice]
	want := fmt.Sprintf(`{"iss":"%s","aud":"%s","sub":"%s","iat":%d,"exp":%d}`, origin, origin, member, at, at+30*24*3600)
	if got := dec(t, parts[1]); got != want {
		t.Errorf("the claims are %s, want %s", got, want)
	}
	se, err := w.Check(t.Context(), token)
	if err != nil || se.Member != member || !se.SignedInAt.Equal(w.clock()) {
		t.Fatalf("Check = %+v, %v", se, err)
	}

	sign := func(k ed25519.PrivateKey, header, body string) string {
		signed := enc(header) + "." + enc(body)
		return signed + "." + base64.RawURLEncoding.EncodeToString(ed25519.Sign(k, []byte(signed)))
	}
	header := dec(t, parts[0])
	with := func(change func(*claims)) string {
		var c claims
		if err := json.Unmarshal([]byte(want), &c); err != nil {
			t.Fatal(err)
		}
		change(&c)
		b, _ := json.Marshal(c)
		return sign(key, header, string(b))
	}
	if _, err := w.Check(t.Context(), with(func(*claims) {})); err != nil {
		t.Fatalf("the control, signed here: %v", err)
	}
	_, stranger, _ := ed25519.GenerateKey(rand.Reader)
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	rs256 := enc(`{"alg":"RS256","typ":"sign-in+jwt","kid":"`+live.ID+`"}`) + "." + parts[1]
	sum := sha256.Sum256([]byte(rs256))
	rsaSig, err := rsa.SignPKCS1v15(rand.Reader, rsaKey, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	raw := dec(t, parts[2])
	const month = 30 * 24 * 3600
	for name, bad := range map[string]string{
		"nothing":                       "",
		"two parts":                     parts[0] + "." + parts[1],
		"four parts":                    token + ".",
		"another member":                parts[0] + "." + enc(strings.Replace(want, string(member), strings.Repeat("a", 26), 1)) + "." + parts[2],
		"a later iat":                   parts[0] + "." + enc(strings.Replace(want, `"iat":`, `"iat":1`, 1)) + "." + parts[2],
		"a later exp":                   parts[0] + "." + enc(strings.Replace(want, `"exp":`, `"exp":1`, 1)) + "." + parts[2],
		"a signature altered":           parts[0] + "." + parts[1] + "." + enc(string(raw[0]^1)+raw[1:]),
		"a signature cut short":         parts[0] + "." + parts[1] + "." + enc(raw[:63]),
		"no signature":                  parts[0] + "." + parts[1] + ".",
		"another key under this kid":    sign(stranger, header, want),
		"a kid that is not live":        sign(key, strings.Replace(header, live.ID, strings.Repeat("a", 26), 1), want),
		"alg none":                      enc(`{"alg":"none","typ":"sign-in+jwt","kid":"`+live.ID+`"}`) + "." + parts[1] + ".",
		"alg none, signed by the key":   sign(key, `{"alg":"none","typ":"sign-in+jwt","kid":"`+live.ID+`"}`, want),
		"RS256":                         rs256 + "." + base64.RawURLEncoding.EncodeToString(rsaSig),
		"RS256's header, signed by it":  sign(key, `{"alg":"RS256","typ":"sign-in+jwt","kid":"`+live.ID+`"}`, want),
		"the same header, spaced":       sign(key, strings.Replace(header, ",", ", ", 1), want),
		"past 1,024 bytes":              sign(key, header, want+strings.Repeat(" ", 1024)),
		"another issuer":                with(func(c *claims) { c.Issuer = "https://other.example.test" }),
		"another audience":              with(func(c *claims) { c.Audience = "https://other.example.test" }),
		"an iat in the future":          with(func(c *claims) { c.IssuedAt++ }),
		"an exp thirty-one days on":     with(func(c *claims) { c.ExpiresAt += 24 * 3600 }),
		"an exp a second past thirty":   with(func(c *claims) { c.ExpiresAt++ }),
		"expired":                       with(func(c *claims) { c.IssuedAt -= month; c.ExpiresAt -= month }),
		"claims that are not an object": sign(key, header, `"x"`),
	} {
		if _, err := w.Check(t.Context(), bad); !errors.Is(err, ErrSignedOut) {
			t.Errorf("%s: %v, want ErrSignedOut", name, err)
		}
	}

	w.pass(29 * 24 * time.Hour)
	if _, err := w.Check(t.Context(), token); err != nil {
		t.Errorf("on the twenty-ninth day: %v", err)
	}
	w.pass(2 * 24 * time.Hour)
	if _, err := w.Check(t.Context(), token); !errors.Is(err, ErrSignedOut) {
		t.Errorf("on the thirty-first day: %v, want ErrSignedOut", err)
	}
}

func TestTheTokenNeedsItsMember(t *testing.T) {
	w, token := signedIn(t)
	w.store.Err = errPlanted
	if _, err := w.Check(t.Context(), token); !errors.Is(err, ErrUnavailable) {
		t.Errorf("a store that fails: %v, want ErrUnavailable", err)
	}
	w.store.Err = nil
	if _, err := w.Check(t.Context(), token); err != nil {
		t.Errorf("the store is back: %v", err)
	}
	delete(w.store.Rows, alice)
	if _, err := w.Check(t.Context(), token); !errors.Is(err, ErrSignedOut) {
		t.Errorf("the row is gone: %v, want ErrSignedOut", err)
	}

	// The keys are the store's too: a process that has read none yet does not take a store
	// that fails for a member who is signed out.
	fresh := open(t)
	fresh.store.Err = errPlanted
	if _, err := fresh.Check(t.Context(), token); !errors.Is(err, ErrUnavailable) {
		t.Errorf("a store that fails before the keys are read: %v, want ErrUnavailable", err)
	}
	fresh.store.Err = nil
	if _, err := fresh.Check(t.Context(), token); !errors.Is(err, ErrSignedOut) || len(fresh.store.Keys[storemember.SignInToken]) != 0 {
		t.Errorf("a token where no key was ever made: %v, with %d keys", err, len(fresh.store.Keys[storemember.SignInToken]))
	}
}

// TestTheSigningKey runs over the real store and a database: the key is sealed there.
func TestTheSigningKey(t *testing.T) {
	super, real := database(t)
	ctx := t.Context()
	over := func() *world {
		w := open(t)
		s, err := New(real, w.sender, w.settings)
		if err != nil {
			t.Fatal(err)
		}
		s.pause = w.pause
		w.Service = s
		return w
	}

	first := over()
	type try struct{ held, code string }
	var tries []try
	for i := range 2 {
		held, code := first.coded(t, fmt.Sprintf("m%d@example.test", i))
		tries = append(tries, try{held, code})
	}
	tokens := make([]string, 2)
	var wg sync.WaitGroup
	for i, c := range tries {
		wg.Go(func() {
			var err error
			if tokens[i], err = first.VerifyCode(context.Background(), c.held, c.code, ip); err != nil {
				t.Errorf("sign-in %d: %v", i, err)
			}
		})
	}
	wg.Wait()
	var n int
	var id string
	var sealed []byte
	if err := super.QueryRowContext(ctx, `SELECT count(*), min(key_id) FROM sealed_key WHERE purpose = 'sign_in_token'`).Scan(&n, &id); err != nil || n != 1 {
		t.Fatalf("%d keys, %v; want one after two first sign-ins at once", n, err)
	}
	if strings.Count(first.log.String(), "sign-in key created") != 1 {
		t.Error("the log does not say once that a key was made")
	}
	if err := super.QueryRowContext(ctx, `SELECT private_key_sealed FROM sealed_key`).Scan(&sealed); err != nil {
		t.Fatal(err)
	}
	seed := (*first.Keys.held.Load())[0].Key.key.Seed()
	if bytes.Contains(sealed, seed) || len(sealed) <= len(seed) {
		t.Error("the column holds the seed in the clear")
	}

	// A second process reads the key that is there, and makes none. It signs somebody in
	// before it has read a key for anything else.
	second := over()
	held, code := second.coded(t, alice)
	second.verify(t, held, code, nil)
	for i, token := range tokens {
		if _, err := second.Check(ctx, token); err != nil {
			t.Errorf("token %d in a second process: %v", i, err)
		}
	}
	if err := super.QueryRowContext(ctx, `SELECT count(*) FROM sealed_key`).Scan(&n); err != nil || n != 1 {
		t.Errorf("%d keys, %v; want the one that was there", n, err)
	}

	// Beside a newer key the older still verifies; once retired it does not.
	newer, err := second.Keys.fresh()
	if err != nil {
		t.Fatal(err)
	}
	newer.CreatedAt = newer.CreatedAt.Add(time.Hour)
	if err := real.AddSigningKey(ctx, storemember.SignInToken, newer); err != nil {
		t.Fatal(err)
	}
	if _, err := over().Check(ctx, tokens[0]); err != nil {
		t.Errorf("the older key, still live: %v", err)
	}
	if _, err := super.ExecContext(ctx, `UPDATE sealed_key SET retired_at = '2026-12-25T00:00:00Z', retirement_seq = 1 WHERE key_id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := over().Check(ctx, tokens[0]); !errors.Is(err, ErrSignedOut) {
		t.Errorf("a retired key's token: %v, want ErrSignedOut", err)
	}
}

// database migrates a private schema under a fresh prefix, and returns the superuser's
// handle and the identity role's store.
func database(t *testing.T) (*sql.DB, *storemember.Store) {
	t.Helper()
	ctx := context.Background()
	super, superURL := dbtest.OpenWithURL(t)
	var schema string
	if err := super.QueryRowContext(ctx, `SELECT current_schema()`).Scan(&schema); err != nil {
		t.Fatal(err)
	}
	prefix := dbtest.RolePrefix(t)
	secrets := secret.Secrets{Current: []byte("MEMBER-DOOR-TEST-0001-xxxxxxxxxxxxxxxxxx")}
	if _, err := migrate.Run(ctx, migrate.Options{
		SuperuserURL: superURL, Schema: schema, Prefix: prefix,
		Secrets: secrets, LockKey: mathrand.Int63(), LockWait: 5 * time.Second,
	}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	pools, err := roles.Open(dbtest.BaseURL(t), prefix, secrets)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pools.Close() })
	return super, storemember.New(pools.DB(roles.Identity), secrets)
}
