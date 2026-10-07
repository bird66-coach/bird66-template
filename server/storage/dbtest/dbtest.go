// Package dbtest gives tests a private Postgres schema, and roles under a private prefix.
//
// It lives inside the storage module because it opens a database connection, and nothing
// outside the storage module does that (AD-1). It runs schema and role statements, and
// the password probe's login, and never a member-data statement: CI asserts that no
// statement in this package names a member-scope table.
//
// Roles belong to the whole cluster, not to one database, and two tests making the same
// role at once fail in ways no retry fixes. So every test that makes roles takes its own
// prefix from RolePrefix, whose cleanup drops them.
package dbtest

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/rand"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
)

// Open returns a handle bound to a fresh, private schema, dropped when the test ends.
//
// If DATABASE_URL is unset the test is skipped — UNLESS INSTANCE_REQUIRE_DB is set,
// in which case it fails. CI sets INSTANCE_REQUIRE_DB=1, so nothing can ever be
// skipped in CI and presented as passing.
func Open(t *testing.T) *sql.DB {
	t.Helper()

	base := os.Getenv("DATABASE_URL")
	if base == "" {
		if os.Getenv("INSTANCE_REQUIRE_DB") != "" {
			t.Fatal("DATABASE_URL is unset while INSTANCE_REQUIRE_DB is set: a database test may not be skipped in CI")
		}
		t.Skip("DATABASE_URL unset; skipping database test (set INSTANCE_REQUIRE_DB=1 to make this a failure)")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	admin, err := sql.Open("pgx", base)
	if err != nil {
		t.Fatalf("dbtest: open: %v", err)
	}
	defer admin.Close()
	if err := admin.PingContext(ctx); err != nil {
		t.Fatalf("dbtest: ping: %v", err)
	}

	schema := fmt.Sprintf("t_%d_%d", time.Now().UnixNano(), rand.Intn(1000))
	if _, err := admin.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatalf("dbtest: create schema: %v", err)
	}

	scoped, err := withSearchPath(base, schema)
	if err != nil {
		t.Fatalf("dbtest: %v", err)
	}
	db, err := sql.Open("pgx", scoped)
	if err != nil {
		t.Fatalf("dbtest: open scoped: %v", err)
	}
	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("dbtest: ping scoped: %v", err)
	}

	t.Cleanup(func() {
		db.Close()
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		cleaner, err := sql.Open("pgx", base)
		if err != nil {
			return
		}
		defer cleaner.Close()
		_, _ = cleaner.ExecContext(cleanupCtx, "DROP SCHEMA IF EXISTS "+schema+" CASCADE")
	})

	return db
}

// URL returns a connection string bound to a fresh, private schema, for a test that needs
// to open its own connection rather than take a handle.
func URL(t *testing.T) string {
	t.Helper()
	base := os.Getenv("DATABASE_URL")
	if base == "" {
		if os.Getenv("INSTANCE_REQUIRE_DB") != "" {
			t.Fatal("DATABASE_URL is unset while INSTANCE_REQUIRE_DB is set: a database test may not be skipped in CI")
		}
		t.Skip("DATABASE_URL unset; skipping database test (set INSTANCE_REQUIRE_DB=1 to make this a failure)")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	admin, err := sql.Open("pgx", base)
	if err != nil {
		t.Fatalf("dbtest: open: %v", err)
	}
	defer admin.Close()

	schema := fmt.Sprintf("t_%d_%d", time.Now().UnixNano(), rand.Intn(1000))
	if _, err := admin.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatalf("dbtest: create schema: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		cleaner, err := sql.Open("pgx", base)
		if err != nil {
			return
		}
		defer cleaner.Close()
		_, _ = cleaner.ExecContext(cleanupCtx, "DROP SCHEMA IF EXISTS "+schema+" CASCADE")
	})

	scoped, err := withSearchPath(base, schema)
	if err != nil {
		t.Fatalf("dbtest: %v", err)
	}
	return scoped
}

func withSearchPath(base, schema string) (string, error) {
	u, err := url.Parse(base)
	if err != nil {
		return "", fmt.Errorf("parse DATABASE_URL: %w", err)
	}
	q := u.Query()
	q.Set("options", "-c search_path="+schema)
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// OpenWithURL returns a handle and its connection string, both bound to one fresh,
// private schema, dropped when the test ends. It skips or fails as Open does.
func OpenWithURL(t *testing.T) (*sql.DB, string) {
	t.Helper()
	scoped := URL(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := sql.Open("pgx", scoped)
	if err != nil {
		t.Fatalf("dbtest: open scoped: %v", err)
	}
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		t.Fatalf("dbtest: ping scoped: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db, scoped
}

// baseURL returns DATABASE_URL, or skips or fails as Open does.
func baseURL(t testing.TB) string {
	t.Helper()
	base := os.Getenv("DATABASE_URL")
	if base == "" {
		if os.Getenv("INSTANCE_REQUIRE_DB") != "" {
			t.Fatal("DATABASE_URL is unset while INSTANCE_REQUIRE_DB is set: a database test may not be skipped in CI")
		}
		t.Skip("DATABASE_URL unset; skipping database test (set INSTANCE_REQUIRE_DB=1 to make this a failure)")
	}
	return base
}

// RolePrefix returns a role-name prefix no other test holds. Its cleanup ends every
// session of a role under the prefix and drops every such role, with whatever it owns.
// Cleanups run last first, so call it after OpenWithURL: the roles' objects go first,
// and the schema's own cleanup then finds nothing.
func RolePrefix(t testing.TB) string {
	t.Helper()
	base := baseURL(t)
	prefix := fmt.Sprintf("t%d_%d_", time.Now().UnixNano(), rand.Intn(1000))
	t.Cleanup(func() { dropRoles(t, base, prefix) })
	return prefix
}

func dropRoles(t testing.TB, base, prefix string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := sql.Open("pgx", base)
	if err != nil {
		t.Errorf("dbtest: drop roles under %s: %v", prefix, err)
		return
	}
	defer db.Close()
	// One connection, so the statements below run in one session.
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Errorf("dbtest: drop roles under %s: %v", prefix, err)
		return
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx,
		`SELECT pg_terminate_backend(pid, 5000) FROM pg_stat_activity
		 WHERE starts_with(usename, $1) AND pid <> pg_backend_pid()`, prefix); err != nil {
		t.Errorf("dbtest: end sessions under %s: %v", prefix, err)
	}
	rows, err := conn.QueryContext(ctx,
		`SELECT rolname FROM pg_roles WHERE starts_with(rolname, $1) ORDER BY rolname`, prefix)
	if err != nil {
		t.Errorf("dbtest: list roles under %s: %v", prefix, err)
		return
	}
	var names []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Errorf("dbtest: list roles under %s: %v", prefix, err)
		}
		names = append(names, n)
	}
	rows.Close()
	// Everything the roles own goes first, then the roles.
	for _, n := range names {
		if _, err := conn.ExecContext(ctx, `DROP OWNED BY `+quote(n)+` CASCADE`); err != nil {
			t.Errorf("dbtest: drop what %s owns: %v", n, err)
		}
	}
	for _, n := range names {
		if _, err := conn.ExecContext(ctx, `DROP ROLE `+quote(n)); err != nil {
			t.Errorf("dbtest: drop role %s: %v", n, err)
		}
	}
}

func quote(name string) string { return `"` + name + `"` }

// BaseURL returns DATABASE_URL with its user information removed and its query reduced
// to sslmode: the instance's database URL in a test. It skips or fails as Open does, and
// fails, naming the key, when the query holds a key it would drop.
func BaseURL(t testing.TB) string {
	t.Helper()
	out, err := stripURL(baseURL(t))
	if err != nil {
		t.Fatalf("dbtest: %v", err)
	}
	return out
}

// stripURL removes the user information and reduces the query to sslmode. A key other
// than sslmode is refused: dropping it silently would point the instance somewhere other
// than the test's own server.
func stripURL(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", errors.New("DATABASE_URL does not parse")
	}
	// url.Values would skip a segment it cannot parse, and drop its key in silence.
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return "", errors.New("DATABASE_URL's query does not parse")
	}
	for key := range query {
		if key != "sslmode" {
			return "", fmt.Errorf("DATABASE_URL's query holds %s, which BaseURL would drop", key)
		}
	}
	u.User = nil
	q := url.Values{}
	if mode := query.Get("sslmode"); mode != "" {
		q.Set("sslmode", mode)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// Database makes a database of its own on DATABASE_URL's server, from template0, and
// returns DATABASE_URL with its path replaced by the new database's name. Its cleanup
// drops the database WITH (FORCE). It skips or fails as Open does.
//
// A test that also takes RolePrefix calls RolePrefix first. Cleanups run last first, so
// the database, which holds the roles' objects, is then dropped before the roles: DROP
// OWNED BY acts on the connected database only, and would leave the objects behind. That
// is the reverse of the order RolePrefix gives for OpenWithURL, which stays right for a
// private schema.
func Database(t testing.TB) string {
	t.Helper()
	base := baseURL(t)
	name := fmt.Sprintf("t%d_%d", time.Now().UnixNano(), rand.Intn(1000))
	scoped, err := scratchURL(base, name)
	if err != nil {
		t.Fatalf("dbtest: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	admin, err := sql.Open("pgx", base)
	if err != nil {
		t.Fatalf("dbtest: open: %v", err)
	}
	defer admin.Close()
	if _, err := admin.ExecContext(ctx, `CREATE DATABASE `+quote(name)+` TEMPLATE template0`); err != nil {
		t.Fatalf("dbtest: create database: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		cleaner, err := sql.Open("pgx", base)
		if err != nil {
			t.Errorf("dbtest: drop database %s: %v", name, err)
			return
		}
		defer cleaner.Close()
		if _, err := cleaner.ExecContext(cleanupCtx, `DROP DATABASE IF EXISTS `+quote(name)+` WITH (FORCE)`); err != nil {
			t.Errorf("dbtest: drop database %s: %v", name, err)
		}
	})
	return scoped
}

// scratchURL is raw with its path replaced by the database name. The driver applies a
// query key over the path, so a query naming the database is refused: the scratch database
// would be made and dropped while every statement ran on the named one.
func scratchURL(raw, name string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", errors.New("DATABASE_URL does not parse")
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return "", errors.New("DATABASE_URL's query does not parse")
	}
	for key := range query {
		if k := strings.ToLower(key); k == "dbname" || k == "database" {
			return "", fmt.Errorf("DATABASE_URL's query holds %s, which names the database", key)
		}
	}
	u.Path = "/" + name
	return u.String(), nil
}

type verdict string

const (
	run  verdict = "run"
	skip verdict = "skip"
	fail verdict = "fail"
)

// decide says what a password test does: run it where a wrong password is refused; fail
// where it is not and INSTANCE_REQUIRE_PASSWORD_AUTH is set; skip otherwise.
func decide(refused, required bool) verdict {
	switch {
	case refused:
		return run
	case required:
		return fail
	default:
		return skip
	}
}

// RequirePasswordAuth runs the test only on a server that checks passwords. It makes a
// role with a password and logs in as it with a wrong one.
func RequirePasswordAuth(t testing.TB) {
	t.Helper()
	base := baseURL(t)
	prefix := fmt.Sprintf("t%d_%d_", time.Now().UnixNano(), rand.Intn(1000))
	defer dropRoles(t, base, prefix)
	role := prefix + "probe"

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	admin, err := sql.Open("pgx", base)
	if err != nil {
		t.Fatalf("dbtest: password probe: %v", err)
	}
	defer admin.Close()
	if _, err := admin.ExecContext(ctx, `CREATE ROLE `+quote(role)+` LOGIN PASSWORD 'probe-password-right'`); err != nil {
		t.Fatalf("dbtest: password probe: %v", err)
	}

	u, err := url.Parse(base)
	if err != nil {
		t.Fatalf("dbtest: DATABASE_URL does not parse")
	}
	u.User = url.UserPassword(role, "probe-password-wrong")
	refused := false
	probeErr := errors.New("the probe's connection string did not open")
	if probe, err := sql.Open("pgx", u.String()); err == nil {
		var pg *pgconn.PgError
		probeErr = probe.PingContext(ctx)
		refused = errors.As(probeErr, &pg) && pg.Code == "28P01"
		probe.Close()
	}

	switch decide(refused, os.Getenv("INSTANCE_REQUIRE_PASSWORD_AUTH") != "") {
	case fail:
		if probeErr == nil {
			t.Fatal("the server accepted a wrong password while INSTANCE_REQUIRE_PASSWORD_AUTH is set: a password test may not be skipped in CI")
		}
		t.Fatalf("the probe's login failed for a reason other than a wrong password while INSTANCE_REQUIRE_PASSWORD_AUTH is set: %v", probeErr)
	case skip:
		t.Skip("the server does not check passwords; skipping a password test (set INSTANCE_REQUIRE_PASSWORD_AUTH=1 to make this a failure)")
	}
}
