// Package migrate is the one-shot migrator: the only code that holds the superuser URL.
//
// A run makes the NOLOGIN owner role and the five serving roles, resets their attributes
// and memberships, refuses a schema holding an object the owner does not own, applies the
// migration chain as the owner (so the owner owns every table, function and trigger from
// birth), makes the serving roles' grants, sets each serving role's password from the
// instance secret, moves every sealed value to the current secret, records the schema
// version and exits. The instance never holds a credential that can alter what this
// creates.
//
// # Grants
//
// No migration file names a role. Every grant on a table or routine in the schema is made
// here, after the chain: the run revokes every table and routine privilege, and CREATE on
// the schema, from PUBLIC and the five serving roles, then makes exactly the grants in the
// grants table, in one transaction. A grant the owner made that the table no longer makes
// is gone after the next run, and so is one a serving role passed on. A grant that
// reached a serving role from a grantor outside the six is not: the revoke acts as the
// owner and removes only what the owner, or a role being revoked, granted. The isolation
// gate refuses such a grant by its grantor.
//
// # Passwords
//
// A role's password never reaches the database in plain text: the run sends the SCRAM
// verifier computed from the secret, then reads it back, since Postgres stores a string
// that merely looks like a verifier as a plaintext password without a word. Before any
// statement, the run's own session switches off every setting that would put a
// statement's text in the server's log or statistics.
//
// # Rotation
//
// With the previous secret set beside a new one, one transaction moves every serving
// role's password and every sealed value to the new secret, together or not at all; that
// transaction is the rotation's record. The run then ends every session of a role whose
// password it changed, so a session opened with the old secret does not outlive it.
//
// The statements here are role, schema and catalogue statements. None reads or writes
// member data.
package migrate

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"

	"mentor.example/server/storage/roles"
	"mentor.example/server/storage/schedule"
	"mentor.example/server/storage/schema"
	"mentor.example/server/storage/secret"
)

// Schema is the production schema every table, function and trigger lives in.
const Schema = "instance"

// Options is one run's settings.
type Options struct {
	SuperuserURL string
	Schema       string
	Prefix       string
	Secrets      secret.Secrets
	LockKey      int64
	LockWait     time.Duration
}

// Result is what a run did.
type Result struct {
	Applied  []string // migration files applied by this run, in order; returned with an error too
	Changed  int      // serving roles whose password this run changed
	Resealed int      // sealed values moved to the current secret
	Ended    int      // sessions ended because their role's password changed
	Version  string   // schema_applied's highest file name after the run
}

var (
	ErrUnreachable     = errors.New("migrate: the database cannot be reached")
	ErrLoginRefused    = errors.New("migrate: the database refused the superuser URL's login")
	ErrNotSuperuser    = errors.New("migrate: the database URL's role is not a superuser")
	ErrLockHeld        = errors.New("migrate: another migrator holds the lock")
	ErrName            = errors.New("migrate: a schema or role name is not a plain lower-case name")
	ErrSecret          = errors.New("migrate: the instance secret is shorter than 32 bytes")
	ErrSealedColumn    = errors.New("migrate: a sealed column is not a bytea column of an ordinary table")
	ErrSealedValue     = errors.New("migrate: a sealed value does not open")
	ErrUnknownSeal     = errors.New("migrate: a sealed value is under a secret this run does not hold")
	ErrUnknownPassword = errors.New("migrate: a role's password is under a secret this run does not hold")
	ErrVerifier        = errors.New("migrate: a role's password was not stored as given")
	ErrForeignObject   = errors.New("migrate: the schema holds an object the owner role does not own")
	ErrSchedule        = errors.New("migrate: the embedded schedule does not parse")
)

// minSecret is the shortest instance secret a run derives from; config refuses shorter
// ones first, and this is the second line.
const minSecret = 32

var (
	schemaShape   = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	verifierShape = regexp.MustCompile(`^SCRAM-SHA-256\$4096:[A-Za-z0-9+/=]+\$[A-Za-z0-9+/=]+:[A-Za-z0-9+/=]+$`)
)

const lockPoll = 250 * time.Millisecond

// Run applies the chain, sets up the roles, rotates when the secret has changed, and
// returns what it did.
func Run(ctx context.Context, o Options) (Result, error) {
	var res Result

	if len(o.Schema) > 63 || !schemaShape.MatchString(o.Schema) || !roles.ValidPrefix(o.Prefix) {
		return res, ErrName
	}
	if len(o.Secrets.Current) < minSecret {
		return res, ErrSecret
	}

	cfg, err := pgx.ParseConfig(o.SuperuserURL)
	if err != nil {
		return res, fmt.Errorf("%w: %w", ErrUnreachable, err)
	}
	db := stdlib.OpenDB(*cfg)
	defer db.Close()
	conn, err := db.Conn(ctx)
	if err != nil {
		if roles.LoginRefused(err) {
			return res, fmt.Errorf("%w: %w", ErrLoginRefused, err)
		}
		return res, fmt.Errorf("%w: %w", ErrUnreachable, err)
	}
	// Discarding the connection ends its session, which releases the lock.
	defer discard(conn)

	var super bool
	if err := conn.QueryRowContext(ctx, `SELECT rolsuper FROM pg_roles WHERE rolname = current_user`).Scan(&super); err != nil {
		return res, fmt.Errorf("%w: %w", ErrUnreachable, err)
	}
	if !super {
		return res, ErrNotSuperuser
	}

	if err := prepareSession(ctx, conn); err != nil {
		return res, err
	}
	if err := lock(ctx, conn, o.LockKey, o.LockWait); err != nil {
		return res, err
	}
	if err := prepareRoles(ctx, conn, o); err != nil {
		return res, err
	}
	if err := refuseForeignObjects(ctx, conn, o); err != nil {
		return res, err
	}

	owner := stdlib.OpenDB(*cfg, stdlib.OptionAfterConnect(func(ctx context.Context, c *pgx.Conn) error {
		if _, err := c.Exec(ctx, `SET ROLE `+quote(roles.Name(o.Prefix, roles.Owner))); err != nil {
			return err
		}
		_, err := c.Exec(ctx, `SET search_path TO `+quote(o.Schema))
		return err
	}))
	defer owner.Close()
	owner.SetMaxOpenConns(1)

	res.Applied, err = schema.Apply(ctx, owner)
	if err != nil {
		return res, unreachable(err)
	}

	// Before rotate, so that a role whose password changes already holds its grants.
	if err := grant(ctx, conn, o); err != nil {
		return res, unreachable(err)
	}

	changed, resealed, err := rotate(ctx, conn, o, secret.Verifier)
	if err != nil {
		return res, unreachable(err)
	}
	res.Changed, res.Resealed = len(changed), resealed

	if len(changed) > 0 {
		if err := conn.QueryRowContext(ctx,
			`SELECT count(*) FILTER (WHERE pg_terminate_backend(pid, 5000)) FROM pg_stat_activity
			 WHERE usename = ANY($1) AND pid <> pg_backend_pid()`, changed).Scan(&res.Ended); err != nil {
			return res, fmt.Errorf("migrate: end sessions: %w", err)
		}
	}

	if res.Version, err = schema.Recorded(ctx, owner); err != nil {
		return res, unreachable(err)
	}
	return res, nil
}

// unreachable reads a failure to connect, wherever it surfaced, as ErrUnreachable. The
// driver's connect error names the user and the host, and a named reason is logged
// without its text.
func unreachable(err error) error {
	var connect *pgconn.ConnectError
	if errors.As(err, &connect) {
		return fmt.Errorf("%w: %w", ErrUnreachable, err)
	}
	return err
}

// prepareSession switches off, for this session, every setting that would put a
// statement's text, and so a verifier, in the server's log or statistics.
func prepareSession(ctx context.Context, conn *sql.Conn) error {
	for _, stmt := range []string{
		`SET log_statement = 'none'`,
		`SET log_min_error_statement = 'panic'`,
		`SET log_min_duration_statement = -1`,
		`SET log_min_duration_sample = -1`,
		`SET log_transaction_sample_rate = 0`,
		`SET debug_print_parse = off`,
		`SET debug_print_rewritten = off`,
		`SET debug_print_plan = off`,
		`SET pg_stat_statements.track_utility = off`,
	} {
		if _, err := conn.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("migrate: prepare the session: %w", err)
		}
	}
	return nil
}

// lock takes the migrator's session lock, trying until wait has passed.
func lock(ctx context.Context, conn *sql.Conn, key int64, wait time.Duration) error {
	deadline := time.Now().Add(wait)
	for {
		var locked bool
		if err := conn.QueryRowContext(ctx, `SELECT pg_try_advisory_lock($1)`, key).Scan(&locked); err != nil {
			return fmt.Errorf("%w: %w", ErrUnreachable, err)
		}
		if locked {
			return nil
		}
		if !time.Now().Before(deadline) {
			return ErrLockHeld
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(lockPoll):
		}
	}
}

// prepareRoles makes the six roles and the schema, resets the roles' attributes, and
// revokes every membership they hold and every membership in them. It sets no password.
func prepareRoles(ctx context.Context, conn *sql.Conn, o Options) error {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("migrate: prepare roles: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	exec := func(stmt string, args ...any) error {
		if _, err := tx.ExecContext(ctx, stmt, args...); err != nil {
			return fmt.Errorf("migrate: prepare roles: %w", err)
		}
		return nil
	}
	exists := func(role string) (bool, error) {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM pg_roles WHERE rolname = $1`, role).Scan(&n); err != nil {
			return false, fmt.Errorf("migrate: prepare roles: %w", err)
		}
		return n > 0, nil
	}

	owner := quote(roles.Name(o.Prefix, roles.Owner))
	ok, err := exists(roles.Name(o.Prefix, roles.Owner))
	if err != nil {
		return err
	}
	if !ok {
		if err := exec(`CREATE ROLE ` + owner + ` NOLOGIN`); err != nil {
			return err
		}
	}
	if err := exec(`ALTER ROLE ` + owner + ` NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS NOINHERIT CONNECTION LIMIT -1 VALID UNTIL 'infinity'`); err != nil {
		return err
	}

	sch := quote(o.Schema)
	if err := exec(`CREATE SCHEMA IF NOT EXISTS ` + sch + ` AUTHORIZATION ` + owner); err != nil {
		return err
	}
	if err := exec(`ALTER SCHEMA ` + sch + ` OWNER TO ` + owner); err != nil {
		return err
	}

	var database string
	if err := tx.QueryRowContext(ctx, `SELECT current_database()`).Scan(&database); err != nil {
		return fmt.Errorf("migrate: prepare roles: %w", err)
	}

	all := []string{roles.Name(o.Prefix, roles.Owner)}
	for _, k := range roles.Serving() {
		name := roles.Name(o.Prefix, k)
		all = append(all, name)
		ok, err := exists(name)
		if err != nil {
			return err
		}
		if !ok {
			if err := exec(`CREATE ROLE ` + quote(name) + ` LOGIN`); err != nil {
				return err
			}
		}
		for _, stmt := range []string{
			`ALTER ROLE ` + quote(name) + ` LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS NOINHERIT CONNECTION LIMIT -1 VALID UNTIL 'infinity'`,
			`ALTER ROLE ` + quote(name) + ` IN DATABASE ` + quote(database) + ` SET search_path = ` + sch,
			`GRANT USAGE ON SCHEMA ` + sch + ` TO ` + quote(name),
		} {
			if err := exec(stmt); err != nil {
				return err
			}
		}
	}

	// Both directions: a membership one of the six holds, and a membership in one of them,
	// which would let its holder become the owner. From Postgres 16 a plain REVOKE
	// removes only the current role's grants, so each is revoked naming who granted it.
	rows, err := tx.QueryContext(ctx,
		`SELECT r.rolname, m.rolname, g.rolname FROM pg_auth_members a
		 JOIN pg_roles r ON r.oid = a.roleid
		 JOIN pg_roles m ON m.oid = a.member
		 JOIN pg_roles g ON g.oid = a.grantor
		 WHERE m.rolname = ANY($1) OR r.rolname = ANY($1)`, all)
	if err != nil {
		return fmt.Errorf("migrate: prepare roles: %w", err)
	}
	var revokes []string
	for rows.Next() {
		var role, member, grantor string
		if err := rows.Scan(&role, &member, &grantor); err != nil {
			rows.Close()
			return fmt.Errorf("migrate: prepare roles: %w", err)
		}
		revokes = append(revokes, `REVOKE `+quote(role)+` FROM `+quote(member)+` GRANTED BY `+quote(grantor))
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("migrate: prepare roles: %w", err)
	}
	for _, stmt := range revokes {
		if err := exec(stmt); err != nil {
			return err
		}
	}
	var left int
	if err := tx.QueryRowContext(ctx,
		`SELECT count(*) FROM pg_auth_members a
		 JOIN pg_roles m ON m.oid = a.member JOIN pg_roles r ON r.oid = a.roleid
		 WHERE m.rolname = ANY($1) OR r.rolname = ANY($1)`,
		all).Scan(&left); err != nil {
		return fmt.Errorf("migrate: prepare roles: %w", err)
	}
	if left != 0 {
		return fmt.Errorf("migrate: prepare roles: %d memberships remain after revoking them", left)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("migrate: prepare roles: %w", err)
	}
	return nil
}

// refuseForeignObjects stops the run when the schema holds a relation, routine or
// standalone type the owner role does not own (dw:221). Nothing is taken over: an object
// someone else made is theirs to remove. The error gives the count and no name.
func refuseForeignObjects(ctx context.Context, conn *sql.Conn, o Options) error {
	var n int
	if err := conn.QueryRowContext(ctx,
		`SELECT (SELECT count(*) FROM pg_class c WHERE c.relnamespace = n.oid AND c.relowner <> r.oid)
		      + (SELECT count(*) FROM pg_proc p WHERE p.pronamespace = n.oid AND p.proowner <> r.oid)
		      + (SELECT count(*) FROM pg_type t WHERE t.typnamespace = n.oid AND t.typowner <> r.oid
		           AND t.typrelid = 0
		           AND NOT EXISTS (SELECT 1 FROM pg_type e WHERE e.typarray = t.oid))
		 FROM pg_namespace n, pg_roles r
		 WHERE n.nspname = $1 AND r.rolname = $2`,
		o.Schema, roles.Name(o.Prefix, roles.Owner)).Scan(&n); err != nil {
		return fmt.Errorf("migrate: list the schema's objects: %w", err)
	}
	if n > 0 {
		return fmt.Errorf("%w: %d", ErrForeignObject, n)
	}
	return nil
}

// objectKind is what a grant is on.
type objectKind int

const (
	onTable objectKind = iota
	onRoutine
)

// The two sets a grant's object may name instead of one table. Each is expanded from the
// schedule, so no member-linked table is written here by name.
const (
	memberLinkedTables = "the member-linked tables"
	theLogs            = "the logs"
)

// grantRow is one grant the run makes: a privilege on an object, to a serving role.
type grantRow struct {
	role      roles.Kind
	privilege string
	kind      objectKind
	object    string
	columns   []string // for a table: the privilege is on these columns alone; nil for the whole table
}

// grants is every grant on an object in the schema, AD-10's, plus the console's read of
// the version. Nothing else is granted. The console moves a revision's status and the commit
// it was published as, and holds UPDATE on those two columns alone: the trigger lets nothing
// else change, and the privilege says so as well. The identity role retires a key, and holds
// UPDATE on its two retirement columns alone. Each story that first writes a scheduled table
// adds its role's grants here, and the same entries to the isolation gate's expected
// matrix, in one change.
var grants = []grantRow{
	{roles.Conversation, "EXECUTE", onRoutine, "append_event_log", nil},
	{roles.Conversation, "EXECUTE", onRoutine, "append_safety_log", nil},
	{roles.Conversation, "EXECUTE", onRoutine, "append_suppression_log", nil},
	{roles.Console, "EXECUTE", onRoutine, "append_event_log", nil},
	{roles.Console, "SELECT", onTable, "schema_applied", nil},
	{roles.Console, "SELECT", onTable, "revision", nil},
	{roles.Console, "INSERT", onTable, "revision", nil},
	{role: roles.Console, privilege: "UPDATE", kind: onTable, object: "revision", columns: []string{"status", "commit_sha"}},
	{roles.Console, "EXECUTE", onRoutine, "revision_was_served", nil},
	{roles.Console, "SELECT", onTable, "content_file", nil},
	{roles.Console, "INSERT", onTable, "content_file", nil},
	{roles.Console, "SELECT", onTable, "configuration_file", nil},
	{roles.Console, "INSERT", onTable, "configuration_file", nil},
	{roles.Console, "SELECT", onTable, "overlay_file", nil},
	{roles.Console, "INSERT", onTable, "overlay_file", nil},
	{roles.Console, "SELECT", onTable, "processor_terms_file", nil},
	{roles.Console, "INSERT", onTable, "processor_terms_file", nil},
	{roles.Identity, "EXECUTE", onRoutine, "append_consent_record", nil},
	{roles.Identity, "EXECUTE", onRoutine, "append_event_log", nil},
	{roles.Identity, "EXECUTE", onRoutine, "front_door_events", nil},
	{roles.Identity, "INSERT", onTable, "consent_key", nil},
	{roles.Identity, "SELECT", onTable, "operator_user", nil},
	{roles.Identity, "INSERT", onTable, "operator_user", nil},
	{roles.Identity, "SELECT", onTable, "operator_credential", nil},
	{roles.Identity, "INSERT", onTable, "operator_credential", nil},
	{roles.Identity, "SELECT", onTable, "member", nil},
	{roles.Identity, "INSERT", onTable, "member", nil},
	{roles.Identity, "SELECT", onTable, "member_credential", nil},
	{roles.Identity, "INSERT", onTable, "member_credential", nil},
	{roles.Identity, "SELECT", onTable, "sealed_key", nil},
	{roles.Identity, "INSERT", onTable, "sealed_key", nil},
	{role: roles.Identity, privilege: "UPDATE", kind: onTable, object: "sealed_key", columns: []string{"retired_at", "retirement_seq"}},
	{roles.Identity, "EXECUTE", onRoutine, "next_revocation_seq", nil},
	{roles.Identity, "SELECT", onTable, "host_link", nil},
	{roles.Identity, "INSERT", onTable, "host_link", nil},
	{roles.Export, "SELECT", onTable, memberLinkedTables, nil},
	{roles.Export, "SELECT", onTable, theLogs, nil},
	{roles.Deletion, "DELETE", onTable, memberLinkedTables, nil},
}

// grant revokes every table and routine privilege in the schema, and CREATE on the schema
// itself, from PUBLIC and the five serving roles, and makes the grants table's, in one
// transaction. CASCADE also takes a grant a role passed on through a grant option; without
// it the revoke fails. ALL ROUTINES reaches procedures, which ALL FUNCTIONS skips. The
// schema's USAGE grants are prepareRoles'.
func grant(ctx context.Context, conn *sql.Conn, o Options) error {
	sched, err := schedule.Parse(schema.ScheduleFile())
	if err != nil {
		return fmt.Errorf("%w: %w", ErrSchedule, err)
	}
	var logs []string
	for _, t := range sched.Tables {
		if sched.ClassOf(t.Name) == schedule.Pseudonymous {
			logs = append(logs, t.Name)
		}
	}
	sets := map[string][]string{
		memberLinkedTables: sched.MemberLinkedTables(),
		theLogs:            logs,
	}

	sch := quote(o.Schema)
	grantees := []string{"PUBLIC"}
	for _, k := range roles.Serving() {
		grantees = append(grantees, quote(roles.Name(o.Prefix, k)))
	}
	stmts := []string{
		`REVOKE ALL ON ALL TABLES IN SCHEMA ` + sch + ` FROM ` + strings.Join(grantees, ", ") + ` CASCADE`,
		`REVOKE ALL ON ALL ROUTINES IN SCHEMA ` + sch + ` FROM ` + strings.Join(grantees, ", ") + ` CASCADE`,
		`REVOKE CREATE ON SCHEMA ` + sch + ` FROM ` + strings.Join(grantees, ", ") + ` CASCADE`,
	}
	for _, g := range grants {
		objects := []string{g.object}
		if set, ok := sets[g.object]; ok {
			objects = set
		}
		kind := "TABLE"
		if g.kind == onRoutine {
			kind = "ROUTINE"
		}
		privilege := g.privilege
		if g.columns != nil {
			list := make([]string, len(g.columns))
			for i, c := range g.columns {
				list[i] = quote(c)
			}
			privilege += ` (` + strings.Join(list, ", ") + `)`
		}
		for _, obj := range objects {
			stmts = append(stmts, `GRANT `+privilege+` ON `+kind+` `+sch+`.`+quote(obj)+` TO `+quote(roles.Name(o.Prefix, g.role)))
		}
	}

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("migrate: grant: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	for _, stmt := range stmts {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("migrate: grant: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("migrate: grant: %w", err)
	}
	return nil
}

// sealedColumn is one column whose name ends in _sealed.
type sealedColumn struct {
	table, column string
}

// rowWrite is one row's changed sealed values.
type rowWrite struct {
	ctid    string
	columns []string
	values  [][]byte
}

// rotate moves every serving role's password and every sealed value to the current
// secret, in one transaction. It returns the roles whose password changed and the count of values it moved. Nothing
// moves unless every password and every sealed value is under a secret this run holds.
func rotate(ctx context.Context, conn *sql.Conn, o Options, verifier func(secret []byte, role string) string) (changed []string, resealed int, err error) {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return nil, 0, fmt.Errorf("migrate: rotate: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	columns, err := sealedColumns(ctx, tx, o.Schema)
	if err != nil {
		return nil, 0, err
	}

	// Read and re-seal everything before anything is written.
	type tableWrites struct {
		table  string
		writes []rowWrite
	}
	var pending []tableWrites
	for _, table := range tableOrder(columns) {
		cols := columns[table]
		qualified := quote(o.Schema) + "." + quote(table)
		if _, err := tx.ExecContext(ctx, `LOCK TABLE ONLY `+qualified+` IN EXCLUSIVE MODE`); err != nil {
			return nil, 0, fmt.Errorf("migrate: lock %s: %w", table, err)
		}
		list := make([]string, len(cols))
		for i, c := range cols {
			list[i] = quote(c)
		}
		rows, err := tx.QueryContext(ctx, `SELECT ctid::text, `+strings.Join(list, ", ")+` FROM ONLY `+qualified)
		if err != nil {
			return nil, 0, fmt.Errorf("migrate: read %s: %w", table, err)
		}
		var writes []rowWrite
		for rows.Next() {
			var ctid string
			values := make([][]byte, len(cols))
			dest := []any{&ctid}
			for i := range values {
				dest = append(dest, &values[i])
			}
			if err := rows.Scan(dest...); err != nil {
				rows.Close()
				return nil, 0, fmt.Errorf("migrate: read %s: %w", table, err)
			}
			w := rowWrite{ctid: ctid}
			for i, v := range values {
				if v == nil {
					continue
				}
				out, moved, err := secret.Reseal(o.Secrets, table+"."+cols[i], v)
				if errors.Is(err, secret.ErrUnknownKey) {
					rows.Close()
					return nil, 0, fmt.Errorf("%w: %s.%s", ErrUnknownSeal, table, cols[i])
				}
				if errors.Is(err, secret.ErrMalformed) || errors.Is(err, secret.ErrOpen) {
					rows.Close()
					return nil, 0, fmt.Errorf("%w: %s.%s", ErrSealedValue, table, cols[i])
				}
				if err != nil {
					rows.Close()
					return nil, 0, fmt.Errorf("migrate: %s.%s: %w", table, cols[i], err)
				}
				if moved {
					w.columns = append(w.columns, cols[i])
					w.values = append(w.values, out)
				}
			}
			if len(w.columns) > 0 {
				writes = append(writes, w)
			}
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, 0, fmt.Errorf("migrate: read %s: %w", table, err)
		}
		pending = append(pending, tableWrites{table, writes})
	}

	for _, k := range roles.Serving() {
		name := roles.Name(o.Prefix, k)
		v := verifier(o.Secrets.Current, name)
		if !verifierShape.MatchString(v) {
			return nil, 0, fmt.Errorf("%w: %s", ErrVerifier, name)
		}
		stored, err := storedPassword(ctx, tx, name)
		if err != nil {
			return nil, 0, err
		}
		if stored == v {
			continue
		}
		// A stored password this run does not hold is a secret this run does not hold: a
		// mistyped secret must not move the roles. A role with no password yet, or one
		// under the previous secret, moves.
		if stored != "" && (o.Secrets.Previous == nil || stored != secret.Verifier(o.Secrets.Previous, name)) {
			return nil, 0, fmt.Errorf("%w: %s", ErrUnknownPassword, name)
		}
		// The verifier's characters were checked above; ALTER ROLE takes no parameter.
		if _, err := tx.ExecContext(ctx, `ALTER ROLE `+quote(name)+` PASSWORD '`+v+`'`); err != nil {
			return nil, 0, fmt.Errorf("migrate: set the password of %s: %w", name, err)
		}
		if stored, err = storedPassword(ctx, tx, name); err != nil {
			return nil, 0, err
		}
		if stored != v {
			return nil, 0, fmt.Errorf("%w: %s", ErrVerifier, name)
		}
		changed = append(changed, name)
	}

	for _, t := range pending {
		qualified := quote(o.Schema) + "." + quote(t.table)
		for _, w := range t.writes {
			sets := make([]string, len(w.columns))
			args := make([]any, 0, len(w.columns)+1)
			for i, c := range w.columns {
				sets[i] = fmt.Sprintf("%s = $%d", quote(c), i+1)
				args = append(args, w.values[i])
			}
			args = append(args, w.ctid)
			r, err := tx.ExecContext(ctx,
				`UPDATE ONLY `+qualified+` SET `+strings.Join(sets, ", ")+fmt.Sprintf(` WHERE ctid = $%d::tid`, len(args)),
				args...)
			if err != nil {
				return nil, 0, fmt.Errorf("migrate: write %s: %w", t.table, err)
			}
			if n, err := r.RowsAffected(); err != nil || n != 1 {
				return nil, 0, fmt.Errorf("migrate: write %s: a re-seal wrote %d rows, not one", t.table, n)
			}
			resealed += len(w.columns)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, 0, fmt.Errorf("migrate: rotate: %w", err)
	}
	return changed, resealed, nil
}

// sealedColumns lists every column in the schema whose name ends in _sealed, by table.
// Only a bytea column of a plain table qualifies: a table that is not partitioned, not a
// partition and not part of an inheritance tree, so that ONLY and ctid name one row.
// Index, view and composite-type columns carry the same names and are not listed.
func sealedColumns(ctx context.Context, tx *sql.Tx, schemaName string) (map[string][]string, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT c.relname, a.attname,
		        c.relkind = 'r' AND NOT c.relispartition
		        AND NOT EXISTS (SELECT 1 FROM pg_inherits i WHERE i.inhrelid = c.oid OR i.inhparent = c.oid)
		        AND a.atttypid = 'bytea'::regtype
		 FROM pg_attribute a
		 JOIN pg_class c ON c.oid = a.attrelid
		 JOIN pg_namespace n ON n.oid = c.relnamespace
		 WHERE n.nspname = $1 AND a.attnum > 0 AND NOT a.attisdropped
		   AND right(a.attname, 7) = '_sealed'
		   AND c.relkind IN ('r', 'p', 'm', 'f')
		 ORDER BY c.relname, a.attnum`, schemaName)
	if err != nil {
		return nil, fmt.Errorf("migrate: list sealed columns: %w", err)
	}
	defer rows.Close()
	out := map[string][]string{}
	for rows.Next() {
		var c sealedColumn
		var qualifies bool
		if err := rows.Scan(&c.table, &c.column, &qualifies); err != nil {
			return nil, fmt.Errorf("migrate: list sealed columns: %w", err)
		}
		if !qualifies {
			return nil, fmt.Errorf("%w: %s.%s", ErrSealedColumn, c.table, c.column)
		}
		out[c.table] = append(out[c.table], c.column)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("migrate: list sealed columns: %w", err)
	}
	return out, nil
}

// tableOrder is the tables in name order.
func tableOrder(columns map[string][]string) []string {
	names := make([]string, 0, len(columns))
	for t := range columns {
		names = append(names, t)
	}
	sort.Strings(names)
	return names
}

func storedPassword(ctx context.Context, tx *sql.Tx, role string) (string, error) {
	var stored sql.NullString
	if err := tx.QueryRowContext(ctx, `SELECT rolpassword FROM pg_authid WHERE rolname = $1`, role).Scan(&stored); err != nil {
		return "", fmt.Errorf("migrate: read the password of %s: %w", role, err)
	}
	return stored.String, nil
}

// quote double-quotes an identifier.
func quote(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

// discard ends a connection's session rather than returning it to the pool.
func discard(conn *sql.Conn) {
	_ = conn.Raw(func(any) error { return driver.ErrBadConn })
	_ = conn.Close()
}
