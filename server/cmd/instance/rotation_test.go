package main

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"math/rand"
	"net/http"
	"strings"
	"testing"
	"time"

	"mentor.example/server/storage/dbtest"
	"mentor.example/server/storage/migrate"
	"mentor.example/server/storage/roles"
	"mentor.example/server/storage/secret"
)

// logShows waits up to n retry intervals for a line in a copy's log.
func logShows(c *running, line string, n int) bool {
	deadline := time.Now().Add(time.Duration(n) * retry)
	for time.Now().Before(deadline) {
		if strings.Contains(c.out.String(), line) {
			return true
		}
		time.Sleep(retry / 5)
	}
	return strings.Contains(c.out.String(), line)
}

// A rotation from secret A to secret B, with the instance first and the migrator second,
// as the operator's order runs it.
func TestARotationEndToEnd(t *testing.T) {
	dbtest.RequirePasswordAuth(t)
	super, base, prefix, superURL, schemaName := migrated(t)
	ctx := context.Background()
	a, b, c := newSecret(t), newSecret(t), newSecret(t)
	console := roles.Name(prefix, roles.Console)

	// 1. The first run, under A.
	runMigrator(t, superURL, schemaName, prefix, secret.Secrets{Current: a})

	// 2. A sealed value under A, in a table the owner made and wrote.
	sealed, err := secret.Seal(secret.Secrets{Current: a}, "rotation_probe.v_sealed", []byte("a signing key"))
	if err != nil {
		t.Fatal(err)
	}
	owner, err := super.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []struct {
		sql  string
		args []any
	}{
		{`SET ROLE "` + roles.Name(prefix, roles.Owner) + `"`, nil},
		{`CREATE TABLE rotation_probe (v_sealed bytea)`, nil},
		{`INSERT INTO rotation_probe VALUES ($1)`, []any{sealed}},
		{`RESET ROLE`, nil},
	} {
		if _, err := owner.ExecContext(ctx, stmt.sql, stmt.args...); err != nil {
			t.Fatalf("%s: %v", stmt.sql, err)
		}
	}
	owner.Close()

	// 3. The instance is given B beside A before the migrator runs under B.
	copyBA := start(t, testConfig(base, secret.Secrets{Current: b, Previous: a}), prefix, rand.Int63())
	eventually(t, copyBA.base+"/readyz", http.StatusOK)
	if !logShows(copyBA, `msg="previous secret in use"`, 10) {
		t.Errorf("step 3: the copy under {B, A} does not say it uses the previous secret:\n%s", copyBA.out.String())
	}

	// 4. A session opened with A.
	underA, err := roles.Open(base, prefix, secret.Secrets{Current: a})
	if err != nil {
		t.Fatal(err)
	}
	defer underA.Close()
	held, err := underA.DB(roles.Console).Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	if _, err := held.ExecContext(ctx, `SELECT 1`); err != nil {
		t.Fatal(err)
	}

	// 5. The migrator runs under B beside A.
	res := runMigrator(t, superURL, schemaName, prefix, secret.Secrets{Current: b, Previous: a})
	if res.Changed != 5 || res.Resealed != 1 || res.Ended < 2 {
		t.Errorf("step 5: Changed %d, Resealed %d, Ended %d; want 5, 1, at least 2", res.Changed, res.Resealed, res.Ended)
	}

	// 6. A's sessions and logins are gone.
	if _, err := held.ExecContext(ctx, `SELECT 1`); err == nil {
		t.Error("step 6: the session opened with A still works")
	}
	onlyA, err := roles.Open(base, prefix, secret.Secrets{Current: a})
	if err != nil {
		t.Fatal(err)
	}
	defer onlyA.Close()
	if err := onlyA.DB(roles.Console).PingContext(ctx); !errors.Is(err, roles.ErrLoginRefused) {
		t.Errorf("step 6: a login with A alone = %v, want ErrLoginRefused", err)
	}

	// 7. The copy logs in again with B, and says so.
	if !logShows(copyBA, `msg="previous secret no longer in use"`, 10) {
		t.Errorf("step 7: the copy does not say it stopped using the previous secret:\n%s", copyBA.out.String())
	}
	within(t, copyBA.base+"/readyz", http.StatusOK, 10)

	// 8. The sealed value moved to B.
	var moved []byte
	if err := super.QueryRowContext(ctx, `SELECT v_sealed FROM rotation_probe`).Scan(&moved); err != nil {
		t.Fatal(err)
	}
	if len(moved) < 9 || !bytes.Equal(moved[1:9], secret.KeyID(b)) {
		t.Error("step 8: the sealed value does not carry B's key identifier")
	}
	if _, err := secret.Open(secret.Secrets{Current: b}, "rotation_probe.v_sealed", moved); err != nil {
		t.Errorf("step 8: the sealed value does not open under B: %v", err)
	}

	// 9. A is removed from both: the next run changes nothing, and a copy under B alone
	// never falls back.
	copyBA.stop(t)
	res = runMigrator(t, superURL, schemaName, prefix, secret.Secrets{Current: b})
	if res.Changed != 0 || res.Resealed != 0 || res.Ended != 0 {
		t.Errorf("step 9: Changed %d, Resealed %d, Ended %d; want none", res.Changed, res.Resealed, res.Ended)
	}
	copyB := start(t, testConfig(base, secret.Secrets{Current: b}), prefix, rand.Int63())
	eventually(t, copyB.base+"/readyz", http.StatusOK)
	if strings.Contains(copyB.out.String(), `msg="previous secret in use"`) {
		t.Errorf("step 9: the copy under B alone says it uses the previous secret:\n%s", copyB.out.String())
	}
	copyB.stop(t)

	// 10. A run under a secret the sealed value was never under stops before any password
	// changes.
	_, err = migrate.Run(ctx, migrate.Options{
		SuperuserURL: superURL, Schema: schemaName, Prefix: prefix,
		Secrets: secret.Secrets{Current: c}, LockKey: rand.Int63(), LockWait: 5 * time.Second,
	})
	if !errors.Is(err, migrate.ErrUnknownSeal) {
		t.Errorf("step 10: a run under C = %v, want ErrUnknownSeal", err)
	}
	var stored sql.NullString
	if err := super.QueryRowContext(ctx, `SELECT rolpassword FROM pg_authid WHERE rolname = $1`, console).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored.String != secret.Verifier(b, console) {
		t.Error("step 10: the console role's password is no longer B's")
	}
}
