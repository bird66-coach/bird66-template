package migrate

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/rand"
	"net/url"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"mentor.example/server/storage/dbtest"
	"mentor.example/server/storage/roles"
	"mentor.example/server/storage/schedule"
	"mentor.example/server/storage/schema"
	"mentor.example/server/storage/secret"
)

var (
	secretA = []byte("MIGRATE-TEST-A-0001-xxxxxxxxxxxxxxxxxxxx")
	secretB = []byte("MIGRATE-TEST-B-0001-xxxxxxxxxxxxxxxxxxxx")
	secretC = []byte("MIGRATE-TEST-C-0001-xxxxxxxxxxxxxxxxxxxx")
)

// fixture is one test's private schema, superuser handle and role prefix.
type fixture struct {
	super    *sql.DB
	superURL string
	schema   string
	prefix   string
}

func setup(t *testing.T) fixture {
	t.Helper()
	super, superURL := dbtest.OpenWithURL(t)
	var sch string
	if err := super.QueryRowContext(context.Background(), `SELECT current_schema()`).Scan(&sch); err != nil {
		t.Fatal(err)
	}
	return fixture{super: super, superURL: superURL, schema: sch, prefix: dbtest.RolePrefix(t)}
}

func (f fixture) opts(s secret.Secrets) Options {
	return Options{
		SuperuserURL: f.superURL,
		Schema:       f.schema,
		Prefix:       f.prefix,
		Secrets:      s,
		LockKey:      rand.Int63(),
		LockWait:     5 * time.Second,
	}
}

func (f fixture) run(t *testing.T, s secret.Secrets) Result {
	t.Helper()
	res, err := Run(context.Background(), f.opts(s))
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	return res
}

func (f fixture) name(k roles.Kind) string { return roles.Name(f.prefix, k) }

// asOwner runs statements as the owner role, as a migration would.
func (f fixture) asOwner(t *testing.T, stmts ...string) {
	t.Helper()
	ctx := context.Background()
	conn, err := f.super.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, `SET ROLE `+quote(f.name(roles.Owner))); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = conn.ExecContext(ctx, `RESET ROLE`) }()
	for _, s := range stmts {
		if _, err := conn.ExecContext(ctx, s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
}

func (f fixture) exec(t *testing.T, stmt string, args ...any) {
	t.Helper()
	if _, err := f.super.ExecContext(context.Background(), stmt, args...); err != nil {
		t.Fatalf("%s: %v", stmt, err)
	}
}

func (f fixture) rolpassword(t *testing.T, role string) string {
	t.Helper()
	var p sql.NullString
	if err := f.super.QueryRowContext(context.Background(),
		`SELECT rolpassword FROM pg_authid WHERE rolname = $1`, role).Scan(&p); err != nil {
		t.Fatal(err)
	}
	return p.String
}

// passwordsAre reports any serving role whose stored password is not the secret's verifier.
func (f fixture) passwordsAre(t *testing.T, s []byte) {
	t.Helper()
	for _, k := range roles.Serving() {
		if f.rolpassword(t, f.name(k)) != secret.Verifier(s, f.name(k)) {
			t.Errorf("%s's stored password is not the expected secret's verifier", k)
		}
	}
}

func (f fixture) sealed(t *testing.T, table, column string, s []byte) []byte {
	t.Helper()
	v, err := secret.Seal(secret.Secrets{Current: s}, table+"."+column, []byte("a key "+table))
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func (f fixture) values(t *testing.T, query string) [][]byte {
	t.Helper()
	rows, err := f.super.QueryContext(context.Background(), query)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out [][]byte
	for rows.Next() {
		var v []byte
		if err := rows.Scan(&v); err != nil {
			t.Fatal(err)
		}
		out = append(out, v)
	}
	return out
}

func keyIDOf(v []byte) []byte {
	if len(v) < 9 {
		return nil
	}
	return v[1:9]
}

func (f fixture) loginURL(t *testing.T, user, password string) string {
	t.Helper()
	u, err := url.Parse(dbtest.BaseURL(t))
	if err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword(user, password)
	return u.String()
}

func TestARunCreatesTheRolesAndOwnsEverything(t *testing.T) {
	f := setup(t)
	res := f.run(t, secret.Secrets{Current: secretA})
	ctx := context.Background()
	q := func(dest any, query string, args ...any) {
		t.Helper()
		if err := f.super.QueryRowContext(ctx, query, args...).Scan(dest); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
	}
	owner := f.name(roles.Owner)

	var canLogin bool
	q(&canLogin, `SELECT rolcanlogin FROM pg_roles WHERE rolname = $1`, owner)
	if canLogin {
		t.Error("the owner role can log in")
	}
	for _, k := range roles.Serving() {
		var login, super, createdb, createrole, replication, bypass bool
		if err := f.super.QueryRowContext(ctx,
			`SELECT rolcanlogin, rolsuper, rolcreatedb, rolcreaterole, rolreplication, rolbypassrls FROM pg_roles WHERE rolname = $1`,
			f.name(k)).Scan(&login, &super, &createdb, &createrole, &replication, &bypass); err != nil {
			t.Fatalf("%s: %v", k, err)
		}
		if !login || super || createdb || createrole || replication || bypass {
			t.Errorf("%s: login %v super %v createdb %v createrole %v replication %v bypassrls %v",
				k, login, super, createdb, createrole, replication, bypass)
		}
	}

	all := []string{owner}
	for _, k := range roles.Serving() {
		all = append(all, f.name(k))
	}
	var members int
	q(&members, `SELECT count(*) FROM pg_auth_members a JOIN pg_roles m ON m.oid = a.member WHERE m.rolname = ANY($1)`, all)
	if members != 0 {
		t.Errorf("the roles hold %d memberships", members)
	}

	// Ownership.
	var schemaOwner string
	q(&schemaOwner, `SELECT pg_get_userbyid(nspowner) FROM pg_namespace WHERE nspname = $1`, f.schema)
	if schemaOwner != owner {
		t.Errorf("the schema belongs to %s", schemaOwner)
	}
	var trackingOwner string
	q(&trackingOwner, `SELECT pg_get_userbyid(relowner) FROM pg_class WHERE oid = to_regclass($1)`, f.schema+".schema_applied")
	if trackingOwner != owner {
		t.Errorf("schema_applied belongs to %s", trackingOwner)
	}
	for _, c := range []struct{ what, query string }{
		{"relation", `SELECT count(*) FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace WHERE n.nspname = $1 AND pg_get_userbyid(c.relowner) <> $2`},
		{"function", `SELECT count(*) FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE n.nspname = $1 AND pg_get_userbyid(p.proowner) <> $2`},
		{"type", `SELECT count(*) FROM pg_type y JOIN pg_namespace n ON n.oid = y.typnamespace WHERE n.nspname = $1 AND pg_get_userbyid(y.typowner) <> $2`},
	} {
		var others int
		q(&others, c.query, f.schema, owner)
		if others != 0 {
			t.Errorf("%d %s(s) in the schema do not belong to the owner", others, c.what)
		}
	}

	// Privileges.
	tracking := quote(f.schema) + ".schema_applied"
	for _, k := range roles.Serving() {
		var usage, create bool
		q(&usage, `SELECT has_schema_privilege($1, $2, 'USAGE')`, f.name(k), f.schema)
		q(&create, `SELECT has_schema_privilege($1, $2, 'CREATE')`, f.name(k), f.schema)
		if !usage || create {
			t.Errorf("%s: schema USAGE %v, CREATE %v; want true, false", k, usage, create)
		}
		for _, priv := range []string{"SELECT", "INSERT", "UPDATE", "DELETE"} {
			var has bool
			q(&has, `SELECT has_table_privilege($1, $2, $3)`, f.name(k), tracking, priv)
			want := k == roles.Console && priv == "SELECT"
			if has != want {
				t.Errorf("%s: %s on schema_applied is %v, want %v", k, priv, has, want)
			}
		}
		var setting sql.NullString
		q(&setting, `SELECT array_to_string(s.setconfig, ',') FROM pg_db_role_setting s
			JOIN pg_database d ON d.oid = s.setdatabase
			WHERE d.datname = current_database() AND s.setrole = (SELECT oid FROM pg_roles WHERE rolname = $1)`, f.name(k))
		if setting.String != "search_path="+f.schema {
			t.Errorf("%s's setting in this database is %q, want search_path=%s", k, setting.String, f.schema)
		}
	}

	if res.Version != schema.Expected() {
		t.Errorf("Version = %q, want %q", res.Version, schema.Expected())
	}
	if res.Changed != 5 {
		t.Errorf("Changed = %d, want 5", res.Changed)
	}
}

func TestTheOwnerCannotLogIn(t *testing.T) {
	f := setup(t)
	f.run(t, secret.Secrets{Current: secretA})
	const password = "owner-test-password-0001"
	f.exec(t, `ALTER ROLE `+quote(f.name(roles.Owner))+` PASSWORD '`+password+`'`)

	db, err := sql.Open("pgx", f.loginURL(t, f.name(roles.Owner), password))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	err = db.PingContext(context.Background())
	var pg *pgconn.PgError
	if !errors.As(err, &pg) || !strings.HasPrefix(pg.Code, "28") {
		t.Errorf("the owner's login = %v, want a refusal", err)
	}
}

func TestAPasswordIsStoredAsTheVerifier(t *testing.T) {
	f := setup(t)
	f.run(t, secret.Secrets{Current: secretA})
	f.passwordsAre(t, secretA)
}

func TestAMalformedVerifierIsRefused(t *testing.T) {
	f := setup(t)
	f.run(t, secret.Secrets{Current: secretA})
	ctx := context.Background()
	conn, err := f.super.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	// The verifier's shape, with keys that are not 32 bytes: only the read-back sees it.
	// A is held as the previous secret, so the stored passwords are known and the run
	// reaches the write.
	malformed := func([]byte, string) string { return "SCRAM-SHA-256$4096:AAAA$AAAA:AAAA" }
	_, _, err = rotate(ctx, conn, f.opts(secret.Secrets{Current: secretB, Previous: secretA}), malformed)
	if !errors.Is(err, ErrVerifier) {
		t.Errorf("rotate with a malformed verifier = %v, want ErrVerifier", err)
	}
	f.passwordsAre(t, secretA)
}

func TestASecondRunChangesNothing(t *testing.T) {
	f := setup(t)
	s := secret.Secrets{Current: secretA}
	f.run(t, s)
	res := f.run(t, s)
	if len(res.Applied) != 0 || res.Changed != 0 || res.Resealed != 0 || res.Ended != 0 {
		t.Errorf("a second run: Applied %v, Changed %d, Resealed %d, Ended %d; want none",
			res.Applied, res.Changed, res.Resealed, res.Ended)
	}
	f.passwordsAre(t, secretA)
}

func TestARunResetsTheServingRolesAttributes(t *testing.T) {
	f := setup(t)
	f.exec(t, `CREATE ROLE `+quote(f.name(roles.Conversation))+` LOGIN CREATEROLE CREATEDB`)
	f.run(t, secret.Secrets{Current: secretA})
	var createrole, createdb bool
	if err := f.super.QueryRowContext(context.Background(),
		`SELECT rolcreaterole, rolcreatedb FROM pg_roles WHERE rolname = $1`,
		f.name(roles.Conversation)).Scan(&createrole, &createdb); err != nil {
		t.Fatal(err)
	}
	if createrole {
		t.Error("the conversation role can still create roles")
	}
	if createdb {
		t.Error("the conversation role can still create databases")
	}
}

func TestAStrayMembershipIsRevoked(t *testing.T) {
	f := setup(t)
	f.run(t, secret.Secrets{Current: secretA})
	// One the conversation role holds, and one in the owner, which would let its holder
	// become the owner of every table.
	stray := f.prefix + "stray"
	f.exec(t, `CREATE ROLE `+quote(stray)+` NOLOGIN`)
	f.exec(t, `GRANT `+quote(f.name(roles.Owner))+` TO `+quote(f.name(roles.Conversation)))
	f.exec(t, `GRANT `+quote(f.name(roles.Owner))+` TO `+quote(stray))
	f.run(t, secret.Secrets{Current: secretA})
	var n int
	if err := f.super.QueryRowContext(context.Background(),
		`SELECT count(*) FROM pg_auth_members a JOIN pg_roles m ON m.oid = a.member WHERE m.rolname = $1`,
		f.name(roles.Conversation)).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Errorf("the conversation role still holds %d memberships", n)
	}
	var in int
	if err := f.super.QueryRowContext(context.Background(),
		`SELECT count(*) FROM pg_auth_members a JOIN pg_roles r ON r.oid = a.roleid WHERE r.rolname = $1`,
		f.name(roles.Owner)).Scan(&in); err != nil {
		t.Fatal(err)
	}
	if in != 0 {
		t.Errorf("%d roles are still members of the owner", in)
	}
}

func TestAPasswordUnderAnUnknownSecretStopsTheRun(t *testing.T) {
	f := setup(t)
	f.run(t, secret.Secrets{Current: secretA})
	// A new secret with no previous one: a mistyped secret on the migrator.
	_, err := Run(context.Background(), f.opts(secret.Secrets{Current: secretB}))
	if !errors.Is(err, ErrUnknownPassword) {
		t.Errorf("Run under a new secret alone = %v, want ErrUnknownPassword", err)
	}
	f.passwordsAre(t, secretA)
	// With the stored secret held as the previous one, the run moves them.
	res := f.run(t, secret.Secrets{Current: secretB, Previous: secretA})
	if res.Changed != 5 {
		t.Errorf("Changed = %d, want 5", res.Changed)
	}
	f.passwordsAre(t, secretB)
}

func TestASealedValueThatDoesNotOpenStopsTheRunBeforeAnyPasswordChanges(t *testing.T) {
	f := setup(t)
	f.run(t, secret.Secrets{Current: secretA})
	f.asOwner(t, `CREATE TABLE probe (v_sealed bytea, w text)`)
	// An empty value is not a sealed value; neither is one whose ciphertext was altered.
	tampered := f.sealed(t, "probe", "v_sealed", secretA)
	tampered[len(tampered)-1] ^= 0x01
	for _, c := range []struct {
		name  string
		value []byte
	}{{"empty", []byte{}}, {"tampered", tampered}} {
		f.exec(t, `DELETE FROM probe`)
		f.exec(t, `INSERT INTO probe VALUES ($1, 'one')`, c.value)
		_, err := Run(context.Background(), f.opts(secret.Secrets{Current: secretB, Previous: secretA}))
		if !errors.Is(err, ErrSealedValue) || !strings.Contains(err.Error(), "probe.v_sealed") {
			t.Errorf("%s: Run = %v, want ErrSealedValue naming probe.v_sealed", c.name, err)
		}
		f.passwordsAre(t, secretA)
	}
}

// The owner pool connects after the pinned connection did, so its failure surfaces from
// the schema runner; the driver's text names the user and the host, and the run must
// read it as the named reason, whose text is never logged.
func TestAConnectFailureAnywhereReadsAsUnreachable(t *testing.T) {
	connect := &pgconn.ConnectError{Config: &pgconn.Config{User: "someone", Database: "d"}}
	wrapped := fmt.Errorf("schema: create tracking table: %w", connect)
	if err := unreachable(wrapped); !errors.Is(err, ErrUnreachable) {
		t.Errorf("unreachable(a wrapped connect error) = %v, want ErrUnreachable", err)
	}
	other := errors.New("schema: something else")
	if err := unreachable(other); err != other {
		t.Errorf("unreachable(another error) = %v, want it unchanged", err)
	}
}

func TestAShortSecretIsRefused(t *testing.T) {
	closed := "postgres://nobody@127.0.0.1:1/none?sslmode=disable&connect_timeout=2"
	o := Options{SuperuserURL: closed, Schema: "fine", Prefix: "t1_1_", Secrets: secret.Secrets{Current: []byte(strings.Repeat("s", 31))}}
	if _, err := Run(context.Background(), o); !errors.Is(err, ErrSecret) {
		t.Errorf("Run with a 31-byte secret = %v, want ErrSecret", err)
	}
}

func TestARunWithANewSecretEndsTheOldSessions(t *testing.T) {
	f := setup(t)
	f.run(t, secret.Secrets{Current: secretA})
	ctx := context.Background()
	pools, err := roles.Open(dbtest.BaseURL(t), f.prefix, secret.Secrets{Current: secretA})
	if err != nil {
		t.Fatal(err)
	}
	defer pools.Close()
	held, err := pools.DB(roles.Console).Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	if _, err := held.ExecContext(ctx, `SELECT 1`); err != nil {
		t.Fatal(err)
	}

	res := f.run(t, secret.Secrets{Current: secretB, Previous: secretA})
	if res.Changed != 5 {
		t.Errorf("Changed = %d, want 5", res.Changed)
	}
	if res.Ended < 1 {
		t.Errorf("Ended = %d, want at least 1", res.Ended)
	}
	if _, err := held.ExecContext(ctx, `SELECT 1`); err == nil {
		t.Error("a session opened with the old secret still works after the rotation")
	}
}

func TestARunReSealsUnderTheCurrentSecret(t *testing.T) {
	f := setup(t)
	f.run(t, secret.Secrets{Current: secretA})
	f.asOwner(t, `CREATE TABLE probe (v_sealed bytea, w text)`)
	f.exec(t, `INSERT INTO probe VALUES ($1, 'one'), ($2, 'two'), (NULL, 'three')`,
		f.sealed(t, "probe", "v_sealed", secretA), f.sealed(t, "probe", "v_sealed", secretA))

	res := f.run(t, secret.Secrets{Current: secretB, Previous: secretA})
	if res.Resealed != 2 {
		t.Errorf("Resealed = %d, want 2", res.Resealed)
	}
	vals := f.values(t, `SELECT v_sealed FROM probe WHERE v_sealed IS NOT NULL`)
	if len(vals) != 2 {
		t.Fatalf("%d sealed values, want 2", len(vals))
	}
	for _, v := range vals {
		if !bytes.Equal(keyIDOf(v), secret.KeyID(secretB)) {
			t.Error("a value does not carry the current secret's key identifier")
		}
		if _, err := secret.Open(secret.Secrets{Current: secretB}, "probe.v_sealed", v); err != nil {
			t.Errorf("a re-sealed value does not open under the current secret: %v", err)
		}
	}
}

func TestASealUnderAnUnknownSecretStopsTheRunBeforeAnyPasswordChanges(t *testing.T) {
	f := setup(t)
	f.run(t, secret.Secrets{Current: secretA})
	f.asOwner(t, `CREATE TABLE probe (v_sealed bytea, w text)`)
	f.exec(t, `INSERT INTO probe VALUES ($1, 'one')`, f.sealed(t, "probe", "v_sealed", secretA))

	_, err := Run(context.Background(), f.opts(secret.Secrets{Current: secretC}))
	if !errors.Is(err, ErrUnknownSeal) || !strings.Contains(err.Error(), "probe.v_sealed") {
		t.Errorf("Run under an unknown secret = %v, want ErrUnknownSeal naming probe.v_sealed", err)
	}
	f.passwordsAre(t, secretA)
}

func TestASealedColumnMustBeBytea(t *testing.T) {
	f := setup(t)
	// Planted after a first run, as the owner: an object someone else owns stops the run
	// before the sealed columns are read.
	f.run(t, secret.Secrets{Current: secretA})
	f.asOwner(t, `CREATE TABLE textual (x_sealed text)`)
	_, err := Run(context.Background(), f.opts(secret.Secrets{Current: secretA}))
	if !errors.Is(err, ErrSealedColumn) {
		t.Errorf("Run with a text sealed column = %v, want ErrSealedColumn", err)
	}
}

func TestASealedColumnOutsideAPlainTableIsRefused(t *testing.T) {
	refused := []struct {
		name  string
		stmts []string
	}{
		{"a partitioned table", []string{
			`CREATE TABLE parted (k int, y_sealed bytea) PARTITION BY RANGE (k)`,
			`CREATE TABLE parted_one PARTITION OF parted FOR VALUES FROM (0) TO (10)`,
		}},
		{"an inheritance tree", []string{
			`CREATE TABLE parent (y_sealed bytea)`,
			`CREATE TABLE child () INHERITS (parent)`,
		}},
		{"a materialised view", []string{
			`CREATE MATERIALIZED VIEW mv AS SELECT '\x00'::bytea AS y_sealed`,
		}},
	}
	for _, c := range refused {
		t.Run(c.name, func(t *testing.T) {
			f := setup(t)
			f.run(t, secret.Secrets{Current: secretA})
			f.asOwner(t, c.stmts...)
			_, err := Run(context.Background(), f.opts(secret.Secrets{Current: secretA}))
			if !errors.Is(err, ErrSealedColumn) {
				t.Errorf("Run = %v, want ErrSealedColumn", err)
			}
		})
	}
	t.Run("an index and a view on a plain table", func(t *testing.T) {
		f := setup(t)
		f.run(t, secret.Secrets{Current: secretA})
		f.asOwner(t,
			`CREATE TABLE plain (y_sealed bytea)`,
			`CREATE INDEX plain_y ON plain (y_sealed)`,
			`CREATE VIEW plain_view AS SELECT y_sealed FROM plain`)
		if _, err := Run(context.Background(), f.opts(secret.Secrets{Current: secretA})); err != nil {
			t.Errorf("Run = %v, want success: an index's and a view's columns are not listed", err)
		}
	})
}

func TestTheRunWaitsForTheLock(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	o := f.opts(secret.Secrets{Current: secretA})
	o.LockWait = 500 * time.Millisecond
	holder, err := f.super.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Close()
	if _, err := holder.ExecContext(ctx, `SELECT pg_advisory_lock($1)`, o.LockKey); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	_, err = Run(ctx, o)
	if !errors.Is(err, ErrLockHeld) {
		t.Errorf("Run while the lock is held = %v, want ErrLockHeld", err)
	}
	if took := time.Since(start); took > 2*time.Second {
		t.Errorf("Run took %v to give up, want under two seconds", took)
	}
	if _, err := holder.ExecContext(ctx, `SELECT pg_advisory_unlock($1)`, o.LockKey); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(ctx, o); err != nil {
		t.Errorf("Run after the lock is released = %v", err)
	}
}

func TestARunRefusesANonSuperuser(t *testing.T) {
	f := setup(t)
	user := f.prefix + "plain"
	const password = "plain-test-password-0001"
	f.exec(t, `CREATE ROLE `+quote(user)+` LOGIN PASSWORD '`+password+`'`)
	o := f.opts(secret.Secrets{Current: secretA})
	o.SuperuserURL = f.loginURL(t, user, password)
	if _, err := Run(context.Background(), o); !errors.Is(err, ErrNotSuperuser) {
		t.Errorf("Run as a plain role = %v, want ErrNotSuperuser", err)
	}
}

func TestABadNameIsRefused(t *testing.T) {
	// A closed loopback port: with the check skipped, the run reads ErrUnreachable and
	// makes no role.
	closed := "postgres://nobody@127.0.0.1:1/none?sslmode=disable&connect_timeout=2"
	for _, o := range []Options{
		{SuperuserURL: closed, Schema: "Bad-Name", Prefix: "t1_1_", Secrets: secret.Secrets{Current: secretA}},
		{SuperuserURL: closed, Schema: "fine", Prefix: "x", Secrets: secret.Secrets{Current: secretA}},
	} {
		if _, err := Run(context.Background(), o); !errors.Is(err, ErrName) {
			t.Errorf("schema %q, prefix %q: Run = %v, want ErrName", o.Schema, o.Prefix, err)
		}
	}
}

func TestTheMigratorsSessionLogsNoPassword(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	conn, err := f.super.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer discard(conn)
	// Most of these are off by default: start from values that log, or the test could
	// not fail.
	for _, s := range []string{
		`SET log_statement = 'all'`,
		`SET log_min_error_statement = 'info'`,
		`SET log_min_duration_statement = 0`,
		`SET log_min_duration_sample = 0`,
		`SET log_transaction_sample_rate = 1`,
		`SET debug_print_parse = on`,
		`SET debug_print_rewritten = on`,
		`SET debug_print_plan = on`,
		`SET pg_stat_statements.track_utility = on`,
	} {
		if _, err := conn.ExecContext(ctx, s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
	if err := prepareSession(ctx, conn); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ setting, want string }{
		{"log_statement", "none"},
		{"log_min_error_statement", "panic"},
		{"log_min_duration_statement", "-1"},
		{"log_min_duration_sample", "-1"},
		{"log_transaction_sample_rate", "0"},
		{"debug_print_parse", "off"},
		{"debug_print_rewritten", "off"},
		{"debug_print_plan", "off"},
		{"pg_stat_statements.track_utility", "off"},
	} {
		var got string
		if err := conn.QueryRowContext(ctx, `SHOW `+c.setting).Scan(&got); err != nil {
			t.Fatalf("SHOW %s: %v", c.setting, err)
		}
		if got != c.want {
			t.Errorf("%s = %s, want %s", c.setting, got, c.want)
		}
	}
}

func TestARowWithTwoSealedColumnsIsResealedWhole(t *testing.T) {
	f := setup(t)
	f.run(t, secret.Secrets{Current: secretA})
	f.asOwner(t, `CREATE TABLE probe2 (v_sealed bytea, x_sealed bytea)`)
	f.exec(t, `INSERT INTO probe2 VALUES ($1, $2)`,
		f.sealed(t, "probe2", "v_sealed", secretA), f.sealed(t, "probe2", "x_sealed", secretA))

	res := f.run(t, secret.Secrets{Current: secretB, Previous: secretA})
	if res.Resealed != 2 {
		t.Errorf("Resealed = %d, want 2", res.Resealed)
	}
	for _, col := range []string{"v_sealed", "x_sealed"} {
		vals := f.values(t, `SELECT `+col+` FROM probe2`)
		if len(vals) != 1 || !bytes.Equal(keyIDOf(vals[0]), secret.KeyID(secretB)) {
			t.Errorf("%s does not carry the current secret's key identifier", col)
		}
	}
}

func TestTheServingRolesLogInOnlyWithTheirPassword(t *testing.T) {
	dbtest.RequirePasswordAuth(t)
	f := setup(t)
	f.run(t, secret.Secrets{Current: secretA})
	ctx := context.Background()
	base := dbtest.BaseURL(t)

	underA, err := roles.Open(base, f.prefix, secret.Secrets{Current: secretA})
	if err != nil {
		t.Fatal(err)
	}
	defer underA.Close()
	for _, k := range roles.Serving() {
		if err := underA.DB(k).PingContext(ctx); err != nil {
			t.Errorf("%s under its own secret: %v", k, err)
		}
	}

	underB, err := roles.Open(base, f.prefix, secret.Secrets{Current: secretB})
	if err != nil {
		t.Fatal(err)
	}
	defer underB.Close()
	if err := underB.DB(roles.Console).PingContext(ctx); !errors.Is(err, roles.ErrLoginRefused) {
		t.Errorf("console under another secret = %v, want ErrLoginRefused", err)
	}

	both, err := roles.Open(base, f.prefix, secret.Secrets{Current: secretB, Previous: secretA})
	if err != nil {
		t.Fatal(err)
	}
	defer both.Close()
	if err := both.DB(roles.Console).PingContext(ctx); err != nil {
		t.Errorf("console under {B, A} = %v, want the previous secret's login", err)
	}
	if !both.UsingPrevious() {
		t.Error("UsingPrevious is false after logging in with the previous secret")
	}
}

// privileges lists every privilege PUBLIC and the five serving roles hold in the schema,
// with and without grant option, one line each: "<grantee> <kind> <object> <privilege>".
// A column privilege is listed only where the table privilege is not held, by its column.
func (f fixture) privileges(t *testing.T) []string {
	t.Helper()
	grantees := []string{"public"}
	for _, k := range roles.Serving() {
		grantees = append(grantees, f.name(k))
	}
	var tablePrivs []string
	for _, p := range []string{"SELECT", "INSERT", "UPDATE", "DELETE", "TRUNCATE", "REFERENCES", "TRIGGER"} {
		tablePrivs = append(tablePrivs, p, p+" WITH GRANT OPTION")
	}
	var version int
	if err := f.super.QueryRowContext(context.Background(), `SELECT current_setting('server_version_num')::int`).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version >= 170000 {
		tablePrivs = append(tablePrivs, "MAINTAIN", "MAINTAIN WITH GRANT OPTION")
	}
	var columnPrivs []string
	for _, p := range []string{"SELECT", "INSERT", "UPDATE", "REFERENCES"} {
		columnPrivs = append(columnPrivs, p, p+" WITH GRANT OPTION")
	}
	var out []string
	for _, q := range []struct {
		query string
		privs []string
	}{
		{`SELECT g || ' table ' || c.relname || ' ' || p FROM unnest($1::text[]) g, unnest($2::text[]) p, pg_class c
		  WHERE c.relnamespace = $3::regnamespace AND has_table_privilege(g, c.oid, p)`, tablePrivs},
		{`SELECT g || ' column ' || c.relname || '.' || a.attname || ' ' || p
		  FROM unnest($1::text[]) g, unnest($2::text[]) p, pg_class c JOIN pg_attribute a ON a.attrelid = c.oid
		  WHERE c.relnamespace = $3::regnamespace AND c.relkind IN ('r', 'p', 'v', 'm', 'f') AND a.attnum > 0 AND NOT a.attisdropped
		    AND has_column_privilege(g, c.oid, a.attnum, p) AND NOT has_table_privilege(g, c.oid, p)`, columnPrivs},
		{`SELECT g || ' routine ' || r.proname || ' ' || p FROM unnest($1::text[]) g, unnest($2::text[]) p, pg_proc r
		  WHERE r.pronamespace = $3::regnamespace AND has_function_privilege(g, r.oid, p)`,
			[]string{"EXECUTE", "EXECUTE WITH GRANT OPTION"}},
		{`SELECT g || ' schema ' || n.nspname || ' ' || p FROM unnest($1::text[]) g, unnest($2::text[]) p, pg_namespace n
		  WHERE n.oid = $3::regnamespace AND has_schema_privilege(g, n.oid, p)`,
			[]string{"USAGE", "CREATE", "USAGE WITH GRANT OPTION", "CREATE WITH GRANT OPTION"}},
	} {
		rows, err := f.super.QueryContext(context.Background(), q.query, grantees, q.privs, f.schema)
		if err != nil {
			t.Fatalf("%s: %v", q.query, err)
		}
		for rows.Next() {
			var line string
			if err := rows.Scan(&line); err != nil {
				t.Fatal(err)
			}
			out = append(out, line)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
	}
	sort.Strings(out)
	return out
}

// wantPrivileges is the grant matrix (Ruling 2 B; decisions 9 and 15), written out again
// here rather than read from grants.
func (f fixture) wantPrivileges(t *testing.T) []string {
	t.Helper()
	sched, err := schedule.Parse(schema.ScheduleFile())
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, k := range roles.Serving() {
		out = append(out, f.name(k)+" schema "+f.schema+" USAGE")
	}
	conv, console, identity, export, deletion := f.name(roles.Conversation), f.name(roles.Console),
		f.name(roles.Identity), f.name(roles.Export), f.name(roles.Deletion)
	out = append(out,
		conv+" routine append_event_log EXECUTE",
		conv+" routine append_safety_log EXECUTE",
		conv+" routine append_suppression_log EXECUTE",
		console+" routine append_event_log EXECUTE",
		console+" table schema_applied SELECT",
		console+" table revision SELECT",
		console+" table revision INSERT",
		console+" column revision.status UPDATE",
		console+" column revision.commit_sha UPDATE",
		console+" routine revision_was_served EXECUTE",
		console+" table content_file SELECT",
		console+" table content_file INSERT",
		console+" table configuration_file SELECT",
		console+" table configuration_file INSERT",
		console+" table overlay_file SELECT",
		console+" table overlay_file INSERT",
		console+" table processor_terms_file SELECT",
		console+" table processor_terms_file INSERT",
		identity+" routine append_consent_record EXECUTE",
		identity+" routine append_event_log EXECUTE",
		identity+" routine front_door_events EXECUTE",
		identity+" table consent_key INSERT",
		identity+" table operator_user SELECT",
		identity+" table operator_user INSERT",
		identity+" table operator_credential SELECT",
		identity+" table operator_credential INSERT",
		identity+" table member SELECT",
		identity+" table member INSERT",
		identity+" table member_credential SELECT",
		identity+" table member_credential INSERT",
		identity+" table sealed_key SELECT",
		identity+" table sealed_key INSERT",
		identity+" column sealed_key.retired_at UPDATE",
		identity+" column sealed_key.retirement_seq UPDATE",
		identity+" routine next_revocation_seq EXECUTE",
		identity+" table host_link SELECT",
		identity+" table host_link INSERT",
	)
	for _, table := range sched.MemberLinkedTables() {
		out = append(out, export+" table "+table+" SELECT", deletion+" table "+table+" DELETE")
	}
	for _, table := range sched.Tables {
		if sched.ClassOf(table.Name) == schedule.Pseudonymous {
			out = append(out, export+" table "+table.Name+" SELECT")
		}
	}
	sort.Strings(out)
	return out
}

func (f fixture) privilegesAreTheMatrix(t *testing.T) {
	t.Helper()
	got, want := f.privileges(t), f.wantPrivileges(t)
	gotSet, wantSet := map[string]bool{}, map[string]bool{}
	for _, g := range got {
		gotSet[g] = true
	}
	for _, w := range want {
		wantSet[w] = true
	}
	for _, g := range got {
		if !wantSet[g] {
			t.Errorf("held and not in the matrix: %s", g)
		}
	}
	for _, w := range want {
		if !gotSet[w] {
			t.Errorf("in the matrix and not held: %s", w)
		}
	}
}

func TestTheGrantsAreExactlyTheMatrix(t *testing.T) {
	f := setup(t)
	f.run(t, secret.Secrets{Current: secretA})
	f.privilegesAreTheMatrix(t)
}

func (f fixture) has(t *testing.T, query string, args ...any) bool {
	t.Helper()
	var v bool
	if err := f.super.QueryRowContext(context.Background(), query, args...).Scan(&v); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return v
}

func TestARunRevokesEveryGrantItDoesNotMake(t *testing.T) {
	f := setup(t)
	s := secret.Secrets{Current: secretA}
	f.run(t, s)
	conv, console, export := f.name(roles.Conversation), f.name(roles.Console), f.name(roles.Export)

	f.exec(t, `GRANT UPDATE ON revision TO `+quote(console))
	f.exec(t, `GRANT SELECT (version) ON consent_record TO `+quote(conv))
	f.exec(t, `GRANT EXECUTE ON FUNCTION verify_chain(text) TO PUBLIC`)
	f.exec(t, `GRANT SELECT ON safety_log TO `+quote(export)+` WITH GRANT OPTION`)
	ctx := context.Background()
	conn, err := f.super.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		`SET ROLE ` + quote(export),
		`GRANT SELECT ON safety_log TO ` + quote(conv),
		`RESET ROLE`,
	} {
		if _, err := conn.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	conn.Close()
	f.asOwner(t, `CREATE PROCEDURE probe_proc() LANGUAGE sql AS $$ SELECT 1 $$`)
	f.exec(t, `GRANT CREATE ON SCHEMA `+quote(f.schema)+` TO `+quote(conv))

	planted := []struct {
		what, query string
		args        []any
	}{
		{"console's UPDATE on revision", `SELECT has_table_privilege($1, 'revision', 'UPDATE')`, []any{console}},
		{"conversation's column SELECT on consent_record", `SELECT has_column_privilege($1, 'consent_record', 'version', 'SELECT')`, []any{conv}},
		{"PUBLIC's EXECUTE on verify_chain", `SELECT has_function_privilege('public', 'verify_chain(text)', 'EXECUTE')`, nil},
		{"export's grant option on safety_log", `SELECT has_table_privilege($1, 'safety_log', 'SELECT WITH GRANT OPTION')`, []any{export}},
		{"conversation's SELECT on safety_log, passed on by export", `SELECT has_table_privilege($1, 'safety_log', 'SELECT')`, []any{conv}},
		{"PUBLIC's EXECUTE on a new procedure", `SELECT has_function_privilege('public', 'probe_proc()', 'EXECUTE')`, nil},
		{"conversation's CREATE on the schema", `SELECT has_schema_privilege($1, $2, 'CREATE')`, []any{conv, f.schema}},
	}
	for _, p := range planted {
		if !f.has(t, p.query, p.args...) {
			t.Fatalf("the plant did not take: %s", p.what)
		}
	}

	f.run(t, s)
	for _, p := range planted {
		if f.has(t, p.query, p.args...) {
			t.Errorf("still held after the next run: %s", p.what)
		}
	}
	f.privilegesAreTheMatrix(t)
}

func TestAnObjectTheOwnerDoesNotOwnStopsTheRun(t *testing.T) {
	// Each is made by the superuser before any run: the owner did not make it.
	for _, c := range []struct{ name, stmt, ownerOf string }{
		{"a table", `CREATE TABLE stray (x int)`,
			`SELECT pg_get_userbyid(relowner) FROM pg_class WHERE relname = 'stray' AND relnamespace = $1::regnamespace`},
		{"a function", `CREATE FUNCTION stray() RETURNS int LANGUAGE sql AS $$ SELECT 1 $$`,
			`SELECT pg_get_userbyid(proowner) FROM pg_proc WHERE proname = 'stray' AND pronamespace = $1::regnamespace`},
		{"a type", `CREATE TYPE stray AS ENUM ('a', 'b')`,
			`SELECT pg_get_userbyid(typowner) FROM pg_type WHERE typname = 'stray' AND typnamespace = $1::regnamespace`},
		{"a sequence", `CREATE SEQUENCE stray`,
			`SELECT pg_get_userbyid(relowner) FROM pg_class WHERE relname = 'stray' AND relnamespace = $1::regnamespace`},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := setup(t)
			f.exec(t, c.stmt)
			res, err := Run(context.Background(), f.opts(secret.Secrets{Current: secretA}))
			if !errors.Is(err, ErrForeignObject) {
				t.Fatalf("Run with a foreign object in the schema = %v, want ErrForeignObject", err)
			}
			if len(res.Applied) != 0 {
				t.Errorf("Applied = %v before the refusal, want none", res.Applied)
			}
			if f.has(t, `SELECT to_regclass($1) IS NOT NULL`, f.schema+".schema_applied") {
				t.Error("the chain was applied before the refusal")
			}
			var owner string
			if err := f.super.QueryRowContext(context.Background(), c.ownerOf, f.schema).Scan(&owner); err != nil {
				t.Fatal(err)
			}
			if owner == f.name(roles.Owner) {
				t.Error("the foreign object was taken over by the owner role")
			}
		})
	}
}

// A wrong superuser password, or a role that does not exist, reads as its own error, not
// as an unreachable database. CI's password authentication answers 28P01 for a role that
// does not exist, and a local trust setup 28000; both are a refused login.
func TestTheLoginRefusalIsItsOwnError(t *testing.T) {
	f := setup(t)
	o := f.opts(secret.Secrets{Current: secretA})
	o.SuperuserURL = f.loginURL(t, f.prefix+"nobody", "placeholder")
	_, err := Run(context.Background(), o)
	if !errors.Is(err, ErrLoginRefused) {
		t.Errorf("Run with a role that does not exist = %v, want ErrLoginRefused", err)
	}
	if errors.Is(err, ErrUnreachable) {
		t.Errorf("Run with a role that does not exist reads as unreachable too: %v", err)
	}

	o.SuperuserURL = "postgres://nobody@127.0.0.1:1/none?sslmode=disable&connect_timeout=2"
	_, err = Run(context.Background(), o)
	if !errors.Is(err, ErrUnreachable) {
		t.Errorf("Run against a closed port = %v, want ErrUnreachable", err)
	}
	if errors.Is(err, ErrLoginRefused) {
		t.Errorf("Run against a closed port reads as a refused login: %v", err)
	}
}
