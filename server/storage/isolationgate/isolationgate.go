// Package isolationgate is the isolation gate (FR-84). It makes a scratch database,
// migrates it with the real migrator, and holds the migrated catalogue to an exact grant
// matrix, to the four logs' protections and to the revision tables' (AD-10, AD-11, AD-13;
// CCR-21):
//
//   - every table, column, routine and schema privilege of the five serving roles and of
//     PUBLIC, with grant options, equals the matrix this package writes out on its own,
//     so that a wrong grant in the migrator turns the gate red rather than moving it;
//   - no ACL entry names a grantee outside the six roles and PUBLIC, a grantor other than
//     the owner, or a grant option held by anyone but the owner;
//   - the six roles hold no membership, no default privilege stands in the database, and
//     their attributes and settings are what the migrator sets;
//   - each log carries exactly its chain trigger and its two refusing triggers, each
//     enabled always, with no WHEN clause and no column list, calling the schema's own
//     function;
//   - a revision carries exactly its guard and its two refusing triggers, and each of the
//     four file tables its two, a sealed key its guard, held the same way, and no other table
//     carries a trigger;
//   - the schema holds exactly the eight functions of 0003, the guard of 0005, the one
//     question of 0007, the number and the guard of 0012, and the front door's question of
//     0013, with their signatures, owners, definer flags and settings;
//   - every text column of a log carries one bound of its column's class, and no log
//     column has a type that could hold text unbounded, so no log holds free text;
//   - no role the migration creates is privileged, or outside the shape the tests use.
//
// Before it reports, it plants a read path from the conversation role, an extra grant, a
// disabled TRUNCATE refusal, a free-text column, a disabled revision guard and an UPDATE
// of one more column of a revision, each in a transaction it rolls back.
// It then appends to each log, tries an UPDATE, a DELETE and a TRUNCATE on each and
// requires the refusal, and edits the chain once and requires the verifier to see it. It
// refuses to report when any of these does not turn out as it must.
//
// It reads the catalogue under a pinned search path, never information_schema, which
// hides what a role may not use. It asks has_*_privilege, never an ACL string, which
// differs between Postgres versions, except where it reads who granted what to whom.
// It names no member-linked table in any statement: those come from the schedule.
package isolationgate

import (
	"context"
	crand "crypto/rand"
	"database/sql"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	mrand "math/rand"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"mentor.example/server/storage/lifetime"
	"mentor.example/server/storage/migrate"
	"mentor.example/server/storage/roles"
	"mentor.example/server/storage/schedule"
	"mentor.example/server/storage/schema"
	"mentor.example/server/storage/secret"
)

// Kind is what a finding is.
type Kind string

const (
	Privilege        Kind = "privilege"         // a privilege or grant option held and not expected, or expected and not held
	Grantee          Kind = "grantee"           // an ACL entry to a role outside the six, from a grantor other than the owner, or grantable
	Membership       Kind = "membership"        // any membership one of the six holds, or any in one of them
	DefaultPrivilege Kind = "default_privilege" // any default privilege in the database
	RoleAttribute    Kind = "role_attribute"    // a role attribute other than the migrator sets
	RoleSetting      Kind = "role_setting"      // a role setting other than the migrator sets
	Trigger          Kind = "trigger"           // a trigger of a log or a revision table missing, extra, disabled or changed, or a trigger elsewhere
	Function         Kind = "function"          // a function missing, extra or changed
	FreeText         Kind = "free_text"         // a log text column without its one bound
	Role             Kind = "role"              // a role the migration created that it should not have (Run's)
)

// Finding is one way the catalogue and the expected state differ.
type Finding struct {
	Kind      Kind
	Role      string // the role, for a privilege, grantee, membership, attribute, setting or role finding
	Object    string // the table, column, routine, trigger or schema
	Privilege string // for a privilege finding: the privilege, with " WITH GRANT OPTION" for a grant option
	Detail    string
}

func (f Finding) String() string {
	parts := []string{string(f.Kind)}
	for _, p := range []string{f.Role, f.Object, f.Privilege, f.Detail} {
		if p != "" {
			parts = append(parts, p)
		}
	}
	return strings.Join(parts, " ")
}

// Grant is one privilege a grantee holds on one object. Kind is "table", "column" (a
// privilege on one column of a table whose table privilege is not held; Object is then
// "table.column"), "routine" or "schema".
type Grant struct {
	Grantee, Kind, Object, Privilege string
}

// Attributes are a role's attributes.
type Attributes struct {
	Super, CreateRole, CreateDB, Replication, BypassRLS, Inherit, Login bool
}

// Matrix is what the gate expects.
type Matrix struct {
	Schema, Owner string
	Serving       []string // the five serving roles' names
	Privileges    map[Grant]bool
	Attributes    map[string]Attributes // the six roles'
	Settings      map[string][]string   // the six roles' settings, "<database> <setting>", sorted
}

// EveryRole keys the settings made for every role: ALTER DATABASE … SET and ALTER ROLE
// ALL … SET.
const EveryRole = "*"

// ACLEntry is one entry of an object's ACL.
type ACLEntry struct {
	Object, Grantor, Grantee, Privilege string
	Grantable                           bool
}

// TriggerRow is one trigger on a table in the schema.
type TriggerRow struct {
	Table, Name, Function, Enabled string
	Type                           int
	Args                           []string
	OwnFunction                    bool   // its function is in the schema, not a namesake elsewhere
	When                           bool   // it carries a WHEN clause
	Columns                        string // its UPDATE OF column numbers; "" for none
}

// FunctionRow is one routine in the schema.
type FunctionRow struct {
	Name, Arguments, Result, Kind, Owner string
	Definer                              bool
	Config                               []string
}

// Check is one CHECK constraint on one log column alone.
type Check struct {
	Definition string
	Validated  bool
}

// LogColumn is one text column of a log and its CHECKs.
type LogColumn struct {
	Table, Column, Type string // Type as format_type renders it under pg_catalog
	Checks              []Check
}

// Catalogue is what the gate reads from one database.
type Catalogue struct {
	Privileges  map[Grant]bool
	ACL         []ACLEntry
	Memberships []string
	Attributes  map[string]Attributes
	Settings    map[string][]string
	Defaults    []string
	Triggers    []TriggerRow
	Functions   []FunctionRow
	LogColumns  []LogColumn
}

// The five serving roles and PUBLIC, the grantees whose privileges are read.
func grantees(m roleNames) []string {
	return append(append([]string(nil), m.serving...), "public")
}

type roleNames struct {
	owner   string
	serving []string
	byKind  map[roles.Kind]string
}

func names(prefix string) roleNames {
	n := roleNames{owner: roles.Name(prefix, roles.Owner), byKind: map[roles.Kind]string{}}
	for _, k := range roles.Serving() {
		n.serving = append(n.serving, roles.Name(prefix, k))
		n.byKind[k] = roles.Name(prefix, k)
	}
	return n
}

// logsOf is the schedule's append-only logs, in schedule order.
func logsOf(sched schedule.Schedule) []string {
	var out []string
	for _, t := range sched.Tables {
		if sched.ClassOf(t.Name) == schedule.Pseudonymous {
			out = append(out, t.Name)
		}
	}
	return out
}

// Expected is the grant matrix and the roles' state, written out here independently of
// the migrator's grants table (Ruling 2 B; decisions 9 and 15). Each story that first
// writes a scheduled table adds its role's grants to both, in one change.
func Expected(prefix, schemaName string, sched schedule.Schedule) Matrix {
	n := names(prefix)
	m := Matrix{
		Schema:     schemaName,
		Owner:      n.owner,
		Serving:    n.serving,
		Privileges: map[Grant]bool{},
		Attributes: map[string]Attributes{n.owner: {}},
		Settings:   map[string][]string{n.owner: nil},
	}
	add := func(k roles.Kind, kind, object, privilege string) {
		m.Privileges[Grant{n.byKind[k], kind, object, privilege}] = true
	}
	for _, k := range roles.Serving() {
		add(k, "schema", schemaName, "USAGE")
		m.Attributes[n.byKind[k]] = Attributes{Login: true}
		m.Settings[n.byKind[k]] = []string{"this search_path=" + schemaName}
	}
	// dw:195: the two grants AD-10 does not list are the schema USAGE above and this.
	add(roles.Console, "table", "schema_applied", "SELECT")
	// The checked write path (Story 3.2) reads and adds revisions and their files. Publishing
	// (Story 3.4) moves a revision's status and the commit it was published as, and no other
	// column, and asks whether a revision was served.
	add(roles.Console, "table", "revision", "SELECT")
	add(roles.Console, "table", "revision", "INSERT")
	add(roles.Console, "column", "revision.status", "UPDATE")
	add(roles.Console, "column", "revision.commit_sha", "UPDATE")
	add(roles.Console, "routine", "revision_was_served", "EXECUTE")
	add(roles.Console, "table", "content_file", "SELECT")
	add(roles.Console, "table", "content_file", "INSERT")
	// So does the profile (Story 3.5), in the snapshot's second file table.
	add(roles.Console, "table", "configuration_file", "SELECT")
	add(roles.Console, "table", "configuration_file", "INSERT")
	// And the operator's crisis additions and closures (Story 3.8) and the processor terms
	// records (Story 4.1), in the third and the fourth.
	add(roles.Console, "table", "overlay_file", "SELECT")
	add(roles.Console, "table", "overlay_file", "INSERT")
	add(roles.Console, "table", "processor_terms_file", "SELECT")
	add(roles.Console, "table", "processor_terms_file", "INSERT")
	add(roles.Conversation, "routine", "append_event_log", "EXECUTE")
	add(roles.Conversation, "routine", "append_safety_log", "EXECUTE")
	add(roles.Conversation, "routine", "append_suppression_log", "EXECUTE")
	add(roles.Console, "routine", "append_event_log", "EXECUTE")
	add(roles.Identity, "routine", "append_consent_record", "EXECUTE")
	// The front door (Story 4.5) writes the member's first events, asks which it holds, and
	// writes the key a consent record is found by. It reads neither log and no key.
	add(roles.Identity, "routine", "append_event_log", "EXECUTE")
	add(roles.Identity, "routine", "front_door_events", "EXECUTE")
	add(roles.Identity, "table", "consent_key", "INSERT")
	add(roles.Identity, "table", "operator_user", "SELECT")
	add(roles.Identity, "table", "operator_user", "INSERT")
	add(roles.Identity, "table", "operator_credential", "SELECT")
	add(roles.Identity, "table", "operator_credential", "INSERT")
	// Sign-in with an emailed code (Story 4.2) finds and makes the member row, and makes and
	// reads the key that signs the sign-in token.
	add(roles.Identity, "table", "member", "SELECT")
	add(roles.Identity, "table", "member", "INSERT")
	// A passkey (Story 4.3) is stored when it is added and read when it signs in.
	add(roles.Identity, "table", "member_credential", "SELECT")
	add(roles.Identity, "table", "member_credential", "INSERT")
	add(roles.Identity, "table", "sealed_key", "SELECT")
	add(roles.Identity, "table", "sealed_key", "INSERT")
	add(roles.Identity, "column", "sealed_key.retired_at", "UPDATE")
	add(roles.Identity, "column", "sealed_key.retirement_seq", "UPDATE")
	add(roles.Identity, "routine", "next_revocation_seq", "EXECUTE")
	add(roles.Identity, "table", "host_link", "SELECT")
	add(roles.Identity, "table", "host_link", "INSERT")
	for _, t := range sched.MemberLinkedTables() {
		add(roles.Export, "table", t, "SELECT")
		add(roles.Deletion, "table", t, "DELETE")
	}
	for _, t := range logsOf(sched) {
		add(roles.Export, "table", t, "SELECT")
	}
	return m
}

type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Read reads the catalogue inside the caller's transaction: its search path is pinned to
// pg_catalog for that transaction only.
func Read(ctx context.Context, tx *sql.Tx, schemaName, prefix string, sched schedule.Schedule) (Catalogue, error) {
	fail := func(what string, err error) (Catalogue, error) {
		return Catalogue{}, fmt.Errorf("isolationgate: read %s: %w", what, err)
	}
	if _, err := tx.ExecContext(ctx, `SELECT set_config('search_path', 'pg_catalog', true)`); err != nil {
		return fail("search path", err)
	}
	n := names(prefix)
	c := Catalogue{Privileges: map[Grant]bool{}, Attributes: map[string]Attributes{}, Settings: map[string][]string{}}
	var ns int64
	if err := tx.QueryRowContext(ctx, `SELECT oid FROM pg_namespace WHERE nspname = $1`, schemaName).Scan(&ns); err != nil {
		return fail("schema", err)
	}

	// Privileges, asked of has_*_privilege.
	var version int
	if err := tx.QueryRowContext(ctx, `SELECT current_setting('server_version_num')::int`).Scan(&version); err != nil {
		return fail("server version", err)
	}
	tablePrivs := []string{"SELECT", "INSERT", "UPDATE", "DELETE", "TRUNCATE", "REFERENCES", "TRIGGER"}
	if version >= 170000 {
		tablePrivs = append(tablePrivs, "MAINTAIN")
	}
	withOption := func(ps []string) []string {
		out := append([]string(nil), ps...)
		for _, p := range ps {
			out = append(out, p+" WITH GRANT OPTION")
		}
		return out
	}
	who := grantees(n)
	for _, q := range []struct {
		what, kind, query string
		privs             []string
	}{
		{"table privileges", "table",
			`SELECT g, c.relname, p FROM unnest($1::text[]) g, unnest($2::text[]) p, pg_class c
			 WHERE c.relnamespace = $3 AND has_table_privilege(g, c.oid, p)`, withOption(tablePrivs)},
		{"column privileges", "column",
			`SELECT g, c.relname || '.' || a.attname, p
			 FROM unnest($1::text[]) g, unnest($2::text[]) p, pg_class c JOIN pg_attribute a ON a.attrelid = c.oid
			 WHERE c.relnamespace = $3 AND c.relkind IN ('r', 'p', 'v', 'm', 'f') AND a.attnum > 0 AND NOT a.attisdropped
			   AND NOT has_table_privilege(g, c.oid, p) AND has_column_privilege(g, c.oid, a.attnum, p)`,
			withOption([]string{"SELECT", "INSERT", "UPDATE", "REFERENCES"})},
		{"routine privileges", "routine",
			`SELECT g, r.proname, p FROM unnest($1::text[]) g, unnest($2::text[]) p, pg_proc r
			 WHERE r.pronamespace = $3 AND has_function_privilege(g, r.oid, p)`, withOption([]string{"EXECUTE"})},
		{"schema privileges", "schema",
			`SELECT g, n.nspname, p FROM unnest($1::text[]) g, unnest($2::text[]) p, pg_namespace n
			 WHERE n.oid = $3 AND has_schema_privilege(g, n.oid, p)`, withOption([]string{"USAGE", "CREATE"})},
	} {
		rows, err := tx.QueryContext(ctx, q.query, who, q.privs, ns)
		if err != nil {
			return fail(q.what, err)
		}
		for rows.Next() {
			g := Grant{Kind: q.kind}
			if err := rows.Scan(&g.Grantee, &g.Object, &g.Privilege); err != nil {
				rows.Close()
				return fail(q.what, err)
			}
			c.Privileges[g] = true
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return fail(q.what, err)
		}
	}

	// Who granted what to whom: every ACL entry of every relation, column, routine and
	// the schema itself.
	rows, err := tx.QueryContext(ctx,
		`SELECT object, coalesce(gr.rolname, a.grantor::text), CASE WHEN a.grantee = 0 THEN 'public' ELSE coalesce(ge.rolname, a.grantee::text) END,
		        a.privilege_type, a.is_grantable
		 FROM (
		   SELECT c.relname AS object, (aclexplode(c.relacl)).* FROM pg_class c WHERE c.relnamespace = $1
		   UNION ALL
		   SELECT c.relname || '.' || t.attname, (aclexplode(t.attacl)).* FROM pg_attribute t JOIN pg_class c ON c.oid = t.attrelid
		    WHERE c.relnamespace = $1 AND t.attnum > 0 AND NOT t.attisdropped
		   UNION ALL
		   SELECT r.proname, (aclexplode(r.proacl)).* FROM pg_proc r WHERE r.pronamespace = $1
		   UNION ALL
		   SELECT n.nspname, (aclexplode(n.nspacl)).* FROM pg_namespace n WHERE n.oid = $1
		 ) a
		 LEFT JOIN pg_roles gr ON gr.oid = a.grantor
		 LEFT JOIN pg_roles ge ON ge.oid = a.grantee
		 ORDER BY 1, 3, 4`, ns)
	if err != nil {
		return fail("ACLs", err)
	}
	for rows.Next() {
		var e ACLEntry
		if err := rows.Scan(&e.Object, &e.Grantor, &e.Grantee, &e.Privilege, &e.Grantable); err != nil {
			rows.Close()
			return fail("ACLs", err)
		}
		c.ACL = append(c.ACL, e)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fail("ACLs", err)
	}

	six := append([]string{n.owner}, n.serving...)
	if c.Memberships, err = strs(ctx, tx,
		`SELECT m.rolname || ' is a member of ' || r.rolname FROM pg_auth_members a
		 JOIN pg_roles r ON r.oid = a.roleid JOIN pg_roles m ON m.oid = a.member
		 WHERE r.rolname = ANY($1) OR m.rolname = ANY($1) ORDER BY 1`, six); err != nil {
		return fail("memberships", err)
	}

	rows, err = tx.QueryContext(ctx,
		`SELECT rolname, rolsuper, rolcreaterole, rolcreatedb, rolreplication, rolbypassrls, rolinherit, rolcanlogin
		 FROM pg_roles WHERE rolname = ANY($1)`, six)
	if err != nil {
		return fail("role attributes", err)
	}
	for rows.Next() {
		var name string
		var a Attributes
		if err := rows.Scan(&name, &a.Super, &a.CreateRole, &a.CreateDB, &a.Replication, &a.BypassRLS, &a.Inherit, &a.Login); err != nil {
			rows.Close()
			return fail("role attributes", err)
		}
		c.Attributes[name] = a
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fail("role attributes", err)
	}

	// A text[] does not scan into a Go slice through database/sql, so it is unnested.
	rows, err = tx.QueryContext(ctx,
		`SELECT r.rolname,
		        CASE WHEN s.setdatabase = 0 THEN '*' WHEN d.datname = current_database() THEN 'this' ELSE coalesce(d.datname, '?') END
		        || ' ' || cfg
		 FROM pg_db_role_setting s
		 JOIN pg_roles r ON r.oid = s.setrole
		 LEFT JOIN pg_database d ON d.oid = s.setdatabase
		 CROSS JOIN LATERAL unnest(s.setconfig) cfg
		 WHERE r.rolname = ANY($1) ORDER BY 1, 2`, six)
	if err != nil {
		return fail("role settings", err)
	}
	for rows.Next() {
		var name, setting string
		if err := rows.Scan(&name, &setting); err != nil {
			rows.Close()
			return fail("role settings", err)
		}
		c.Settings[name] = append(c.Settings[name], setting)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fail("role settings", err)
	}

	// A setting made for every role, in this database or in all, reaches the six too.
	everyRole, err := strs(ctx, tx,
		`SELECT CASE WHEN s.setdatabase = 0 THEN '*' ELSE 'this' END || ' ' || cfg
		 FROM pg_db_role_setting s CROSS JOIN LATERAL unnest(s.setconfig) cfg
		 WHERE s.setrole = 0 AND s.setdatabase IN (0, (SELECT oid FROM pg_database WHERE datname = current_database()))
		 ORDER BY 1`)
	if err != nil {
		return fail("settings for every role", err)
	}
	if len(everyRole) > 0 {
		c.Settings[EveryRole] = everyRole
	}

	// The database is the gate's own scratch database, so any default privilege came from
	// the chain.
	if c.Defaults, err = strs(ctx, tx,
		`SELECT pg_get_userbyid(defaclrole) || ' ' || coalesce(defaclnamespace::regnamespace::text, '*') || ' ' || defaclobjtype::text
		 FROM pg_default_acl ORDER BY 1`); err != nil {
		return fail("default privileges", err)
	}

	// tgfoid::regproc renders schema-qualified under the pinned path, so the function's
	// name is joined from pg_proc.
	rows, err = tx.QueryContext(ctx,
		`SELECT c.relname, t.tgname, f.proname, t.tgenabled::text, t.tgtype::int, t.tgnargs::int, t.tgargs,
		        f.pronamespace = c.relnamespace, t.tgqual IS NOT NULL, t.tgattr::text
		 FROM pg_trigger t JOIN pg_class c ON c.oid = t.tgrelid JOIN pg_proc f ON f.oid = t.tgfoid
		 WHERE c.relnamespace = $1 AND NOT t.tgisinternal ORDER BY 1, 2`, ns)
	if err != nil {
		return fail("triggers", err)
	}
	for rows.Next() {
		var tr TriggerRow
		var nargs int
		var args []byte
		if err := rows.Scan(&tr.Table, &tr.Name, &tr.Function, &tr.Enabled, &tr.Type, &nargs, &args,
			&tr.OwnFunction, &tr.When, &tr.Columns); err != nil {
			rows.Close()
			return fail("triggers", err)
		}
		parts := strings.Split(string(args), "\x00")
		if nargs > len(parts) {
			nargs = len(parts)
		}
		tr.Args = parts[:nargs]
		c.Triggers = append(c.Triggers, tr)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fail("triggers", err)
	}

	rows, err = tx.QueryContext(ctx,
		`SELECT p.oid, p.proname, pg_get_function_arguments(p.oid), coalesce(pg_get_function_result(p.oid), ''),
		        p.prokind::text, pg_get_userbyid(p.proowner), p.prosecdef
		 FROM pg_proc p WHERE p.pronamespace = $1 ORDER BY 2, 1`, ns)
	if err != nil {
		return fail("functions", err)
	}
	var oids []int64
	for rows.Next() {
		var oid int64
		var f FunctionRow
		if err := rows.Scan(&oid, &f.Name, &f.Arguments, &f.Result, &f.Kind, &f.Owner, &f.Definer); err != nil {
			rows.Close()
			return fail("functions", err)
		}
		oids = append(oids, oid)
		c.Functions = append(c.Functions, f)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fail("functions", err)
	}
	for i, oid := range oids {
		cfg, err := strs(ctx, tx, `SELECT cfg FROM pg_proc p CROSS JOIN LATERAL unnest(p.proconfig) cfg WHERE p.oid = $1 ORDER BY 1`, oid)
		if err != nil {
			return fail("function settings", err)
		}
		c.Functions[i].Config = cfg
	}

	// Each column of each log, its type, and the CHECKs on that column alone. contype 'c'
	// keeps Postgres 18's NOT NULL constraints out.
	rows, err = tx.QueryContext(ctx,
		`SELECT c.relname, a.attname, format_type(a.atttypid, a.atttypmod), k.oid IS NOT NULL, coalesce(pg_get_constraintdef(k.oid), ''), coalesce(k.convalidated, false)
		 FROM pg_class c
		 JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum > 0 AND NOT a.attisdropped
		 LEFT JOIN pg_constraint k ON k.conrelid = c.oid AND k.contype = 'c' AND k.conkey = ARRAY[a.attnum]
		 WHERE c.relnamespace = $1 AND c.relname = ANY($2)
		 ORDER BY 1, a.attnum, 4`, ns, logsOf(sched))
	if err != nil {
		return fail("log columns", err)
	}
	for rows.Next() {
		var table, column, typ, def string
		var present, validated bool
		if err := rows.Scan(&table, &column, &typ, &present, &def, &validated); err != nil {
			rows.Close()
			return fail("log columns", err)
		}
		if l := len(c.LogColumns); l == 0 || c.LogColumns[l-1].Table != table || c.LogColumns[l-1].Column != column {
			c.LogColumns = append(c.LogColumns, LogColumn{Table: table, Column: column, Type: typ})
		}
		if present {
			last := &c.LogColumns[len(c.LogColumns)-1]
			last.Checks = append(last.Checks, Check{Definition: def, Validated: validated})
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fail("log columns", err)
	}
	return c, nil
}

func strs(ctx context.Context, q queryer, query string, args ...any) ([]string, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// The classes of a log's text columns (Ruling 1 A), and the bound each class allows.
type columnClass int

const (
	hashColumn columnClass = iota + 1
	identifierColumn
	tokenColumn
)

// columnClasses is every log text column 0002 makes. A story that adds a log column adds
// its class here.
var columnClasses = map[string]columnClass{
	"prev_hash": hashColumn, "chain_hash": hashColumn, "prompt_hash": hashColumn, "pack_hash": hashColumn,
	"pseudonym": identifierColumn, "session_id": identifierColumn, "consent_pseudonym": identifierColumn,
	"event_type": tokenColumn, "modality": tokenColumn, "version": tokenColumn, "classifier_route": tokenColumn,
	"statement_id": tokenColumn, "served_country": tokenColumn, "served_region": tokenColumn,
	"filter_rule_id": tokenColumn, "consent_kind": tokenColumn,
}

// closedTypes are the types of a log column that cannot hold text. A text column carries a
// bound; a column of any other type is a finding.
var closedTypes = map[string]bool{"bigint": true, "timestamp with time zone": true, "boolean": true, "date": true}

// The patterns, as 0003 writes them.
const (
	hashPattern       = `^[0-9a-f]{64}$`
	identifierPattern = `^[a-z2-7]{26}$`
	tokenPattern      = `^[A-Za-z0-9][A-Za-z0-9_.:-]{0,63}$`
)

var (
	token = regexp.MustCompile(tokenPattern)
	// A closed list of string literals, as IN (...) and = ANY (ARRAY[...]) both render.
	closedList  = regexp.MustCompile(`^CHECK \(\(([a-z_][a-z0-9_]*) = ANY \(ARRAY\[('[^']*'::text(?:, '[^']*'::text)+)\]\)\)\)$`)
	listLiteral = regexp.MustCompile(`'([^']*)'::text`)
)

func patternBound(column, pattern string) string {
	return "CHECK ((" + column + " ~ '" + pattern + "'::text))"
}

// boundAllowed reports whether def is a bound the column's class allows.
func boundAllowed(column, def string) bool {
	switch columnClasses[column] {
	case hashColumn:
		return def == patternBound(column, hashPattern)
	case identifierColumn:
		return def == patternBound(column, identifierPattern)
	case tokenColumn:
		if def == patternBound(column, tokenPattern) {
			return true
		}
		// A first writer's closed list of at least two values, each itself a token.
		m := closedList.FindStringSubmatch(def)
		if m == nil || m[1] != column {
			return false
		}
		for _, lit := range listLiteral.FindAllStringSubmatch(m[2], -1) {
			if !token.MatchString(lit[1]) {
				return false
			}
		}
		return true
	}
	return false
}

// expectedTrigger is one trigger a table carries: a log's, a revision's or a file table's.
type expectedTrigger struct {
	name, function string
	typ            int
	keyed          bool // its one argument is the log's lock key
}

var logTriggers = []expectedTrigger{
	{"chain", "log_chain", 7, true},               // BEFORE INSERT FOR EACH ROW
	{"refuse_row", "log_refuse", 27, false},       // BEFORE UPDATE OR DELETE FOR EACH ROW
	{"refuse_statement", "log_refuse", 58, false}, // BEFORE UPDATE OR DELETE OR TRUNCATE FOR EACH STATEMENT
}

// tableTriggers are the triggers of each table that is not a log and carries any: a
// revision's rows change by status alone, a file of one never, and a key's retirement only
// forward.
var tableTriggers = map[string][]expectedTrigger{
	"revision": {
		{"guard", "revision_guard", 23, false},        // BEFORE INSERT OR UPDATE FOR EACH ROW
		{"refuse_row", "log_refuse", 11, false},       // BEFORE DELETE FOR EACH ROW
		{"refuse_statement", "log_refuse", 34, false}, // BEFORE TRUNCATE FOR EACH STATEMENT
	},
	"content_file":         fileTriggers,
	"configuration_file":   fileTriggers,
	"processor_terms_file": fileTriggers,
	"overlay_file":         fileTriggers,
	"sealed_key": {
		{"guard", "sealed_key_guard", 19, false}, // BEFORE UPDATE FOR EACH ROW
	},
}

var fileTriggers = []expectedTrigger{
	{"refuse_row", "log_refuse", 27, false},
	{"refuse_statement", "log_refuse", 58, false},
}

// expectedFunction is one function the chain makes: 0003's eight, 0005's guard, 0007's
// question, 0012's number and guard, and 0013's question.
type expectedFunction struct {
	arguments, result string
	definer, utc      bool
	bounded           bool // it bounds its lock wait
}

// lockTimeout is the bound the chain trigger and the revocation number put on their wait for
// a lock, as proconfig holds it.
const lockTimeout = "lock_timeout=5s"

var functions = map[string]expectedFunction{
	"log_row_hash": {"p_table text, p_row jsonb", "text", false, false, false},
	"log_chain":    {"", "trigger", true, true, true},
	"log_refuse":   {"", "trigger", false, false, false},
	// The guard is no definer and sets nothing, as log_refuse is and does.
	"revision_guard":      {"", "trigger", false, false, false},
	"sealed_key_guard":    {"", "trigger", false, false, false},
	"next_revocation_seq": {"", "bigint", true, false, true},
	"revision_was_served": {"p_revision_id text, p_prompt_hash text", "boolean", true, false, false},
	"front_door_events":   {"p_pseudonym text", "TABLE(event_type text, version text)", true, false, false},
	"append_event_log": {"p_pseudonym text, p_session_id text, p_event_type text, p_modality text, p_version text, p_prompt_hash text, p_pack_hash text",
		"void", true, false, false},
	"append_safety_log": {"p_pseudonym text, p_event_type text, p_classifier_route text, p_statement_id text, p_served_country text, p_served_region text",
		"void", true, false, false},
	"append_suppression_log": {"p_pseudonym text, p_filter_rule_id text", "void", true, false, false},
	"append_consent_record":  {"p_consent_pseudonym text, p_consent_kind text, p_version text", "void", true, false, false},
	"verify_chain": {"p_table text, OUT ok boolean, OUT rows_checked bigint, OUT first_bad_seq bigint",
		"record", true, true, false},
}

// Compare reports every way the catalogue differs from the matrix, the logs' protections
// and the revision tables'. It is pure.
func Compare(cat Catalogue, want Matrix) []Finding {
	var out []Finding
	add := func(k Kind, role, object, privilege, detail string) {
		out = append(out, Finding{Kind: k, Role: role, Object: object, Privilege: privilege, Detail: detail})
	}

	// Privileges, both ways.
	for _, g := range sortedGrants(cat.Privileges) {
		if !want.Privileges[g] {
			add(Privilege, g.Grantee, g.Kind+" "+g.Object, g.Privilege, "held, not expected")
		}
	}
	for _, g := range sortedGrants(want.Privileges) {
		if !cat.Privileges[g] {
			add(Privilege, g.Grantee, g.Kind+" "+g.Object, g.Privilege, "expected, not held")
		}
	}

	// ACL entries.
	known := map[string]bool{want.Owner: true, "public": true}
	for _, r := range want.Serving {
		known[r] = true
	}
	for _, e := range cat.ACL {
		switch {
		case !known[e.Grantee]:
			add(Grantee, e.Grantee, e.Object, e.Privilege, "granted to a role outside the six, by "+e.Grantor)
		case e.Grantor != want.Owner:
			add(Grantee, e.Grantee, e.Object, e.Privilege, "granted by "+e.Grantor+", not the owner")
		case e.Grantable && e.Grantee != want.Owner:
			add(Grantee, e.Grantee, e.Object, e.Privilege, "grantable, granted by "+e.Grantor)
		}
	}

	for _, m := range cat.Memberships {
		add(Membership, "", "", "", m)
	}
	for _, d := range cat.Defaults {
		add(DefaultPrivilege, "", "", "", d)
	}

	// Role attributes and settings.
	for _, r := range sortedKeys(want.Attributes) {
		got, ok := cat.Attributes[r]
		if !ok {
			add(RoleAttribute, r, "", "", "the role does not exist")
			continue
		}
		if got != want.Attributes[r] {
			add(RoleAttribute, r, "", "", fmt.Sprintf("%+v, want %+v", got, want.Attributes[r]))
		}
	}
	for _, r := range sortedKeys(want.Settings) {
		got, exp := setOf(cat.Settings[r]), setOf(want.Settings[r])
		for _, s := range sortedKeys(got) {
			if !exp[s] {
				add(RoleSetting, r, "", "", "held, not expected: "+s)
			}
		}
		for _, s := range sortedKeys(exp) {
			if !got[s] {
				add(RoleSetting, r, "", "", "expected, not held: "+s)
			}
		}
	}

	for _, s := range cat.Settings[EveryRole] {
		add(RoleSetting, EveryRole, "", "", "set for every role: "+s)
	}

	// Triggers: exactly the three on each log, exactly a revision table's own, each enabled
	// always, and none elsewhere.
	carried := map[string][]expectedTrigger{}
	for table, own := range tableTriggers {
		carried[table] = own
	}
	for log := range lifetime.ChainKeys {
		carried[log] = logTriggers
	}
	seen := map[string]bool{}
	for _, tr := range cat.Triggers {
		object := tr.Table + "." + tr.Name
		own, ok := carried[tr.Table]
		if !ok {
			add(Trigger, "", object, "", "a trigger on a table that is not a log")
			continue
		}
		var exp *expectedTrigger
		for i := range own {
			if own[i].name == tr.Name {
				exp = &own[i]
			}
		}
		if exp == nil {
			add(Trigger, "", object, "", "not one of the table's own triggers")
			continue
		}
		seen[object] = true
		var args []string
		if exp.keyed {
			args = []string{strconv.FormatInt(lifetime.ChainKeys[tr.Table], 10)}
		}
		switch {
		case tr.Type != exp.typ:
			add(Trigger, "", object, "", fmt.Sprintf("tgtype %d, want %d", tr.Type, exp.typ))
		case tr.Enabled != "A":
			add(Trigger, "", object, "", fmt.Sprintf("enabled %q, want always (A)", tr.Enabled))
		case tr.Function != exp.function:
			add(Trigger, "", object, "", "calls "+tr.Function+", want "+exp.function)
		case !tr.OwnFunction:
			add(Trigger, "", object, "", "calls a function outside the schema")
		case tr.When:
			add(Trigger, "", object, "", "carries a WHEN clause")
		case tr.Columns != "":
			add(Trigger, "", object, "", "fires for an UPDATE of some columns only")
		case strings.Join(tr.Args, ",") != strings.Join(args, ","):
			add(Trigger, "", object, "", fmt.Sprintf("arguments %q, want %q", tr.Args, args))
		}
	}
	for _, table := range sortedKeys(carried) {
		for _, exp := range carried[table] {
			if !seen[table+"."+exp.name] {
				add(Trigger, "", table+"."+exp.name, "", "missing")
			}
		}
	}

	// Functions: exactly the chain's.
	defined := map[string]int{}
	for _, f := range cat.Functions {
		defined[f.Name]++
		exp, ok := functions[f.Name]
		if !ok {
			add(Function, "", f.Name, "", "not one of the chain's functions")
			continue
		}
		var cfg []string
		if exp.definer {
			cfg = append(cfg, "search_path="+want.Schema+", pg_temp")
		}
		if exp.utc {
			cfg = append(cfg, "TimeZone=UTC")
		}
		if exp.bounded {
			cfg = append(cfg, lockTimeout)
		}
		sort.Strings(cfg)
		switch {
		case f.Kind != "f":
			add(Function, "", f.Name, "", "prokind "+f.Kind+", want f")
		case f.Arguments != exp.arguments:
			add(Function, "", f.Name, "", fmt.Sprintf("arguments %q, want %q", f.Arguments, exp.arguments))
		case f.Result != exp.result:
			add(Function, "", f.Name, "", fmt.Sprintf("result %q, want %q", f.Result, exp.result))
		case f.Owner != want.Owner:
			add(Function, "", f.Name, "", "owned by "+f.Owner)
		case f.Definer != exp.definer:
			add(Function, "", f.Name, "", fmt.Sprintf("SECURITY DEFINER %v, want %v", f.Definer, exp.definer))
		case strings.Join(sortedCopy(f.Config), ";") != strings.Join(cfg, ";"):
			add(Function, "", f.Name, "", fmt.Sprintf("settings %q, want %q", f.Config, cfg))
		}
	}
	for _, name := range sortedKeys(functions) {
		switch defined[name] {
		case 0:
			add(Function, "", name, "", "missing")
		case 1:
		default:
			add(Function, "", name, "", fmt.Sprintf("defined %d times", defined[name]))
		}
	}

	// Bounds: every log text column carries exactly one validated bound of its class, and
	// no log column has another type that could hold text.
	for _, lc := range cat.LogColumns {
		object := lc.Table + "." + lc.Column
		switch {
		case closedTypes[lc.Type]:
		case lc.Type != "text":
			add(FreeText, "", object, "", "a log column of type "+lc.Type+", which no bound holds")
		case columnClasses[lc.Column] == 0:
			add(FreeText, "", object, "", "a log text column of no known class")
		case len(lc.Checks) != 1:
			add(FreeText, "", object, "", fmt.Sprintf("%d CHECKs on the column alone, want one bound", len(lc.Checks)))
		case !lc.Checks[0].Validated:
			add(FreeText, "", object, "", "its bound is not validated")
		case !boundAllowed(lc.Column, lc.Checks[0].Definition):
			add(FreeText, "", object, "", "its CHECK is not a bound of its class: "+lc.Checks[0].Definition)
		}
	}
	return out
}

func sortedGrants(m map[Grant]bool) []Grant {
	out := make([]Grant, 0, len(m))
	for g := range m {
		out = append(out, g)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		return a.Grantee+"\x00"+a.Kind+"\x00"+a.Object+"\x00"+a.Privilege < b.Grantee+"\x00"+b.Kind+"\x00"+b.Object+"\x00"+b.Privilege
	})
	return out
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func sortedCopy(list []string) []string {
	out := append([]string(nil), list...)
	sort.Strings(out)
	return out
}

func setOf(list []string) map[string]bool {
	out := map[string]bool{}
	for _, s := range list {
		out[s] = true
	}
	return out
}

// Options are what a run needs.
type Options struct {
	SuperuserURL string // a postgres:// URL to a database on the cluster
	Schedule     []byte
	Log          io.Writer
}

// Result is what a run found.
type Result struct {
	Database, Prefix string // the scratch database and role prefix this run made
	Findings         []Finding
}

var (
	ErrURL         = errors.New("isolationgate: DATABASE_URL is not a postgres:// URL")
	ErrUnreachable = errors.New("isolationgate: the database cannot be reached")
	ErrSetup       = errors.New("isolationgate: the scratch database could not be made or migrated")
	ErrSelfTest    = errors.New("isolationgate: a planted difference did not turn the gate red")
)

// roleRow is one role as pg_roles holds it.
type roleRow struct {
	oid                           int64
	name                          string
	super, replication, bypassRLS bool
}

// readRoles reads every role in the cluster.
func readRoles(ctx context.Context, q queryer) ([]roleRow, error) {
	rows, err := q.QueryContext(ctx, `SELECT oid::bigint, rolname, rolsuper, rolreplication, rolbypassrls FROM pg_catalog.pg_roles`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []roleRow
	for rows.Next() {
		var r roleRow
		if err := rows.Scan(&r.oid, &r.name, &r.super, &r.replication, &r.bypassRLS); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// The seams a test reaches the run through. Each is swapped only by a test that does not
// run in parallel, and restored when it ends.
var (
	onScratch  = func(database, prefix string) {}
	migrateRun = migrate.Run
	compare    = Compare
	rolesAfter = func(ctx context.Context, conn *sql.Conn) ([]roleRow, error) { return readRoles(ctx, conn) }
)

// testRole is the shape of a role a test makes: go test ./... runs other packages' tests,
// which make roles, while a gate runs.
var testRole = regexp.MustCompile(`^[tgi][0-9]+_[0-9]+_`)

// migrateWords names the migrator's sentinels by the words its command logs.
var migrateWords = []struct {
	err  error
	word string
}{
	{migrate.ErrUnreachable, "database_unreachable"},
	{migrate.ErrNotSuperuser, "not_superuser"},
	{migrate.ErrLockHeld, "lock_held"},
	{migrate.ErrName, "bad_name"},
	{migrate.ErrSecret, "bad_secret"},
	{migrate.ErrSealedColumn, "sealed_column"},
	{migrate.ErrSealedValue, "sealed_value"},
	{migrate.ErrUnknownSeal, "unknown_seal"},
	{migrate.ErrUnknownPassword, "unknown_password"},
	{migrate.ErrVerifier, "verifier_mismatch"},
	{migrate.ErrForeignObject, "foreign_object"},
	{migrate.ErrSchedule, "bad_schedule"},
	{schema.ErrChanged, "changed_migration"},
	{schema.ErrOutOfOrder, "out_of_order"},
}

// setupError is ErrSetup naming a word, never the driver's text.
type setupError struct {
	word     string
	sentinel error
}

func (e *setupError) Error() string { return ErrSetup.Error() + ": " + e.word }
func (e *setupError) Unwrap() []error {
	if e.sentinel == nil {
		return []error{ErrSetup}
	}
	return []error{ErrSetup, e.sentinel}
}

func migrateFailure(err error) error {
	for _, m := range migrateWords {
		if errors.Is(err, m.err) {
			return &setupError{word: m.word, sentinel: m.err}
		}
	}
	return &setupError{word: "failed"}
}

// Run makes a scratch database, migrates it, runs the self-test, reads and compares it,
// and removes the database and its roles on every path.
func Run(ctx context.Context, o Options) (res Result, err error) {
	sched, err := schedule.Parse(o.Schedule)
	if err != nil {
		return res, err
	}
	if err := ctx.Err(); err != nil {
		return res, err
	}
	// As the schema gate: the scheme is read from the raw string, and a query key naming
	// the database, which would override the scratch database's path, is refused.
	if !strings.HasPrefix(o.SuperuserURL, "postgres://") && !strings.HasPrefix(o.SuperuserURL, "postgresql://") {
		return res, ErrURL
	}
	base, err := url.Parse(o.SuperuserURL)
	if err != nil {
		return res, ErrURL
	}
	for key := range base.Query() {
		if k := strings.ToLower(key); k == "dbname" || k == "database" {
			return res, fmt.Errorf("%w: its query names the database", ErrURL)
		}
	}
	if o.Log == nil {
		o.Log = io.Discard
	}

	db, err := sql.Open("pgx", o.SuperuserURL)
	if err != nil {
		return res, ErrUnreachable
	}
	defer db.Close()
	conn, err := db.Conn(ctx)
	if err != nil {
		return res, ErrUnreachable
	}
	defer conn.Close()
	if err := conn.PingContext(ctx); err != nil {
		return res, ErrUnreachable
	}

	nanos := time.Now().UnixNano()
	res.Database = fmt.Sprintf("isolationgate_%d_%d", nanos, mrand.Intn(1000))
	res.Prefix = fmt.Sprintf("i%d_%d_", nanos, mrand.Intn(1000))
	if !roles.ValidPrefix(res.Prefix) {
		return res, fmt.Errorf("%w: the role prefix is not valid", ErrSetup)
	}
	raw := make([]byte, 32+8)
	if _, err := crand.Read(raw); err != nil {
		return res, fmt.Errorf("%w: no randomness", ErrSetup)
	}
	secrets := secret.Secrets{Current: []byte(hex.EncodeToString(raw[:32]))}
	lockKey := int64(binary.BigEndian.Uint64(raw[32:]))

	before, err := readRoles(ctx, conn)
	if err != nil {
		return res, ErrUnreachable
	}
	if _, err := conn.ExecContext(ctx, `CREATE DATABASE `+quote(res.Database)+` TEMPLATE template0`); err != nil {
		return res, fmt.Errorf("%w: CREATE DATABASE failed", ErrSetup)
	}
	defer cleanup(ctx, db, res.Database, res.Prefix, o.Log)
	onScratch(res.Database, res.Prefix)

	scratch := *base
	scratch.Path = "/" + res.Database
	if _, err := migrateRun(ctx, migrate.Options{
		SuperuserURL: scratch.String(),
		Schema:       migrate.Schema,
		Prefix:       res.Prefix,
		Secrets:      secrets,
		LockKey:      lockKey,
		LockWait:     5 * time.Second,
	}); err != nil {
		return res, migrateFailure(err)
	}

	after, err := rolesAfter(ctx, conn)
	if err != nil {
		return res, ErrUnreachable
	}
	roleFindings := newRoles(before, after, res.Prefix)

	sdb, err := sql.Open("pgx", scratch.String())
	if err != nil {
		return res, ErrUnreachable
	}
	defer sdb.Close()
	want := Expected(res.Prefix, migrate.Schema, sched)

	if err := selfTest(ctx, sdb, sched, res.Prefix, want); err != nil {
		return res, err
	}
	cat, err := readOnce(ctx, sdb, sched, res.Prefix, nil)
	if err != nil {
		return res, err
	}
	res.Findings = append(compare(cat, want), roleFindings...)
	return res, nil
}

// newRoles reports each role the migration created that it should not have: any role
// with SUPERUSER, REPLICATION or BYPASSRLS whatever its name, any under this run's prefix
// beyond its six, and any outside the tests' shape. The owner is NOCREATEROLE, so a
// migration reaches CREATE ROLE only after RESET ROLE.
func newRoles(before, after []roleRow, prefix string) []Finding {
	old := map[int64]bool{}
	for _, r := range before {
		old[r.oid] = true
	}
	mine := map[string]bool{}
	for _, k := range append([]roles.Kind{roles.Owner}, roles.Serving()...) {
		mine[roles.Name(prefix, k)] = true
	}
	var out []Finding
	for _, r := range after {
		if old[r.oid] {
			continue
		}
		switch {
		case r.super || r.replication || r.bypassRLS:
			out = append(out, Finding{Kind: Role, Role: r.name, Detail: "a new role with SUPERUSER, REPLICATION or BYPASSRLS"})
		case strings.HasPrefix(r.name, prefix) && !mine[r.name]:
			out = append(out, Finding{Kind: Role, Role: r.name, Detail: "a new role under the run's prefix beyond its six"})
		case !testRole.MatchString(r.name):
			out = append(out, Finding{Kind: Role, Role: r.name, Detail: "a new role the migration made"})
		}
	}
	return out
}

// readOnce reads the catalogue in a transaction of its own, after an optional plant made
// as the owner role, and rolls everything back.
func readOnce(ctx context.Context, sdb *sql.DB, sched schedule.Schedule, prefix string, statements []string) (Catalogue, error) {
	tx, err := sdb.BeginTx(ctx, nil)
	if err != nil {
		return Catalogue{}, ErrUnreachable
	}
	defer func() { _ = tx.Rollback() }()
	if len(statements) > 0 {
		if err := asOwner(ctx, tx, prefix); err != nil {
			return Catalogue{}, err
		}
		for _, s := range statements {
			if _, err := tx.ExecContext(ctx, s); err != nil {
				return Catalogue{}, fmt.Errorf("%w: a plant could not be made", ErrSelfTest)
			}
		}
		if _, err := tx.ExecContext(ctx, `SET LOCAL ROLE NONE`); err != nil {
			return Catalogue{}, fmt.Errorf("%w: the plant could not leave the owner role", ErrSelfTest)
		}
	}
	cat, err := Read(ctx, tx, migrate.Schema, prefix, sched)
	if err != nil {
		return Catalogue{}, fmt.Errorf("%w: the catalogue could not be read", ErrSetup)
	}
	return cat, nil
}

func asOwner(ctx context.Context, tx *sql.Tx, prefix string) error {
	if _, err := tx.ExecContext(ctx, `SET LOCAL ROLE `+quote(roles.Name(prefix, roles.Owner))); err != nil {
		return fmt.Errorf("%w: the plant could not take the owner role", ErrSelfTest)
	}
	if _, err := tx.ExecContext(ctx, `SET LOCAL search_path TO `+quote(migrate.Schema)); err != nil {
		return fmt.Errorf("%w: the plant could not set its search path", ErrSelfTest)
	}
	return nil
}

// plant is one difference the self-test makes on the scratch database, and the finding
// it must produce. The plants name the logs and, for the last two, revision: no plant names a
// member-linked table.
type plant struct {
	name      string
	statement func(prefix string) string
	kind      Kind
	role      roles.Kind // "" for a finding on no role
	object    string
	privilege string
}

var plants = []plant{
	{"a read path from the conversation role",
		func(p string) string {
			return `GRANT SELECT ON safety_log TO ` + quote(roles.Name(p, roles.Conversation))
		},
		Privilege, roles.Conversation, "table safety_log", "SELECT"},
	{"an extra grant",
		func(p string) string { return `GRANT INSERT ON event_log TO ` + quote(roles.Name(p, roles.Console)) },
		Privilege, roles.Console, "table event_log", "INSERT"},
	{"a TRUNCATE",
		func(string) string { return `ALTER TABLE suppression_log DISABLE TRIGGER refuse_statement` },
		Trigger, "", "suppression_log.refuse_statement", ""},
	{"a free-text column in a log",
		func(string) string { return `ALTER TABLE safety_log ADD COLUMN gate_note text` },
		FreeText, "", "safety_log.gate_note", ""},
	{"a disabled revision guard",
		func(string) string { return `ALTER TABLE revision DISABLE TRIGGER guard` },
		Trigger, "", "revision.guard", ""},
	{"an UPDATE of a revision's author",
		func(p string) string {
			return `GRANT UPDATE (author) ON revision TO ` + quote(roles.Name(p, roles.Console))
		},
		Privilege, roles.Console, "column revision.author", "UPDATE"},
}

func found(fs []Finding, k Kind, role, object, privilege string) bool {
	for _, f := range fs {
		if f.Kind == k && f.Role == role && f.Object == object && f.Privilege == privilege {
			return true
		}
	}
	return false
}

// selfTest makes each plant and requires the comparison to report it, then exercises the
// chain once.
func selfTest(ctx context.Context, sdb *sql.DB, sched schedule.Schedule, prefix string, want Matrix) error {
	for _, p := range plants {
		cat, err := readOnce(ctx, sdb, sched, prefix, []string{p.statement(prefix)})
		if err != nil {
			return err
		}
		role := ""
		if p.role != "" {
			role = roles.Name(prefix, p.role)
		}
		if !found(compare(cat, want), p.kind, role, p.object, p.privilege) {
			return fmt.Errorf("%w: %s", ErrSelfTest, p.name)
		}
	}
	if err := chainOnce(ctx, sdb, prefix); err != nil {
		return err
	}
	return nil
}

// chainOnce appends one row to each log as its writer, verifies each as the owner, requires
// each log to refuse an UPDATE, a DELETE and a TRUNCATE, then edits the safety log's row
// as the owner with the refusals disabled and requires the verifier to see it, in a
// transaction it rolls back.
func chainOnce(ctx context.Context, sdb *sql.DB, prefix string) error {
	failed := fmt.Errorf("%w: the chain", ErrSelfTest)
	tx, err := sdb.BeginTx(ctx, nil)
	if err != nil {
		return ErrUnreachable
	}
	defer func() { _ = tx.Rollback() }()
	raw := make([]byte, 64)
	if _, err := crand.Read(raw); err != nil {
		return failed
	}
	b32 := base32.StdEncoding.WithPadding(base32.NoPadding)
	id := func(i int) string { return strings.ToLower(b32.EncodeToString(raw[i*16 : i*16+16])) }
	steps := []struct {
		stmt string
		args []any
	}{
		{`SET LOCAL ROLE ` + quote(roles.Name(prefix, roles.Conversation)), nil},
		{`SET LOCAL search_path TO ` + quote(migrate.Schema), nil},
		{`SELECT append_event_log($1, NULL, 'gate_check', NULL, NULL, NULL, NULL)`, []any{id(0)}},
		{`SELECT append_safety_log($1, 'gate_check', NULL, NULL, NULL, NULL)`, []any{id(1)}},
		{`SELECT append_suppression_log($1, 'gate.check')`, []any{id(2)}},
		{`SET LOCAL ROLE ` + quote(roles.Name(prefix, roles.Identity)), nil},
		{`SELECT append_consent_record($1, 'member_terms', 'v1')`, []any{id(3)}},
		{`SET LOCAL ROLE ` + quote(roles.Name(prefix, roles.Owner)), nil},
	}
	for _, s := range steps {
		if _, err := tx.ExecContext(ctx, s.stmt, s.args...); err != nil {
			return failed
		}
	}
	verify := func(log string) (ok bool, n int64, bad sql.NullInt64, err error) {
		err = tx.QueryRowContext(ctx, `SELECT ok, rows_checked, first_bad_seq FROM verify_chain($1)`, log).Scan(&ok, &n, &bad)
		return
	}
	for log := range lifetime.ChainKeys {
		ok, n, bad, err := verify(log)
		if err != nil || !ok || n != 1 || bad.Valid {
			return failed
		}
	}
	// Each log, holding its one row, refuses an UPDATE, a DELETE and a TRUNCATE made by its
	// owner. The catalogue's shape cannot show what a trigger's function does.
	for log := range lifetime.ChainKeys {
		for _, stmt := range []string{
			`UPDATE ` + quote(log) + ` SET chain_seq = chain_seq`,
			`DELETE FROM ` + quote(log),
			`TRUNCATE ` + quote(log),
		} {
			if _, err := tx.ExecContext(ctx, `SAVEPOINT refusal`); err != nil {
				return failed
			}
			_, err := tx.ExecContext(ctx, stmt)
			if err == nil || !strings.Contains(err.Error(), log+" is append-only") {
				return fmt.Errorf("%w: a log did not refuse a change", ErrSelfTest)
			}
			if _, err := tx.ExecContext(ctx, `ROLLBACK TO SAVEPOINT refusal`); err != nil {
				return failed
			}
		}
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM `+quote(log)).Scan(&n); err != nil || n != 1 {
			return fmt.Errorf("%w: a log did not refuse a change", ErrSelfTest)
		}
	}
	for _, s := range []string{
		`ALTER TABLE safety_log DISABLE TRIGGER refuse_row, DISABLE TRIGGER refuse_statement`,
		`UPDATE safety_log SET event_type = 'gate_edit'`,
		`ALTER TABLE safety_log ENABLE ALWAYS TRIGGER refuse_row, ENABLE ALWAYS TRIGGER refuse_statement`,
	} {
		if _, err := tx.ExecContext(ctx, s); err != nil {
			return failed
		}
	}
	ok, n, bad, err := verify("safety_log")
	if err != nil || ok || n != 0 || !bad.Valid || bad.Int64 != 1 {
		return failed
	}
	return nil
}

// cleanup drops the scratch database, then every role under the prefix.
// It runs on a context of its own, so a cancelled run still cleans up, and on the pool,
// which reconnects where a single connection lost during the run would not.
func cleanup(ctx context.Context, db *sql.DB, database, prefix string, log io.Writer) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	if _, err := db.ExecContext(ctx, `DROP DATABASE IF EXISTS `+quote(database)+` WITH (FORCE)`); err != nil {
		fmt.Fprintf(log, "isolationgate: the scratch database %s was not dropped\n", database)
	}
	names, err := strs(ctx, db, `SELECT rolname FROM pg_catalog.pg_roles WHERE starts_with(rolname, $1) ORDER BY rolname`, prefix)
	if err != nil {
		fmt.Fprintf(log, "isolationgate: the roles under %s were not listed\n", prefix)
		return
	}
	// As dbtest's dropRoles: the roles' sessions end, what they own goes, then the roles.
	if _, err := db.ExecContext(ctx,
		`SELECT pg_catalog.pg_terminate_backend(pid, 5000) FROM pg_catalog.pg_stat_activity
		 WHERE starts_with(usename, $1) AND pid <> pg_catalog.pg_backend_pid()`, prefix); err != nil {
		fmt.Fprintf(log, "isolationgate: the sessions under %s were not ended\n", prefix)
	}
	for _, name := range names {
		if _, err := db.ExecContext(ctx, `DROP OWNED BY `+quote(name)+` CASCADE`); err != nil {
			fmt.Fprintf(log, "isolationgate: what the role %s owns was not dropped\n", name)
		}
	}
	for _, name := range names {
		if _, err := db.ExecContext(ctx, `DROP ROLE IF EXISTS `+quote(name)); err != nil {
			fmt.Fprintf(log, "isolationgate: the role %s was not dropped\n", name)
		}
	}
}

func quote(name string) string { return `"` + strings.ReplaceAll(name, `"`, `""`) + `"` }
