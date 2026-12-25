package member

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"mentor.example/server/storage/dbtest"
	"mentor.example/server/storage/migrate"
	"mentor.example/server/storage/roles"
	"mentor.example/server/storage/secret"
)

var testSecrets = secret.Secrets{Current: []byte("MEMBER-TEST-A-0001-xxxxxxxxxxxxxxxxxxxxx")}

// setup migrates a private schema under a fresh prefix and returns the superuser's handle,
// the identity role's pool and a store over it.
func setup(t *testing.T) (super, identity *sql.DB, s *Store) {
	t.Helper()
	ctx := context.Background()
	super, superURL := dbtest.OpenWithURL(t)
	var schema string
	if err := super.QueryRowContext(ctx, `SELECT current_schema()`).Scan(&schema); err != nil {
		t.Fatal(err)
	}
	prefix := dbtest.RolePrefix(t)
	if _, err := migrate.Run(ctx, migrate.Options{
		SuperuserURL: superURL, Schema: schema, Prefix: prefix,
		Secrets: testSecrets, LockKey: rand.Int63(), LockWait: 5 * time.Second,
	}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	pools, err := roles.Open(dbtest.BaseURL(t), prefix, testSecrets)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pools.Close() })
	identity = pools.DB(roles.Identity)
	return super, identity, New(identity, testSecrets)
}

func id(c string) string { return strings.Repeat(c, 26) }

func TestTheMemberStore(t *testing.T) {
	super, identity, s := setup(t)
	ctx := context.Background()
	at := time.Date(2026, 12, 25, 1, 2, 3, 0, time.UTC)
	const first, second = LoginIdentifier("first@example.test"), LoginIdentifier("second@example.test")

	if _, err := s.ByLogin(ctx, first); !errors.Is(err, ErrNoMember) {
		t.Fatalf("a lookup in an empty table: %v, want ErrNoMember", err)
	}
	if err := s.Create(ctx, MemberID(id("a")), first, Pseudonym(id("b")), at); err != nil {
		t.Fatal(err)
	}
	if err := s.Create(ctx, MemberID(id("c")), second, Pseudonym(id("d")), at); err != nil {
		t.Fatal(err)
	}
	// The same address again: no error, no second row, and the first row's identifier.
	if err := s.Create(ctx, MemberID(id("e")), first, Pseudonym(id("f")), at); err != nil {
		t.Fatalf("a second create of the same address: %v", err)
	}
	for login, want := range map[LoginIdentifier]MemberID{first: MemberID(id("a")), second: MemberID(id("c"))} {
		if got, err := s.ByLogin(ctx, login); err != nil || got != want {
			t.Errorf("ByLogin(%s) = %q, %v; want %q", login, got, err, want)
		}
	}
	if _, err := s.ByLogin(ctx, "third@example.test"); !errors.Is(err, ErrNoMember) {
		t.Errorf("a lookup of an address nobody has: %v, want ErrNoMember", err)
	}
	var rows int
	var pseudonym string
	var created time.Time
	if err := super.QueryRowContext(ctx, `SELECT count(*) FROM member`).Scan(&rows); err != nil || rows != 2 {
		t.Errorf("%d rows, %v; want two", rows, err)
	}
	if err := super.QueryRowContext(ctx, `SELECT pseudonym, created_at FROM member WHERE member_id = $1`, id("a")).Scan(&pseudonym, &created); err != nil ||
		pseudonym != id("b") || !created.Equal(at) {
		t.Errorf("the row holds %q at %v, %v", pseudonym, created, err)
	}
	for who, want := range map[MemberID]bool{MemberID(id("a")): true, MemberID(id("e")): false} {
		if there, err := s.Exists(ctx, who); err != nil || there != want {
			t.Errorf("Exists(%s) = %v, %v; want %v", who, there, err, want)
		}
	}

	for _, stmt := range []string{
		`UPDATE member SET login_identifier = 'x'`, `DELETE FROM member`,
		`UPDATE sealed_key SET purpose = 'id_token'`, `DELETE FROM sealed_key`,
		`UPDATE sealed_key SET private_key_sealed = '\x00'`, `UPDATE host_link SET member_id = 'x'`, `DELETE FROM host_link`,
	} {
		_, err := identity.ExecContext(ctx, stmt)
		var pg *pgconn.PgError
		if !errors.As(err, &pg) || pg.Code != "42501" {
			t.Errorf("%s: %v, want a permission refusal", stmt, err)
		}
	}

	// A CHECK's refusal quotes the failing row; the store's error carries the SQLSTATE alone.
	const planted = "Planted@example.test"
	err := s.Create(ctx, MemberID(id("g")), planted, Pseudonym(id("h")), at)
	if !errors.Is(err, ErrStore) || !strings.Contains(err.Error(), "23514") {
		t.Fatalf("a row the CHECK refuses: %v, want ErrStore with its SQLSTATE", err)
	}
	if strings.Contains(strings.ToLower(err.Error()), "planted") || strings.Contains(err.Error(), id("g")) {
		t.Errorf("the error quotes the row: %v", err)
	}
	stopped, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.ByLogin(stopped, first); !errors.Is(err, ErrStore) || !errors.Is(err, context.Canceled) || strings.Contains(err.Error(), string(first)) {
		t.Errorf("a cancelled lookup: %v", err)
	}
}

func TestTheSigningKeysAreSealed(t *testing.T) {
	super, identity, s := setup(t)
	ctx := context.Background()
	at := time.Date(2026, 12, 25, 1, 2, 3, 0, time.UTC)
	if keys, err := s.SigningKeys(ctx, SignInToken, at); err != nil || len(keys) != 0 {
		t.Fatalf("SigningKeys on an empty table = %v, %v", keys, err)
	}
	older := SigningKey{ID: id("a"), Private: bytes.Repeat([]byte{7}, 32), CreatedAt: at}
	newer := SigningKey{ID: id("b"), Private: bytes.Repeat([]byte{8}, 32), CreatedAt: at.Add(time.Hour)}
	retired := SigningKey{ID: id("c"), Private: bytes.Repeat([]byte{9}, 32), CreatedAt: at.Add(2 * time.Hour)}
	for _, k := range []SigningKey{older, newer, retired} {
		if err := s.AddSigningKey(ctx, SignInToken, k); err != nil {
			t.Fatal(err)
		}
	}
	for _, stmt := range []string{
		`UPDATE sealed_key SET retired_at = '2026-12-25T01:02:03Z', retirement_seq = 1 WHERE key_id = '` + retired.ID + `'`,
		// Another purpose's key is not this store's to read: it would not even open here.
		`INSERT INTO sealed_key (key_id, purpose, private_key_sealed, created_at) VALUES ('` + id("d") + `', 'id_token', '\x00', now())`,
	} {
		if _, err := super.ExecContext(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	var sealed []byte
	if err := super.QueryRowContext(ctx, `SELECT private_key_sealed FROM sealed_key WHERE key_id = $1`, older.ID).Scan(&sealed); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sealed, older.Private) {
		t.Error("the column holds the seed in the clear")
	}
	keys, err := s.SigningKeys(ctx, SignInToken, at)
	if err != nil || len(keys) != 2 || keys[0].ID != newer.ID || keys[1].ID != older.ID ||
		!bytes.Equal(keys[0].Private, newer.Private) || !bytes.Equal(keys[1].Private, older.Private) {
		t.Fatalf("SigningKeys = %d keys, %v; want the two live ones, the newest first", len(keys), err)
	}
	if _, err := New(identity, secret.Secrets{Current: []byte("ANOTHER-SECRET-0001-xxxxxxxxxxxxxxxxxxxx")}).SigningKeys(ctx, SignInToken, at); !errors.Is(err, ErrStore) {
		t.Errorf("keys sealed under another secret: %v, want ErrStore", err)
	}
}
