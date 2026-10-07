package console

import (
	"context"
	"database/sql"
	"errors"
	"math/rand"
	"strings"
	"testing"
	"time"

	"mentor.example/server/storage/dbtest"
	"mentor.example/server/storage/migrate"
	"mentor.example/server/storage/roles"
	"mentor.example/server/storage/secret"
)

var testSecret = []byte("CONSOLE-TEST-A-0001-xxxxxxxxxxxxxxxxxxxx")

// setup migrates a private schema under a fresh prefix and returns the superuser's
// connection and a store over the console pool.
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
	// roles.Open refuses a URL with credentials; BaseURL strips them.
	pools, err := roles.Open(dbtest.BaseURL(t), prefix, secret.Secrets{Current: testSecret})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pools.Close() })
	return super, New(pools.DB(roles.Console))
}

func rows(t *testing.T, super *sql.DB) int {
	t.Helper()
	var n int
	if err := super.QueryRowContext(context.Background(), `SELECT count(*) FROM event_log`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestPackLoadedAppendsOneEvent(t *testing.T) {
	super, store := setup(t)
	ctx := context.Background()
	hash := strings.Repeat("ab", 32)
	if err := store.PackLoaded(ctx, "2026-10-04.1", hash); err != nil {
		t.Fatalf("PackLoaded: %v", err)
	}
	if n := rows(t, super); n != 1 {
		t.Fatalf("the log holds %d rows, want 1", n)
	}
	var (
		eventType, version, packHash         string
		pseudonym, session, modality, prompt sql.NullString
	)
	if err := super.QueryRowContext(ctx,
		`SELECT event_type, version, pack_hash, pseudonym, session_id, modality, prompt_hash FROM event_log`).
		Scan(&eventType, &version, &packHash, &pseudonym, &session, &modality, &prompt); err != nil {
		t.Fatal(err)
	}
	if eventType != "pack_loaded" || version != "2026-10-04.1" || packHash != hash {
		t.Errorf("the row is %q %q %q", eventType, version, packHash)
	}
	if pseudonym.Valid || session.Valid || modality.Valid || prompt.Valid {
		t.Errorf("the row carries a pseudonym, session, modality or prompt hash: %v %v %v %v", pseudonym, session, modality, prompt)
	}
	var ok bool
	var checked int64
	if err := super.QueryRowContext(ctx, `SELECT ok, rows_checked FROM verify_chain('event_log')`).Scan(&ok, &checked); err != nil {
		t.Fatal(err)
	}
	if !ok || checked != 1 {
		t.Errorf("verify_chain reads ok=%v over %d rows, want true over 1", ok, checked)
	}
}

func TestPackLoadedRefusesAVersionOutOfBounds(t *testing.T) {
	super, store := setup(t)
	err := store.PackLoaded(context.Background(), "2026-10-04.1+build", strings.Repeat("ab", 32))
	if !errors.Is(err, ErrAppend) {
		t.Fatalf("PackLoaded = %v, want ErrAppend", err)
	}
	if strings.Contains(err.Error(), "+build") {
		t.Errorf("the error quotes the value: %v", err)
	}
	if n := rows(t, super); n != 0 {
		t.Fatalf("the log holds %d rows after a refused append, want 0", n)
	}
}
