package schemagate

import (
	"context"
	crand "crypto/rand"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
	"time"

	"mentor.example/server/storage/dbtest"
	"mentor.example/server/storage/migrate"
	"mentor.example/server/storage/roles"
	"mentor.example/server/storage/schedule"
	"mentor.example/server/storage/schema"
	"mentor.example/server/storage/secret"
)

// migrated makes a database of its own, migrates it with the real migrator into the
// schema instance, and returns a superuser handle to it and the owner role's name.
func migrated(t *testing.T) (*sql.DB, string) {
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
	return db, roles.Name(prefix, roles.Owner)
}

func realSchedule(t *testing.T) schedule.Schedule {
	t.Helper()
	s, err := schedule.Parse(schema.ScheduleFile())
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return s
}

// readAfter makes the plant in a transaction of its own, as the owner role unless
// superuser is set, reads and compares, and rolls everything back.
func readAfter(t *testing.T, db *sql.DB, owner string, superuser bool, plant ...string) []Difference {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	setup := []string{`SET LOCAL search_path TO instance`}
	if !superuser {
		setup = append([]string{`SET LOCAL ROLE "` + owner + `"`}, setup...)
	}
	for _, s := range append(setup, plant...) {
		if _, err := tx.ExecContext(ctx, s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
	cat, err := Read(ctx, tx, migrate.Schema, owner)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	return Compare(realSchedule(t), cat, migrate.Schema)
}

func TestTheMigratedChainMatchesTheSchedule(t *testing.T) {
	db, owner := migrated(t)
	if got := readAfter(t, db, owner, false); len(got) != 0 {
		t.Fatalf("the migrated chain differs from the schedule: %+v", got)
	}
}

func TestReadSeesEachPlant(t *testing.T) {
	db, owner := migrated(t)
	cases := []struct {
		name      string
		superuser bool
		plant     []string
		want      string
	}{
		{"an added column", false, []string{`ALTER TABLE revision ADD COLUMN extra text`}, set(AddedColumn)},
		{"an added table", false, []string{`CREATE TABLE plant_t (a integer)`}, set(AddedTable)},
		{"a dropped column", false, []string{`ALTER TABLE revision DROP COLUMN author`}, set(MissingColumn)},
		{"a retyped column", false, []string{`ALTER TABLE revision ALTER COLUMN checks TYPE varchar(10)`}, set(ColumnType)},
		{"a column made not null", false, []string{`ALTER TABLE revision ALTER COLUMN checks SET NOT NULL`}, set(Nullability)},
		{"an added risk_level", false, []string{`ALTER TABLE revision ADD COLUMN risk_level text`}, set(AddedColumn, NeverScheduled)},
		{"a view", false, []string{`CREATE VIEW plant_v AS SELECT 1 AS a`}, set(AddedTable)},
		{"a materialised view", false, []string{`CREATE MATERIALIZED VIEW plant_m AS SELECT 1 AS a`}, set(AddedTable)},
		{"a sequence", false, []string{`CREATE SEQUENCE plant_s`}, set(Stray)},
		{"an identity column", false, []string{`CREATE TABLE plant_i (a bigint GENERATED ALWAYS AS IDENTITY)`}, set(AddedTable, Stray)},
		{"an identity column on a scheduled table", false, []string{`ALTER TABLE revision ADD COLUMN plant_id bigint GENERATED ALWAYS AS IDENTITY`}, set(AddedColumn, Stray)},
		{"a view where a table is scheduled", false, []string{`DROP TABLE statement_key_certificate`, `CREATE VIEW statement_key_certificate AS SELECT ''::text AS key_id, ''::bytea AS certificate`}, set(Nullability, Stray)},
		{"an unlogged table", false, []string{`CREATE UNLOGGED TABLE plant_u (a integer)`}, set(AddedTable, Stray)},
		{"a collation", false, []string{`CREATE COLLATION plant_coll FROM "C"`}, set(Stray)},
		{"a publication", true, []string{`CREATE PUBLICATION plant_pub FOR ALL TABLES`}, set(Stray)},
		{"a domain", false, []string{`CREATE DOMAIN plant_d AS text`}, set(Stray)},
		{"an enum", false, []string{`CREATE TYPE plant_e AS ENUM ('a')`}, set(Stray)},
		{"a composite type", false, []string{`CREATE TYPE plant_c AS (a integer)`}, set(Stray)},
		{"a comment", false, []string{`COMMENT ON TABLE revision IS 'planted'`}, set(Stray)},
		{"a large object", false, []string{`SELECT lo_from_bytea(0, '\x00')`}, set(Stray)},
		{"a table in public", true, []string{`CREATE TABLE public.plant_t (a integer)`}, set(AddedTable)},
		{"a table in a new schema", true, []string{`CREATE SCHEMA plant_ns`, `CREATE TABLE plant_ns.plant_t (a integer)`}, set(AddedTable, Stray)},
		{"a table in instance made by the superuser", true, []string{`CREATE TABLE plant_t (a integer)`}, set(AddedTable, NotOwned)},
		{"a function in instance made by the superuser", true, []string{`CREATE FUNCTION plant_f() RETURNS integer LANGUAGE sql AS 'SELECT 1'`}, set(NotOwned)},
		{"a stored generated column", false, []string{`ALTER TABLE revision ADD COLUMN g text GENERATED ALWAYS AS (status) STORED`}, set(AddedColumn, Stray)},
		{"an inet column", false, []string{`ALTER TABLE revision ADD COLUMN x inet`}, set(AddedColumn, AddressType)},
		{"a domain over inet", false, []string{`CREATE DOMAIN plant_di AS inet`, `ALTER TABLE revision ADD COLUMN x plant_di`}, set(AddedColumn, AddressType, Stray)},
		{"an array of a domain over inet", false, []string{`CREATE DOMAIN plant_di AS inet`, `ALTER TABLE revision ADD COLUMN x plant_di[]`}, set(AddedColumn, AddressType, Stray)},
		{"a composite holding inet", false, []string{`CREATE TYPE plant_ci AS (a inet)`, `ALTER TABLE revision ADD COLUMN x plant_ci`}, set(AddedColumn, AddressType, Stray)},
		{"a policy", false, []string{`CREATE POLICY plant_p ON revision USING (true)`}, set(Stray)},
		{"a rule", false, []string{`CREATE RULE plant_r AS ON INSERT TO revision DO INSTEAD NOTHING`}, set(Stray)},
		{"an extended statistics object", false, []string{`CREATE STATISTICS plant_st ON status, author FROM revision`}, set(Stray)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := readAfter(t, db, owner, c.superuser, c.plant...)
			if kinds(got) != c.want {
				t.Errorf("kinds %s; want %s: %+v", kinds(got), c.want, got)
			}
		})
	}
}

// TestAnIdentitySequenceIsNoStray: the sequence behind an identity column belongs to its
// column, which is reported as the stray; the sequence itself is not reported again.
func TestAnIdentitySequenceIsNoStray(t *testing.T) {
	db, owner := migrated(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	for _, s := range []string{`SET LOCAL ROLE "` + owner + `"`, `SET LOCAL search_path TO instance`, `CREATE TABLE plant_i (a bigint GENERATED ALWAYS AS IDENTITY)`} {
		if _, err := tx.ExecContext(ctx, s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
	cat, err := Read(ctx, tx, migrate.Schema, owner)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	for _, line := range cat.Strays {
		if strings.HasPrefix(line, "sequence ") {
			t.Errorf("the identity's sequence is a stray: %s", line)
		}
	}
}

// TestADeepTypeNestIsAnError: a type wrapped past the walk's bound is never a silent
// false, which the memo would then keep for every type on the way.
func TestADeepTypeNestIsAnError(t *testing.T) {
	db, owner := migrated(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	statements := []string{`SET LOCAL ROLE "` + owner + `"`, `SET LOCAL search_path TO instance`, `CREATE DOMAIN plant_n1 AS inet`}
	for i := 2; i <= 21; i++ {
		statements = append(statements, fmt.Sprintf(`CREATE DOMAIN plant_n%d AS plant_n%d`, i, i-1))
	}
	statements = append(statements, `ALTER TABLE revision ADD COLUMN deep plant_n21`)
	for _, s := range statements {
		if _, err := tx.ExecContext(ctx, s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
	if _, err := Read(ctx, tx, migrate.Schema, owner); err == nil || !strings.Contains(err.Error(), "deeper than 20") {
		t.Fatalf("Read: %v; want an error naming the bound", err)
	}
}

// TestReadPinsTheSearchPath: a type renders by the session's search path, so Read pins
// it. pg_catalog is named after instance here: left out, it would be searched first, and
// the bare name would still be the built-in.
func TestReadPinsTheSearchPath(t *testing.T) {
	db, owner := migrated(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	for _, s := range []string{
		`SET LOCAL ROLE "` + owner + `"`,
		`SET LOCAL search_path TO instance`,
		`CREATE DOMAIN instance.text AS varchar`,
		`ALTER TABLE revision ADD COLUMN y instance.text`,
		`SET LOCAL search_path TO instance, pg_catalog`,
	} {
		if _, err := tx.ExecContext(ctx, s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
	cat, err := Read(ctx, tx, migrate.Schema, owner)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	for _, r := range cat.Relations {
		if r.Name != "revision" {
			continue
		}
		for _, c := range r.Columns {
			if c.Name == "y" {
				if c.Type != "instance.text" {
					t.Fatalf("the column's type reads %q; want instance.text", c.Type)
				}
				return
			}
		}
	}
	t.Fatal("the planted column was not read")
}
