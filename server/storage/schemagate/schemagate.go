// Package schemagate is the schema gate (FR-85). It makes a scratch database, migrates it
// with the real migrator, and holds the migrated catalogue equal to the schedule beside
// the migrations: every table and column, their types and nullability, and nothing else
// in the database. Before it reports, it plants an extra column, an extra table, a
// never-scheduled column and a missing column, each in a transaction it rolls back, checks
// the never-scheduled list alone, and refuses to report when a plant does not turn it red.
//
// It reads the catalogue, never information_schema, which hides what a role may not use
// and what is not a table. It reads under a pinned search path, so a type renders the same
// whatever the session's path. It does not read function bodies, triggers, keys, CHECKs,
// defaults or indexes: the chain-shape test holds the chain's, and the isolation gate the
// functions and triggers.
package schemagate

import (
	"context"
	crand "crypto/rand"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	mrand "math/rand"
	"net/url"
	"sort"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"mentor.example/server/storage/migrate"
	"mentor.example/server/storage/roles"
	"mentor.example/server/storage/schedule"
	"mentor.example/server/storage/schema"
	"mentor.example/server/storage/secret"
)

// Kind is what a difference is.
type Kind string

const (
	AddedTable     Kind = "added_table"
	MissingTable   Kind = "missing_table"
	AddedColumn    Kind = "added_column"
	MissingColumn  Kind = "missing_column"
	ColumnType     Kind = "column_type"
	Nullability    Kind = "nullability"
	NeverScheduled Kind = "never_scheduled"
	AddressType    Kind = "address_type"
	Stray          Kind = "stray"     // any other object the gate refuses
	NotOwned       Kind = "not_owned" // an object in the schema not owned by the owner role
	ScheduleBreach Kind = "schedule"  // a Validate breach
)

// Difference is one way the database and the schedule differ.
type Difference struct {
	Kind          Kind
	Table, Column string
	Detail        string
}

// Column is one column as the catalogue holds it.
type Column struct {
	Name, Type string
	NotNull    bool
	Generated  bool
	Identity   bool // an identity column, whose sequence is then no stray
	Address    bool // the column's type, walked, holds an address type
}

// Relation is one table, view, materialised view, foreign table or partitioned table.
type Relation struct {
	Schema, Name string
	Kind         byte // pg_class.relkind
	Columns      []Column
}

// Catalogue is what the gate reads from one database.
type Catalogue struct {
	Relations []Relation
	Strays    []string // one line per stray object, naming its kind and name
	NotOwned  []string // one line per object in the schema owned by another role
}

// maxTypeDepth bounds the walk through a column's type.
const maxTypeDepth = 20

// keptSchemas is every schema the gate reads: all but the system's own.
const keptSchemas = `SELECT oid FROM pg_namespace WHERE nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast') AND nspname !~ '^pg_(toast_)?temp_'`

// Read reads the whole database's catalogue, every non-system schema, inside the
// caller's transaction: its search path is pinned for that transaction only. set_config's
// third argument makes the setting local, and outside a transaction it would last no
// longer than its own statement, which is why Read takes a transaction.
func Read(ctx context.Context, tx *sql.Tx, schemaName, owner string) (Catalogue, error) {
	var c Catalogue
	fail := func(what string, err error) (Catalogue, error) {
		return Catalogue{}, fmt.Errorf("schemagate: read %s: %w", what, err)
	}
	if _, err := tx.ExecContext(ctx, `SELECT set_config('search_path', 'pg_catalog', true)`); err != nil {
		return fail("search path", err)
	}

	// Schemas other than the gate's subject and public.
	names, err := strs(ctx, tx, `SELECT 'schema ' || nspname FROM pg_namespace WHERE oid IN (`+keptSchemas+`) AND nspname NOT IN ($1, 'public') ORDER BY 1`, schemaName)
	if err != nil {
		return fail("schemas", err)
	}
	c.Strays = append(c.Strays, names...)

	// Relations and their columns.
	rows, err := tx.QueryContext(ctx, `SELECT c.oid, n.nspname, c.relname, c.relkind::text FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE c.relkind IN ('r', 'p', 'v', 'm', 'f') AND c.relnamespace IN (`+keptSchemas+`)`)
	if err != nil {
		return fail("relations", err)
	}
	type rel struct {
		oid int64
		r   Relation
	}
	var rels []rel
	for rows.Next() {
		var x rel
		var kind string
		if err := rows.Scan(&x.oid, &x.r.Schema, &x.r.Name, &kind); err != nil {
			rows.Close()
			return fail("relations", err)
		}
		x.r.Kind = kind[0]
		rels = append(rels, x)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fail("relations", err)
	}
	// Byte order, whatever the server's collation, so two reads of one database list
	// alike on every machine.
	sort.Slice(rels, func(i, j int) bool {
		if rels[i].r.Schema != rels[j].r.Schema {
			return rels[i].r.Schema < rels[j].r.Schema
		}
		return rels[i].r.Name < rels[j].r.Name
	})
	walker := &typeWalker{ctx: ctx, tx: tx, memo: map[int64]bool{}}
	for _, x := range rels {
		cols, err := tx.QueryContext(ctx, `SELECT attname, format_type(atttypid, atttypmod), attnotnull, attgenerated <> '', attidentity <> '', atttypid::bigint
			FROM pg_attribute WHERE attrelid = $1 AND attnum > 0 AND NOT attisdropped ORDER BY attnum`, x.oid)
		if err != nil {
			return fail("columns", err)
		}
		type col struct {
			c   Column
			typ int64
		}
		var list []col
		for cols.Next() {
			var y col
			if err := cols.Scan(&y.c.Name, &y.c.Type, &y.c.NotNull, &y.c.Generated, &y.c.Identity, &y.typ); err != nil {
				cols.Close()
				return fail("columns", err)
			}
			list = append(list, y)
		}
		cols.Close()
		if err := cols.Err(); err != nil {
			return fail("columns", err)
		}
		for _, y := range list {
			if y.c.Address, err = walker.holdsAddress(y.typ, 0, map[int64]bool{}); err != nil {
				return fail("column types", err)
			}
			x.r.Columns = append(x.r.Columns, y.c)
		}
		c.Relations = append(c.Relations, x.r)
	}

	// Every other object the gate refuses.
	for _, q := range []struct{ what, query string }{
		{"unlogged tables", `SELECT 'unlogged table ' || n.nspname || '.' || c.relname FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
			WHERE c.relpersistence = 'u' AND c.relnamespace IN (` + keptSchemas + `) ORDER BY 1`},
		{"inheritance", `SELECT 'inheritance ' || n.nspname || '.' || c.relname FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
			WHERE c.relnamespace IN (` + keptSchemas + `) AND (c.relispartition OR EXISTS (SELECT 1 FROM pg_inherits i WHERE i.inhrelid = c.oid OR i.inhparent = c.oid)) ORDER BY 1`},
		{"sequences", `SELECT 'sequence ' || n.nspname || '.' || c.relname FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
			WHERE c.relkind = 'S' AND c.relnamespace IN (` + keptSchemas + `)
			AND NOT EXISTS (SELECT 1 FROM pg_depend d WHERE d.classid = 'pg_class'::regclass AND d.objid = c.oid AND d.refclassid = 'pg_class'::regclass AND d.deptype = 'i') ORDER BY 1`},
		{"composite types", `SELECT 'composite type ' || n.nspname || '.' || c.relname FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
			WHERE c.relkind = 'c' AND c.relnamespace IN (` + keptSchemas + `) ORDER BY 1`},
		{"types", `SELECT 'type ' || n.nspname || '.' || t.typname FROM pg_type t JOIN pg_namespace n ON n.oid = t.typnamespace
			WHERE t.typtype IN ('d', 'e', 'r', 'm') AND t.typnamespace IN (` + keptSchemas + `) ORDER BY 1`},
		{"functions", `SELECT 'function ' || n.nspname || '.' || p.proname FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace
			WHERE p.pronamespace IN (` + keptSchemas + `) AND n.nspname <> $1 ORDER BY 1`},
		{"comments", `SELECT 'comment on ' || d.classoid::regclass::text || ' ' || d.objoid::text FROM pg_description d WHERE d.objoid >= 16384 ORDER BY 1`},
		{"policies", `SELECT 'policy ' || p.polname FROM pg_policy p JOIN pg_class c ON c.oid = p.polrelid WHERE c.relnamespace IN (` + keptSchemas + `) ORDER BY 1`},
		{"rules", `SELECT 'rule ' || r.rulename FROM pg_rewrite r JOIN pg_class c ON c.oid = r.ev_class
			WHERE c.relnamespace IN (` + keptSchemas + `) AND NOT (r.rulename = '_RETURN' AND c.relkind IN ('v', 'm')) ORDER BY 1`},
		{"extended statistics", `SELECT 'statistics ' || stxname FROM pg_statistic_ext WHERE stxnamespace IN (` + keptSchemas + `) ORDER BY 1`},
		{"extensions", `SELECT 'extension ' || extname FROM pg_extension WHERE extname <> 'plpgsql' ORDER BY 1`},
		{"large objects", `SELECT 'large object ' || oid::text FROM pg_largeobject_metadata ORDER BY 1`},
		{"base types", `SELECT 'base type ' || n.nspname || '.' || t.typname FROM pg_type t JOIN pg_namespace n ON n.oid = t.typnamespace
			WHERE t.typtype IN ('b', 'p') AND t.typrelid = 0 AND t.oid >= 16384 AND t.typnamespace IN (` + keptSchemas + `)
			AND NOT EXISTS (SELECT 1 FROM pg_type e WHERE e.typarray = t.oid) ORDER BY 1`},
		{"collations", `SELECT 'collation ' || n.nspname || '.' || c.collname FROM pg_collation c JOIN pg_namespace n ON n.oid = c.collnamespace
			WHERE c.collnamespace IN (` + keptSchemas + `) ORDER BY 1`},
		{"casts", `SELECT 'cast ' || oid::text FROM pg_cast WHERE oid >= 16384 ORDER BY 1`},
		{"operators", `SELECT 'operator ' || n.nspname || '.' || o.oprname FROM pg_operator o JOIN pg_namespace n ON n.oid = o.oprnamespace
			WHERE o.oprnamespace IN (` + keptSchemas + `) ORDER BY 1`},
		{"operator classes", `SELECT 'operator class ' || n.nspname || '.' || c.opcname FROM pg_opclass c JOIN pg_namespace n ON n.oid = c.opcnamespace
			WHERE c.opcnamespace IN (` + keptSchemas + `) ORDER BY 1`},
		{"operator families", `SELECT 'operator family ' || n.nspname || '.' || f.opfname FROM pg_opfamily f JOIN pg_namespace n ON n.oid = f.opfnamespace
			WHERE f.opfnamespace IN (` + keptSchemas + `) ORDER BY 1`},
		{"text search", `SELECT 'text search ' || x FROM (
			SELECT cfgname::text AS x FROM pg_ts_config WHERE cfgnamespace IN (` + keptSchemas + `)
			UNION ALL SELECT dictname FROM pg_ts_dict WHERE dictnamespace IN (` + keptSchemas + `)
			UNION ALL SELECT prsname FROM pg_ts_parser WHERE prsnamespace IN (` + keptSchemas + `)
			UNION ALL SELECT tmplname FROM pg_ts_template WHERE tmplnamespace IN (` + keptSchemas + `)) s ORDER BY 1`},
		{"conversions", `SELECT 'conversion ' || n.nspname || '.' || c.conname FROM pg_conversion c JOIN pg_namespace n ON n.oid = c.connamespace
			WHERE c.connamespace IN (` + keptSchemas + `) ORDER BY 1`},
		{"event triggers", `SELECT 'event trigger ' || evtname FROM pg_event_trigger ORDER BY 1`},
		{"publications", `SELECT 'publication ' || pubname FROM pg_publication ORDER BY 1`},
		{"subscriptions", `SELECT 'subscription ' || subname FROM pg_subscription WHERE subdbid = (SELECT oid FROM pg_database WHERE datname = current_database()) ORDER BY 1`},
		{"foreign servers", `SELECT 'foreign server ' || srvname FROM pg_foreign_server ORDER BY 1`},
		{"foreign data wrappers", `SELECT 'foreign data wrapper ' || fdwname FROM pg_foreign_data_wrapper ORDER BY 1`},
	} {
		var args []any
		if strings.Contains(q.query, "$1") {
			args = append(args, schemaName)
		}
		lines, err := strs(ctx, tx, q.query, args...)
		if err != nil {
			return fail(q.what, err)
		}
		c.Strays = append(c.Strays, lines...)
	}

	// Ownership: the schema, every relation, every standalone type and every function in
	// it belong to the owner role. A table's own row type and its array go with the table.
	owned, err := strs(ctx, tx, `
		SELECT 'schema ' || n.nspname || ' owned by ' || pg_get_userbyid(n.nspowner) FROM pg_namespace n
			WHERE n.nspname = $1 AND pg_get_userbyid(n.nspowner) <> $2
		UNION ALL
		SELECT 'relation ' || c.relname || ' owned by ' || pg_get_userbyid(c.relowner) FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
			WHERE n.nspname = $1 AND pg_get_userbyid(c.relowner) <> $2
		UNION ALL
		SELECT 'type ' || t.typname || ' owned by ' || pg_get_userbyid(t.typowner) FROM pg_type t JOIN pg_namespace n ON n.oid = t.typnamespace
			WHERE n.nspname = $1 AND t.typrelid = 0 AND NOT EXISTS (SELECT 1 FROM pg_type e WHERE e.typarray = t.oid)
			AND pg_get_userbyid(t.typowner) <> $2
		UNION ALL
		SELECT 'function ' || p.proname || ' owned by ' || pg_get_userbyid(p.proowner) FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace
			WHERE n.nspname = $1 AND pg_get_userbyid(p.proowner) <> $2
		ORDER BY 1`, schemaName, owner)
	if err != nil {
		return fail("ownership", err)
	}
	c.NotOwned = owned
	return c, nil
}

func strs(ctx context.Context, tx *sql.Tx, query string, args ...any) ([]string, error) {
	rows, err := tx.QueryContext(ctx, query, args...)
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
	// Byte order, whatever the server's collation.
	sort.Strings(out)
	return out, rows.Err()
}

// typeWalker finds an address type however a column's type wraps it: through a domain's
// base type, an array's element, a composite's members, a range's subtype and a
// multirange's range.
type typeWalker struct {
	ctx  context.Context
	tx   *sql.Tx
	memo map[int64]bool
}

func (w *typeWalker) holdsAddress(oid int64, depth int, seen map[int64]bool) (bool, error) {
	if held, ok := w.memo[oid]; ok {
		return held, nil
	}
	if depth > maxTypeDepth {
		// Never a silent false: a truncated walk would be memoised as a definite negative.
		return false, fmt.Errorf("a type nests deeper than %d", maxTypeDepth)
	}
	if seen[oid] {
		return false, nil
	}
	seen[oid] = true
	var name, typtype string
	var base, elem, relid int64
	if err := w.tx.QueryRowContext(w.ctx, `SELECT format_type(oid, NULL), typtype::text, typbasetype::bigint, typelem::bigint, typrelid::bigint
		FROM pg_type WHERE oid = $1`, oid).Scan(&name, &typtype, &base, &elem, &relid); err != nil {
		return false, err
	}
	if schedule.IPType(name) {
		w.memo[oid] = true
		return true, nil
	}
	var next []int64
	if base != 0 {
		next = append(next, base)
	}
	if elem != 0 {
		next = append(next, elem)
	}
	if relid != 0 {
		members, err := w.oids(`SELECT atttypid::bigint FROM pg_attribute WHERE attrelid = $1 AND attnum > 0 AND NOT attisdropped`, relid)
		if err != nil {
			return false, err
		}
		next = append(next, members...)
	}
	switch typtype {
	case "r":
		sub, err := w.oids(`SELECT rngsubtype::bigint FROM pg_range WHERE rngtypid = $1`, oid)
		if err != nil {
			return false, err
		}
		next = append(next, sub...)
	case "m":
		rng, err := w.oids(`SELECT rngtypid::bigint FROM pg_range WHERE rngmultitypid = $1`, oid)
		if err != nil {
			return false, err
		}
		next = append(next, rng...)
	}
	for _, n := range next {
		held, err := w.holdsAddress(n, depth+1, seen)
		if err != nil {
			return false, err
		}
		if held {
			w.memo[oid] = true
			return true, nil
		}
	}
	w.memo[oid] = false
	return false, nil
}

func (w *typeWalker) oids(query string, arg int64) ([]int64, error) {
	rows, err := w.tx.QueryContext(w.ctx, query, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var o int64
		if err := rows.Scan(&o); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// Compare is pure: the schedule's breaches, then every difference between the schedule's
// tables in schemaName and the catalogue, in a fixed order.
func Compare(s schedule.Schedule, c Catalogue, schemaName string) []Difference {
	var out []Difference
	add := func(k Kind, table, column, detail string) {
		out = append(out, Difference{Kind: k, Table: table, Column: column, Detail: detail})
	}

	// 1. The schedule's own breaches.
	for _, b := range schedule.Validate(s) {
		add(ScheduleBreach, b.Table, b.Column, b.Rule+": "+b.Detail)
	}

	inSchema := map[string]Relation{}
	for _, r := range c.Relations {
		if r.Schema == schemaName {
			inSchema[r.Name] = r
		}
	}
	scheduled := map[string]bool{}

	// 2. Each scheduled table and its columns.
	for _, t := range s.Tables {
		scheduled[t.Name] = true
		r, ok := inSchema[t.Name]
		if !ok {
			add(MissingTable, t.Name, "", "no migration creates it")
			continue
		}
		if r.Kind != 'r' {
			add(Stray, t.Name, "", fmt.Sprintf("relkind %c where a plain table is scheduled", r.Kind))
		}
		have := map[string]Column{}
		for _, col := range r.Columns {
			have[col.Name] = col
		}
		want := map[string]bool{}
		for _, sc := range t.Columns {
			want[sc.Name] = true
			col, ok := have[sc.Name]
			switch {
			case !ok:
				add(MissingColumn, t.Name, sc.Name, "no migration creates it")
				continue
			case col.Type != sc.Type:
				add(ColumnType, t.Name, sc.Name, fmt.Sprintf("%s, scheduled %s", col.Type, sc.Type))
			}
			if col.NotNull != sc.NotNull {
				add(Nullability, t.Name, sc.Name, fmt.Sprintf("not null %v, scheduled %v", col.NotNull, sc.NotNull))
			}
		}
		for _, col := range r.Columns {
			if !want[col.Name] {
				add(AddedColumn, t.Name, col.Name, "the schedule has no such column")
			}
		}
	}

	// 3. Each relation the schedule does not hold.
	for _, r := range c.Relations {
		if r.Schema == schemaName && scheduled[r.Name] {
			continue
		}
		add(AddedTable, relationName(r, schemaName), "", fmt.Sprintf("relkind %c, not in the schedule", r.Kind))
	}

	// 4. Names and types the schedule may never hold, in every relation. A relation the
	// schedule lacks is held to the strictest class.
	for _, r := range c.Relations {
		class := schedule.Pseudonymous
		if r.Schema == schemaName && scheduled[r.Name] {
			if known := s.ClassOf(r.Name); known != "" {
				class = known
			}
		}
		name := relationName(r, schemaName)
		if item, hit := schedule.Never(r.Name, class, ""); hit {
			add(NeverScheduled, name, "", item)
		}
		for _, col := range r.Columns {
			if item, hit := schedule.Never(r.Name, class, col.Name); hit {
				add(NeverScheduled, name, col.Name, item)
			}
			if col.Address {
				add(AddressType, name, col.Name, "the type holds an address type: "+col.Type)
			}
			if col.Generated {
				add(Stray, name, col.Name, "a generated column")
			}
			if col.Identity {
				add(Stray, name, col.Name, "an identity column")
			}
		}
	}

	// 5. Every other object, and every object another role owns.
	for _, line := range c.Strays {
		add(Stray, "", "", line)
	}
	for _, line := range c.NotOwned {
		add(NotOwned, "", "", line)
	}
	return out
}

func relationName(r Relation, schemaName string) string {
	if r.Schema == schemaName {
		return r.Name
	}
	return r.Schema + "." + r.Name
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
	Tables, Columns  int
	Differences      []Difference
}

var (
	ErrURL         = errors.New("schemagate: DATABASE_URL is not a postgres:// URL")
	ErrUnreachable = errors.New("schemagate: the database cannot be reached")
	ErrSetup       = errors.New("schemagate: the scratch database could not be made or migrated")
	ErrSelfTest    = errors.New("schemagate: a planted difference did not turn the gate red")
)

// The seams a test reaches the run through. Each is swapped only by a test that does not
// run in parallel, and restored when it ends.
var (
	onScratch  = func(database, prefix string) {}
	migrateRun = migrate.Run
	compare    = Compare
)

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

// setupError is ErrSetup for a failed migration: it names the migrator's sentinel by a
// word and wraps it, and never carries the migrator's text, which can carry the driver's.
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

// plant is one difference the self-test makes on the scratch database.
type plant struct {
	name, statement string
	kind            Kind
	table, column   string
}

// The plants name only revision, an operator table: this package may name no
// member-linked table in a statement.
var plants = []plant{
	{"an extra column", `ALTER TABLE revision ADD COLUMN gate_plant text`, AddedColumn, "revision", "gate_plant"},
	{"an extra table", `CREATE TABLE gate_plant (a integer)`, AddedTable, "gate_plant", ""},
	{"a never-scheduled column", `ALTER TABLE revision ADD COLUMN risk_level text`, NeverScheduled, "revision", "risk_level"},
	{"a missing column", `ALTER TABLE revision DROP COLUMN author`, MissingColumn, "revision", "author"},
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
	// The scheme is read from the raw string, as the driver reads it: url.Parse lowercases
	// it, and the driver does not. A query key naming the database would override the
	// path the scratch database is put in, so it is refused.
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
	res.Database = fmt.Sprintf("schemagate_%d_%d", nanos, mrand.Intn(1000))
	res.Prefix = fmt.Sprintf("g%d_%d_", nanos, mrand.Intn(1000))
	if !roles.ValidPrefix(res.Prefix) {
		return res, fmt.Errorf("%w: the role prefix is not valid", ErrSetup)
	}
	raw := make([]byte, 32+8)
	if _, err := crand.Read(raw); err != nil {
		return res, fmt.Errorf("%w: no randomness", ErrSetup)
	}
	secrets := secret.Secrets{Current: []byte(hex.EncodeToString(raw[:32]))}
	lockKey := int64(binary.BigEndian.Uint64(raw[32:]))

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

	sdb, err := sql.Open("pgx", scratch.String())
	if err != nil {
		return res, ErrUnreachable
	}
	defer sdb.Close()
	owner := roles.Name(res.Prefix, roles.Owner)

	if err := selfTest(ctx, sdb, sched, owner); err != nil {
		return res, err
	}

	cat, err := readOnce(ctx, sdb, owner, "")
	if err != nil {
		return res, err
	}
	res.Differences = compare(sched, cat, migrate.Schema)
	res.Tables = len(sched.Tables)
	for _, t := range sched.Tables {
		res.Columns += len(t.Columns)
	}
	return res, nil
}

// readOnce reads the catalogue in a transaction of its own, after an optional plant made
// as the owner role, and rolls everything back.
func readOnce(ctx context.Context, sdb *sql.DB, owner, statement string) (Catalogue, error) {
	tx, err := sdb.BeginTx(ctx, nil)
	if err != nil {
		return Catalogue{}, ErrUnreachable
	}
	defer func() { _ = tx.Rollback() }()
	if statement != "" {
		if _, err := tx.ExecContext(ctx, `SET LOCAL ROLE `+quote(owner)); err != nil {
			return Catalogue{}, fmt.Errorf("%w: the plant could not take the owner role", ErrSelfTest)
		}
		if _, err := tx.ExecContext(ctx, `SET LOCAL search_path TO `+quote(migrate.Schema)); err != nil {
			return Catalogue{}, fmt.Errorf("%w: the plant could not set its search path", ErrSelfTest)
		}
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return Catalogue{}, fmt.Errorf("%w: a plant could not be made", ErrSelfTest)
		}
		if _, err := tx.ExecContext(ctx, `SET LOCAL ROLE NONE`); err != nil {
			return Catalogue{}, fmt.Errorf("%w: the plant could not leave the owner role", ErrSelfTest)
		}
	}
	cat, err := Read(ctx, tx, migrate.Schema, owner)
	if err != nil {
		return Catalogue{}, fmt.Errorf("%w: the catalogue could not be read", ErrSetup)
	}
	return cat, nil
}

// selfTest makes each plant and requires the comparison to report it.
func selfTest(ctx context.Context, sdb *sql.DB, sched schedule.Schedule, owner string) error {
	for _, p := range plants {
		cat, err := readOnce(ctx, sdb, owner, p.statement)
		if err != nil {
			return err
		}
		if !has(compare(sched, cat, migrate.Schema), p.kind, p.table, p.column) {
			return fmt.Errorf("%w: %s", ErrSelfTest, p.name)
		}
	}

	// The list alone: a never-scheduled column the schedule itself names is a breach of
	// the schedule and a never-scheduled column, and no added column.
	cat, err := readOnce(ctx, sdb, owner, "")
	if err != nil {
		return err
	}
	planted := withRiskLevel(sched)
	for i := range cat.Relations {
		if cat.Relations[i].Schema == migrate.Schema && cat.Relations[i].Name == "revision" {
			cat.Relations[i].Columns = append(append([]Column(nil), cat.Relations[i].Columns...), Column{Name: "risk_level", Type: "text"})
		}
	}
	got := compare(planted, cat, migrate.Schema)
	if !hasBreach(got, "revision", "risk_level", "never") || !has(got, NeverScheduled, "revision", "risk_level") ||
		has(got, AddedColumn, "revision", "risk_level") {
		return fmt.Errorf("%w: the never-scheduled list alone", ErrSelfTest)
	}
	return nil
}

// withRiskLevel is a copy of the schedule with revision.risk_level scheduled.
func withRiskLevel(s schedule.Schedule) schedule.Schedule {
	out := schedule.Schedule{Rows: s.Rows}
	for _, t := range s.Tables {
		t.Columns = append([]schedule.Column(nil), t.Columns...)
		if t.Name == "revision" {
			t.Columns = append(t.Columns, schedule.Column{Name: "risk_level", Type: "text", Fields: []string{"status (draft, publishing, passed, failed)"}})
		}
		out.Tables = append(out.Tables, t)
	}
	return out
}

// hasBreach reports a schedule breach of one rule on one column.
func hasBreach(ds []Difference, table, column, rule string) bool {
	for _, d := range ds {
		if d.Kind == ScheduleBreach && d.Table == table && d.Column == column && strings.HasPrefix(d.Detail, rule+":") {
			return true
		}
	}
	return false
}

func has(ds []Difference, k Kind, table, column string) bool {
	for _, d := range ds {
		if d.Kind == k && d.Table == table && d.Column == column {
			return true
		}
	}
	return false
}

// cleanup drops the scratch database and every role under the prefix. It runs on a
// context of its own, so a cancelled run still cleans up, and on the pool, which
// reconnects where a single connection lost during the run would not.
func cleanup(ctx context.Context, db *sql.DB, database, prefix string, log io.Writer) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	if _, err := db.ExecContext(ctx, `DROP DATABASE IF EXISTS `+quote(database)+` WITH (FORCE)`); err != nil {
		fmt.Fprintf(log, "schemagate: the scratch database %s was not dropped\n", database)
	}
	for _, k := range append([]roles.Kind{roles.Owner}, roles.Serving()...) {
		name := roles.Name(prefix, k)
		if _, err := db.ExecContext(ctx, `DROP ROLE IF EXISTS `+quote(name)); err != nil {
			fmt.Fprintf(log, "schemagate: the role %s was not dropped\n", name)
		}
	}
}

func quote(name string) string { return `"` + name + `"` }
