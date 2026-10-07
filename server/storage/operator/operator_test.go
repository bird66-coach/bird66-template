package operator

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"math/rand"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"mentor.example/server/storage/dbtest"
	"mentor.example/server/storage/migrate"
	"mentor.example/server/storage/roles"
	"mentor.example/server/storage/secret"
)

var testSecret = []byte("OPERATOR-TEST-A-0001-xxxxxxxxxxxxxxxxxxx")

// setup migrates a private schema under a fresh prefix and returns the identity pool and a
// store over it.
func setup(t *testing.T) (*sql.DB, *Store) {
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
		Secrets: secret.Secrets{Current: testSecret}, LockKey: rand.Int63(), LockWait: 5 * time.Second,
	}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	pools, err := roles.Open(dbtest.BaseURL(t), prefix, secret.Secrets{Current: testSecret})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pools.Close() })
	db := pools.DB(roles.Identity)
	return db, New(db)
}

func TestTheStoreRoundTrips(t *testing.T) {
	_, s := setup(t)
	ctx := context.Background()
	if _, err := s.Operator(ctx); !errors.Is(err, ErrNoOperator) {
		t.Fatalf("Operator on an empty table: %v, want ErrNoOperator", err)
	}
	want := Operator{ID: "op0001", LoginIdentifier: "operator@example.test", Role: "owner"}
	got, err := s.CreateOperator(ctx, want)
	if err != nil || got != want {
		t.Fatalf("CreateOperator = %+v, %v", got, err)
	}
	again, err := s.CreateOperator(ctx, Operator{ID: "op0002", LoginIdentifier: "operator@example.test", Role: "owner"})
	if err != nil || again != want {
		t.Fatalf("a second create of the same address = %+v, %v; want the first row", again, err)
	}
	if cs, err := s.Credentials(ctx, want.ID); err != nil || len(cs) != 0 {
		t.Fatalf("Credentials before any = %v, %v", cs, err)
	}
	c := Credential{ID: []byte{1, 2, 3}, OperatorID: want.ID, PublicKey: []byte{9, 8, 7}, BackupEligible: true}
	if err := s.AddCredential(ctx, c); err != nil {
		t.Fatal(err)
	}
	if err := s.AddCredential(ctx, c); !errors.Is(err, ErrCredentialTaken) {
		t.Fatalf("a duplicate credential: %v, want ErrCredentialTaken", err)
	}
	read, err := s.Credential(ctx, c.ID)
	if err != nil || !bytes.Equal(read.PublicKey, c.PublicKey) || read.OperatorID != c.OperatorID || !read.BackupEligible {
		t.Fatalf("Credential = %+v, %v", read, err)
	}
	if _, err := s.Credential(ctx, []byte{4}); !errors.Is(err, ErrNoCredential) {
		t.Fatalf("an unknown credential: %v, want ErrNoCredential", err)
	}
	if cs, err := s.Credentials(ctx, want.ID); err != nil || len(cs) != 1 {
		t.Fatalf("Credentials = %v, %v", cs, err)
	}
	if _, err := s.CreateOperator(ctx, Operator{ID: "op0003", LoginIdentifier: "other@example.test", Role: "owner"}); !errors.Is(err, ErrTwoOperators) {
		t.Fatalf("a second operator: %v, want ErrTwoOperators", err)
	}
}

func TestTheIdentityRoleHoldsOnlyItsGrants(t *testing.T) {
	db, s := setup(t)
	ctx := context.Background()
	if _, err := s.CreateOperator(ctx, Operator{ID: "op0001", LoginIdentifier: "operator@example.test", Role: "owner"}); err != nil {
		t.Fatal(err)
	}
	if err := s.AddCredential(ctx, Credential{ID: []byte{1}, OperatorID: "op0001", PublicKey: []byte{2}}); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		`UPDATE operator_user SET role = 'x'`,
		`DELETE FROM operator_user`,
		`UPDATE operator_credential SET backup_eligible = true`,
		`DELETE FROM operator_credential`,
		`SELECT count(*) FROM setup_agent_token`,
	} {
		_, err := db.ExecContext(ctx, stmt)
		var pg *pgconn.PgError
		if !errors.As(err, &pg) || pg.Code != "42501" {
			t.Errorf("%s: %v, want a permission refusal", stmt, err)
		}
	}
}
