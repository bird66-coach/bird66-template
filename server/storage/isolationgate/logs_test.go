package isolationgate

import (
	"context"
	crand "crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"mentor.example/server/storage/dbtest"
	"mentor.example/server/storage/lifetime"
	"mentor.example/server/storage/migrate"
	"mentor.example/server/storage/roles"
	"mentor.example/server/storage/secret"
)

// migrated makes a database of its own, migrates it with the real migrator into the
// schema instance, and returns a superuser handle to it, its URL and the run's role
// prefix.
func migrated(t *testing.T) (*sql.DB, string, string) {
	t.Helper()
	prefix := dbtest.RolePrefix(t) // before Database: the database is dropped first
	url := dbtest.Database(t)
	raw := make([]byte, 40)
	if _, err := crand.Read(raw); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if _, err := migrate.Run(ctx, migrate.Options{
		SuperuserURL: url,
		Schema:       migrate.Schema,
		Prefix:       prefix,
		Secrets:      secret.Secrets{Current: []byte(hex.EncodeToString(raw[:32]))},
		LockKey:      int64(binary.BigEndian.Uint64(raw[32:])),
		LockWait:     5 * time.Second,
	}); err != nil {
		t.Fatalf("migrate.Run: %v", err)
	}
	db, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db, url, prefix
}

// pseudonym is a fresh identifier in the bounds' shape: 128 random bits, lowercase
// base32 without padding.
func pseudonym(t *testing.T) string {
	t.Helper()
	raw := make([]byte, 16)
	if _, err := crand.Read(raw); err != nil {
		t.Fatal(err)
	}
	return strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(raw))
}

// digest is a fresh hash in the bounds' shape.
func digest(t *testing.T) string {
	t.Helper()
	raw := make([]byte, 16)
	if _, err := crand.Read(raw); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// begin starts a transaction acting as role ("" for the superuser), with the schema on
// its search path. The caller rolls it back or commits it.
func begin(t *testing.T, db *sql.DB, role string) *sql.Tx {
	t.Helper()
	tx, err := db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if role != "" {
		mustExec(t, tx, `SET LOCAL ROLE `+quote(role))
	}
	mustExec(t, tx, `SET LOCAL search_path TO `+quote(migrate.Schema))
	return tx
}

type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func mustExec(t *testing.T, x execer, stmt string, args ...any) {
	t.Helper()
	if _, err := x.ExecContext(context.Background(), stmt, args...); err != nil {
		t.Fatalf("%s: %v", stmt, err)
	}
}

// chain is what verify_chain reports.
type chain struct {
	ok   bool
	rows int64
	bad  sql.NullInt64
}

func (c chain) String() string {
	if c.bad.Valid {
		return fmt.Sprintf("(%v, %d, %d)", c.ok, c.rows, c.bad.Int64)
	}
	return fmt.Sprintf("(%v, %d, NULL)", c.ok, c.rows)
}

func sound(rows int64) chain { return chain{ok: true, rows: rows} }
func broken(rows, bad int64) chain {
	return chain{ok: false, rows: rows, bad: sql.NullInt64{Int64: bad, Valid: true}}
}

func verify(t *testing.T, x execer, log string) chain {
	t.Helper()
	var c chain
	if err := x.QueryRowContext(context.Background(),
		`SELECT ok, rows_checked, first_bad_seq FROM verify_chain($1)`, log).Scan(&c.ok, &c.rows, &c.bad); err != nil {
		t.Fatalf("verify_chain(%s): %v", log, err)
	}
	return c
}

// verifyAsOwner runs verify_chain as the owner, in a transaction of its own.
func verifyAsOwner(t *testing.T, db *sql.DB, prefix, log string) chain {
	t.Helper()
	tx := begin(t, db, roles.Name(prefix, roles.Owner))
	defer func() { _ = tx.Rollback() }()
	return verify(t, tx, log)
}

// appendOne appends one row to log through its append function, with values in the
// bounds' shapes.
func appendOne(t *testing.T, x execer, log, pseudo string) {
	t.Helper()
	switch log {
	case "event_log":
		mustExec(t, x, `SELECT append_event_log($1, $2, 'session_started', 'audio', 'v1', $3, NULL)`, pseudo, pseudonym(t), digest(t))
	case "safety_log":
		mustExec(t, x, `SELECT append_safety_log($1, 'risk_flagged', 'route.a', 'statement.one', 'AU', 'NSW')`, pseudo)
	case "suppression_log":
		mustExec(t, x, `SELECT append_suppression_log($1, 'rule.one')`, pseudo)
	case "consent_record":
		mustExec(t, x, `SELECT append_consent_record($1, 'member_terms', 'v1')`, pseudo)
	default:
		t.Fatalf("no log %s", log)
	}
}

var logs = []string{"event_log", "safety_log", "suppression_log", "consent_record"}

// refusedAs runs stmt as role in a transaction of its own and wants it refused for lack of
// privilege.
func refusedAs(t *testing.T, db *sql.DB, role, stmt string, args ...any) {
	t.Helper()
	tx := begin(t, db, role)
	defer func() { _ = tx.Rollback() }()
	_, err := tx.ExecContext(context.Background(), stmt, args...)
	var pg *pgconn.PgError
	if !errors.As(err, &pg) || pg.Code != "42501" {
		t.Errorf("as %s, %s = %v; want a refusal (42501)", role, stmt, err)
	}
}

func TestEachWriterAppendsAndNoWriterReadsItsLog(t *testing.T) {
	db, _, prefix := migrated(t)
	for _, log := range logs {
		if got := verifyAsOwner(t, db, prefix, log); got != sound(0) {
			t.Errorf("verify_chain(%s) on an empty log = %v, want %v", log, got, sound(0))
		}
	}

	conv, console, identity := roles.Name(prefix, roles.Conversation), roles.Name(prefix, roles.Console), roles.Name(prefix, roles.Identity)
	writers := []struct {
		role, log string
	}{
		{conv, "event_log"}, {conv, "safety_log"}, {conv, "suppression_log"},
		{console, "event_log"},
		{identity, "event_log"}, {identity, "consent_record"},
	}

	// One transaction, as each writer in turn.
	tx := begin(t, db, "")
	for _, w := range writers {
		mustExec(t, tx, `SET LOCAL ROLE `+quote(w.role))
		appendOne(t, tx, w.log, pseudonym(t))
	}
	mustExec(t, tx, `SET LOCAL ROLE `+quote(roles.Name(prefix, roles.Owner)))
	for _, c := range []struct {
		log  string
		want chain
	}{
		{"event_log", sound(3)}, {"safety_log", sound(1)}, {"suppression_log", sound(1)}, {"consent_record", sound(1)},
	} {
		if got := verify(t, tx, c.log); got != c.want {
			t.Errorf("verify_chain(%s) after the writers' appends = %v, want %v", c.log, got, c.want)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	for _, w := range writers {
		refusedAs(t, db, w.role, `SELECT count(*) FROM `+w.log)
		refusedAs(t, db, w.role, `INSERT INTO `+w.log+` (chain_seq) VALUES (1)`)
	}
	// The key of a consent record is written by the identity role and read or changed by it never.
	for _, stmt := range []string{
		`SELECT count(*) FROM consent_key`,
		`UPDATE consent_key SET retention_date = retention_date + 1`,
		`DELETE FROM consent_key`,
	} {
		refusedAs(t, db, identity, stmt)
	}
	for _, role := range []string{conv, console} {
		refusedAs(t, db, role, `SELECT * FROM front_door_events($1)`, pseudonym(t))
	}
	refusedAs(t, db, conv, `SELECT count(*) FROM safety_log`)
	refusedAs(t, db, conv, `SELECT count(*) FROM suppression_log`)
}

func TestEveryLogRefusesUpdateDeleteAndTruncate(t *testing.T) {
	db, _, prefix := migrated(t)
	tx := begin(t, db, "")
	for _, log := range logs {
		appendOne(t, tx, log, pseudonym(t))
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	for _, actor := range []struct{ name, role string }{
		{"the owner", roles.Name(prefix, roles.Owner)},
		{"the superuser", ""},
	} {
		for _, log := range logs {
			for _, c := range []struct{ what, stmt string }{
				{"UPDATE", `UPDATE ` + log + ` SET chain_seq = chain_seq`},
				{"zero-row UPDATE", `UPDATE ` + log + ` SET chain_seq = chain_seq WHERE false`},
				{"DELETE", `DELETE FROM ` + log},
				{"zero-row DELETE", `DELETE FROM ` + log + ` WHERE false`},
				{"TRUNCATE", `TRUNCATE ` + log},
			} {
				tx := begin(t, db, actor.role)
				_, err := tx.ExecContext(context.Background(), c.stmt)
				_ = tx.Rollback()
				if err == nil || !strings.Contains(err.Error(), log+" is append-only") {
					t.Errorf("%s's %s on %s = %v, want it refused as append-only", actor.name, c.what, log, err)
				}
			}
		}
	}
}

// TestEachRefusingTriggerRefusesAlone tells the row trigger from the statement trigger:
// with one disabled, the other still refuses. A zero-row statement and a TRUNCATE fire no
// row trigger, so the row trigger alone is tried on a statement that reaches a row.
func TestEachRefusingTriggerRefusesAlone(t *testing.T) {
	db, _, prefix := migrated(t)
	seed := begin(t, db, "")
	for _, log := range logs {
		appendOne(t, seed, log, pseudonym(t))
	}
	if err := seed.Commit(); err != nil {
		t.Fatal(err)
	}
	owner := roles.Name(prefix, roles.Owner)
	for _, log := range logs {
		for _, c := range []struct {
			disabled string
			stmts    []string
		}{
			{"refuse_statement", []string{
				`UPDATE ` + log + ` SET chain_seq = chain_seq`,
				`DELETE FROM ` + log,
			}},
			{"refuse_row", []string{
				`UPDATE ` + log + ` SET chain_seq = chain_seq`,
				`UPDATE ` + log + ` SET chain_seq = chain_seq WHERE false`,
				`DELETE FROM ` + log,
				`DELETE FROM ` + log + ` WHERE false`,
				`TRUNCATE ` + log,
			}},
		} {
			for _, stmt := range c.stmts {
				tx := begin(t, db, owner)
				mustExec(t, tx, `ALTER TABLE `+log+` DISABLE TRIGGER `+c.disabled)
				_, err := tx.ExecContext(context.Background(), stmt)
				_ = tx.Rollback()
				if err == nil || !strings.Contains(err.Error(), log+" is append-only") {
					t.Errorf("with %s disabled, %s = %v, want it refused as append-only", c.disabled, stmt, err)
				}
			}
		}
	}
}

// TestTheRefusalsSurviveReplicaMode: session_replication_role = replica skips a trigger
// that is merely enabled. ENABLE ALWAYS keeps the three firing, and the chain with them.
func TestTheRefusalsSurviveReplicaMode(t *testing.T) {
	db, _, prefix := migrated(t)
	for _, log := range logs {
		tx := begin(t, db, "")
		mustExec(t, tx, `SET LOCAL session_replication_role = replica`)
		appendOne(t, tx, log, pseudonym(t))
		if got := verify(t, tx, log); got != sound(1) {
			t.Errorf("%s: a row appended in replica mode verifies as %v, want %v", log, got, sound(1))
		}
		for _, stmt := range []string{
			`UPDATE ` + log + ` SET chain_seq = chain_seq`,
			`DELETE FROM ` + log,
			`TRUNCATE ` + log,
		} {
			mustExec(t, tx, `SAVEPOINT s`)
			_, err := tx.ExecContext(context.Background(), stmt)
			if err == nil || !strings.Contains(err.Error(), log+" is append-only") {
				t.Errorf("in replica mode, %s = %v, want it refused as append-only", stmt, err)
			}
			mustExec(t, tx, `ROLLBACK TO SAVEPOINT s`)
		}
		_ = tx.Rollback()
	}
	_ = prefix
}

func TestTheTriggerOverwritesTheChainColumns(t *testing.T) {
	db, _, prefix := migrated(t)
	given := digest(t)
	tx := begin(t, db, roles.Name(prefix, roles.Owner))
	mustExec(t, tx, `INSERT INTO suppression_log (chain_seq, pseudonym, filter_rule_id, recorded_at, prev_hash, chain_hash)
		VALUES (99, $1, 'rule.one', '2000-01-01T00:00:00Z', $2, $2)`, pseudonym(t), given)
	var seq int64
	var prev, hash string
	var at time.Time
	if err := tx.QueryRowContext(context.Background(),
		`SELECT chain_seq, prev_hash, chain_hash, recorded_at FROM suppression_log`).Scan(&seq, &prev, &hash, &at); err != nil {
		t.Fatal(err)
	}
	if seq != 1 || prev != strings.Repeat("0", 64) || hash == given || at.Year() == 2000 {
		t.Errorf("the owner's own chain values survived: seq %d, prev %s, hash given %v, recorded %v", seq, prev, hash == given, at)
	}
	if got := verify(t, tx, "suppression_log"); got != sound(1) {
		t.Errorf("verify_chain = %v, want %v", got, sound(1))
	}
	_ = tx.Rollback()
}

func TestConcurrentAppendsMakeOneGaplessChain(t *testing.T) {
	db, url, prefix := migrated(t)
	conv := roles.Name(prefix, roles.Conversation)
	workers, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	defer workers.Close()

	const clients, each = 8, 50
	// Made here: pseudonym may stop the test, which only the test's own goroutine may do.
	pseudonyms := make([][]string, clients)
	for i := range pseudonyms {
		for j := 0; j < each; j++ {
			pseudonyms[i] = append(pseudonyms[i], pseudonym(t))
		}
	}
	var wg sync.WaitGroup
	errs := make(chan error, clients*each)
	for i := 0; i < clients; i++ {
		wg.Add(1)
		go func(mine []string) {
			defer wg.Done()
			ctx := context.Background()
			conn, err := workers.Conn(ctx)
			if err != nil {
				errs <- err
				return
			}
			defer conn.Close()
			for _, s := range []string{`SET ROLE ` + quote(conv), `SET search_path TO ` + quote(migrate.Schema)} {
				if _, err := conn.ExecContext(ctx, s); err != nil {
					errs <- err
					return
				}
			}
			for _, p := range mine {
				if _, err := conn.ExecContext(ctx, `SELECT append_suppression_log($1, 'rule.one')`, p); err != nil {
					errs <- err
				}
			}
		}(pseudonyms[i])
	}
	wg.Wait()
	close(errs)
	failed := 0
	for err := range errs {
		if failed < 3 {
			t.Errorf("an append failed: %v", err)
		}
		failed++
	}
	if failed > 0 {
		t.Errorf("%d of %d appends failed", failed, clients*each)
	}

	var n, distinct, low, high, backwards int64
	if err := db.QueryRowContext(context.Background(),
		`SELECT count(*), count(DISTINCT chain_seq), coalesce(min(chain_seq), 0), coalesce(max(chain_seq), 0) FROM instance.suppression_log`).Scan(&n, &distinct, &low, &high); err != nil {
		t.Fatal(err)
	}
	if n != clients*each || distinct != n || low != 1 || high != n {
		t.Errorf("the log holds %d rows on %d sequence values from %d to %d; want %d, gapless from 1",
			n, distinct, low, high, clients*each)
	}
	if err := db.QueryRowContext(context.Background(),
		`SELECT count(*) FROM (SELECT recorded_at < lag(recorded_at) OVER (ORDER BY chain_seq) AS back FROM instance.suppression_log) x WHERE back`).Scan(&backwards); err != nil {
		t.Fatal(err)
	}
	if backwards != 0 {
		t.Errorf("recorded_at goes backwards %d times as chain_seq rises", backwards)
	}
	if got := verifyAsOwner(t, db, prefix, "suppression_log"); got != sound(clients*each) {
		t.Errorf("verify_chain = %v, want %v", got, sound(clients*each))
	}
}

// TestALaterTransactionsRowIsNotEarlier: A begins and reads now() before B appends and
// commits; A's row, appended after, comes after B's and is not recorded earlier.
func TestALaterTransactionsRowIsNotEarlier(t *testing.T) {
	db, _, _ := migrated(t)
	ctx := context.Background()
	a := begin(t, db, "")
	defer func() { _ = a.Rollback() }()
	var started time.Time
	if err := a.QueryRowContext(ctx, `SELECT now()`).Scan(&started); err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)

	pa, pb := pseudonym(t), pseudonym(t)
	b := begin(t, db, "")
	appendOne(t, b, "suppression_log", pb)
	if err := b.Commit(); err != nil {
		t.Fatal(err)
	}
	appendOne(t, a, "suppression_log", pa)
	if err := a.Commit(); err != nil {
		t.Fatal(err)
	}

	read := func(p string) (seq int64, at time.Time) {
		t.Helper()
		if err := db.QueryRowContext(ctx, `SELECT chain_seq, recorded_at FROM instance.suppression_log WHERE pseudonym = $1`, p).Scan(&seq, &at); err != nil {
			t.Fatal(err)
		}
		return seq, at
	}
	seqA, atA := read(pa)
	seqB, atB := read(pb)
	if seqA <= seqB {
		t.Errorf("A's row is %d and B's %d; A appended after B", seqA, seqB)
	}
	if atA.Before(atB) {
		t.Errorf("A's row is recorded at %v, before B's at %v", atA, atB)
	}
}

func TestAChainVerifiesWhateverTheSession(t *testing.T) {
	db, _, prefix := migrated(t)
	appendUnder := func(log string, settings ...string) {
		t.Helper()
		tx := begin(t, db, "")
		for _, s := range settings {
			mustExec(t, tx, s)
		}
		appendOne(t, tx, log, pseudonym(t))
		appendOne(t, tx, log, pseudonym(t))
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	verifyUnder := func(log string, settings ...string) chain {
		t.Helper()
		tx := begin(t, db, roles.Name(prefix, roles.Owner))
		defer func() { _ = tx.Rollback() }()
		for _, s := range settings {
			mustExec(t, tx, s)
		}
		return verify(t, tx, log)
	}
	elsewhere := []string{`SET LOCAL TimeZone = 'Australia/Sydney'`, `SET LOCAL DateStyle = 'SQL, DMY'`}
	utc := []string{`SET LOCAL TimeZone = 'UTC'`}

	appendUnder("safety_log", elsewhere...)
	if got := verifyUnder("safety_log", utc...); got != sound(2) {
		t.Errorf("rows appended under Sydney and SQL, DMY, verified under UTC = %v, want %v", got, sound(2))
	}
	appendUnder("event_log", utc...)
	if got := verifyUnder("event_log", elsewhere...); got != sound(2) {
		t.Errorf("rows appended under UTC, verified under Sydney and SQL, DMY = %v, want %v", got, sound(2))
	}
}

// TestAPlantedEditBreaksTheChain makes each edit as the owner, with the refusing triggers
// disabled for the edit and enabled always again, in a transaction it rolls back. The
// local server's zone is not UTC and log_row_hash pins none, so each transaction sets UTC
// before it recomputes a hash.
func TestAPlantedEditBreaksTheChain(t *testing.T) {
	db, _, prefix := migrated(t)
	owner := roles.Name(prefix, roles.Owner)
	tx := begin(t, db, "")
	for i := 0; i < 5; i++ {
		appendOne(t, tx, "safety_log", pseudonym(t))
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	const rehash = `UPDATE safety_log s SET chain_hash = log_row_hash('safety_log', to_jsonb(s)) WHERE chain_seq = `
	const relink = `UPDATE safety_log SET prev_hash = (SELECT chain_hash FROM safety_log WHERE chain_seq = %d) WHERE chain_seq = %d`
	for _, c := range []struct {
		name  string
		edits []string
		want  chain
	}{
		{"an edited field", []string{
			`UPDATE safety_log SET event_type = 'risk_cleared' WHERE chain_seq = 3`,
		}, broken(2, 3)},
		{"an edited field with its hash recomputed", []string{
			`UPDATE safety_log SET event_type = 'risk_cleared' WHERE chain_seq = 3`,
			rehash + `3`,
		}, broken(3, 4)},
		{"an edited field with its hash recomputed and the next row relinked", []string{
			`UPDATE safety_log SET event_type = 'risk_cleared' WHERE chain_seq = 3`,
			rehash + `3`,
			fmt.Sprintf(relink, 3, 4),
		}, broken(3, 4)},
		{"a removed row", []string{
			`DELETE FROM safety_log WHERE chain_seq = 3`,
		}, broken(2, 4)},
		{"a removed row, the rest relinked and rehashed in place", []string{
			`DELETE FROM safety_log WHERE chain_seq = 3`,
			fmt.Sprintf(relink, 2, 4),
			rehash + `4`,
			fmt.Sprintf(relink, 4, 5),
			rehash + `5`,
		}, broken(2, 4)},
		{"a hash set to NULL", []string{
			`ALTER TABLE safety_log ALTER COLUMN chain_hash DROP NOT NULL`,
			`UPDATE safety_log SET chain_hash = NULL WHERE chain_seq = 3`,
		}, broken(2, 3)},
		{"a link set to NULL", []string{
			`ALTER TABLE safety_log ALTER COLUMN prev_hash DROP NOT NULL`,
			`UPDATE safety_log SET prev_hash = NULL WHERE chain_seq = 3`,
		}, broken(2, 3)},
		// verify_chain cannot see a removed last row: the chain that is left is sound. The
		// start-up check that compares the last sequence and hash with a record kept
		// outside the log is owed to Stories 8.4 and 8.5.
		{"a removed last row", []string{
			`DELETE FROM safety_log WHERE chain_seq = 5`,
		}, sound(4)},
	} {
		t.Run(c.name, func(t *testing.T) {
			tx := begin(t, db, owner)
			defer func() { _ = tx.Rollback() }()
			mustExec(t, tx, `SET LOCAL TimeZone = 'UTC'`)
			mustExec(t, tx, `ALTER TABLE safety_log DISABLE TRIGGER refuse_row, DISABLE TRIGGER refuse_statement`)
			for _, e := range c.edits {
				mustExec(t, tx, e)
			}
			mustExec(t, tx, `ALTER TABLE safety_log ENABLE ALWAYS TRIGGER refuse_row, ENABLE ALWAYS TRIGGER refuse_statement`)
			if got := verify(t, tx, "safety_log"); got != c.want {
				t.Errorf("verify_chain = %v, want %v", got, c.want)
			}
		})
	}
	if got := verifyAsOwner(t, db, prefix, "safety_log"); got != sound(5) {
		t.Errorf("after every edit was rolled back, verify_chain = %v, want %v", got, sound(5))
	}
}

func TestAnAppendUnderRepeatableReadIsRefused(t *testing.T) {
	db, _, _ := migrated(t)
	ctx := context.Background()
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	mustExec(t, tx, `SET LOCAL search_path TO `+quote(migrate.Schema))
	_, err = tx.ExecContext(ctx, `SELECT append_suppression_log($1, 'rule.one')`, pseudonym(t))
	if err == nil || !strings.Contains(err.Error(), "a log is appended to only under READ COMMITTED") {
		t.Errorf("an append under REPEATABLE READ = %v, want the trigger's refusal", err)
	}
}

var hexRun = regexp.MustCompile(`[0-9a-f]{64}`)

func TestAnOutOfBoundsValueIsRefusedWithoutTheRow(t *testing.T) {
	db, _, prefix := migrated(t)
	conv := roles.Name(prefix, roles.Conversation)
	email := "someone" + "@" + "example.org"
	for _, c := range []struct {
		name, function, stmt string
		args                 []any
	}{
		{"a sentence in event_type", "append_event_log",
			`SELECT append_event_log($1, NULL, 'the member said something', NULL, NULL, NULL, NULL)`, []any{pseudonym(t)}},
		{"an email address in filter_rule_id", "append_suppression_log",
			`SELECT append_suppression_log($1, $2)`, []any{pseudonym(t), email}},
		{"a NULL pseudonym in the safety log", "append_safety_log",
			`SELECT append_safety_log(NULL, 'risk_flagged', NULL, NULL, NULL, NULL)`, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			// A row before, so a leaked detail would carry a 64-hex prev_hash.
			seed := begin(t, db, "")
			appendOne(t, seed, "event_log", pseudonym(t))
			appendOne(t, seed, "safety_log", pseudonym(t))
			appendOne(t, seed, "suppression_log", pseudonym(t))
			if err := seed.Commit(); err != nil {
				t.Fatal(err)
			}
			tx := begin(t, db, conv)
			defer func() { _ = tx.Rollback() }()
			_, err := tx.ExecContext(context.Background(), c.stmt, c.args...)
			var pg *pgconn.PgError
			if !errors.As(err, &pg) {
				t.Fatalf("%s = %v, want a refusal", c.stmt, err)
			}
			if pg.Code != "23514" || pg.Message != c.function+": a value is out of bounds" {
				t.Errorf("refusal = %s %q, want 23514 %q", pg.Code, pg.Message, c.function+": a value is out of bounds")
			}
			if all := strings.Join([]string{pg.Message, pg.Detail, pg.Hint, pg.Where, pg.InternalQuery}, "\n"); hexRun.MatchString(all) {
				t.Errorf("the refusal carries a 64-hex string: %q", all)
			}
		})
	}
}

func TestVerifyChainReadsOnlyTheLogsAndReturnsNoRow(t *testing.T) {
	db, _, prefix := migrated(t)
	owner := roles.Name(prefix, roles.Owner)
	for _, name := range []any{"revision", "schema_applied", "instance.event_log", "EVENT_LOG", nil} {
		tx := begin(t, db, owner)
		var ok bool
		err := tx.QueryRowContext(context.Background(), `SELECT ok FROM verify_chain($1)`, name).Scan(&ok)
		_ = tx.Rollback()
		if err == nil || !strings.Contains(err.Error(), "verify_chain: not a log") {
			t.Errorf("verify_chain(%v) = %v, want it refused", name, err)
		}
	}
	tx := begin(t, db, owner)
	defer func() { _ = tx.Rollback() }()
	appendOne(t, tx, "event_log", pseudonym(t))
	rows, err := tx.QueryContext(context.Background(), `SELECT * FROM verify_chain('event_log')`)
	if err != nil {
		t.Fatal(err)
	}
	cols, err := rows.Columns()
	rows.Close()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(cols, ",") != "ok,rows_checked,first_bad_seq" {
		t.Errorf("verify_chain returns %v, want ok, rows_checked and first_bad_seq only", cols)
	}
}

// TestTheRowHashIsPinned is a golden vector: a fixed row's hash, recorded at development.
// A Postgres whose jsonb text rendering differs turns it red.
func TestTheRowHashIsPinned(t *testing.T) {
	db, _, _ := migrated(t)
	row, err := json.Marshal(map[string]any{
		"chain_seq":   1,
		"pseudonym":   nil,
		"event_type":  "pack_loaded",
		"version":     "v1",
		"prev_hash":   strings.Repeat("0", 64),
		"recorded_at": "2026-10-03T00:00:00+00:00",
		"chain_hash":  "ignored",
	})
	if err != nil {
		t.Fatal(err)
	}
	tx := begin(t, db, "")
	defer func() { _ = tx.Rollback() }()
	mustExec(t, tx, `SET LOCAL TimeZone = 'UTC'`)
	var got string
	if err := tx.QueryRowContext(context.Background(), `SELECT log_row_hash('event_log', $1::jsonb)`, string(row)).Scan(&got); err != nil {
		t.Fatal(err)
	}
	const want = "d1d21d8ee999aaef0bb2db6eb920590e6dbd11ed322991374cbf856e52969322"
	if got != want {
		t.Errorf("log_row_hash of the fixed row = %s, want %s", got, want)
	}

	// The second vector goes through to_jsonb of a row, as the trigger and the verifier do,
	// so it also pins how a time renders: an instant given in another zone, hashed under
	// UTC.
	if err := tx.QueryRowContext(context.Background(),
		`SELECT log_row_hash('suppression_log', to_jsonb(r)) FROM (
		   SELECT 1::bigint AS chain_seq, repeat('a', 26) AS pseudonym, 'rule.one'::text AS filter_rule_id,
		          '2026-10-03T10:00:00+10'::timestamptz AS recorded_at, repeat('0', 64) AS prev_hash, NULL::text AS chain_hash) r`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	const wantRow = "afb36a11ad124e1b0bc425e6b198444bd19c335da626a94ee8532f2d43c8a36a"
	if got != wantRow {
		t.Errorf("log_row_hash of to_jsonb of the fixed row = %s, want %s", got, wantRow)
	}
}

// TestAHeldLockFailsAnAppendAndDoesNotHangIt: any role may take an advisory lock, so a
// session can hold a log's key. The chain trigger bounds its wait, and the append fails
// with a lock timeout. This test takes the log's real key, which is the case under test;
// the database is the test's own, and advisory locks are per database.
func TestAHeldLockFailsAnAppendAndDoesNotHangIt(t *testing.T) {
	db, _, prefix := migrated(t)
	ctx := context.Background()
	holder, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Close()
	// As a serving role with no privilege on the log: the lock needs none.
	mustExec(t, holder, `SET ROLE `+quote(roles.Name(prefix, roles.Export)))
	mustExec(t, holder, `SELECT pg_advisory_lock($1)`, lifetime.SuppressionLogKey)

	tx := begin(t, db, roles.Name(prefix, roles.Conversation))
	defer func() { _ = tx.Rollback() }()
	// Bounded here too, so that an unbounded wait fails the test and does not hang it.
	bounded, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	start := time.Now()
	_, err = tx.ExecContext(bounded, `SELECT append_suppression_log($1, 'rule.one')`, pseudonym(t))
	took := time.Since(start)
	var pg *pgconn.PgError
	if !errors.As(err, &pg) || pg.Code != "55P03" {
		t.Fatalf("an append behind a held lock = %v, want a lock timeout (55P03)", err)
	}
	if took < 4*time.Second || took > 30*time.Second {
		t.Errorf("the append failed after %v, want about five seconds", took)
	}
	if all := strings.Join([]string{pg.Message, pg.Detail, pg.Hint}, "\n"); hexRun.MatchString(all) {
		t.Errorf("the refusal carries a 64-hex string: %q", all)
	}
	_ = tx.Rollback()

	mustExec(t, holder, `SELECT pg_advisory_unlock($1)`, lifetime.SuppressionLogKey)
	free := begin(t, db, roles.Name(prefix, roles.Conversation))
	defer func() { _ = free.Rollback() }()
	appendOne(t, free, "suppression_log", pseudonym(t))
}
