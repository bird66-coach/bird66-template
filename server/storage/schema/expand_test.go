package schema

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"testing"
	"testing/fstest"

	"mentor.example/server/storage/dbtest"
)

// columnKey is one column of a table, keyed by the table's identity and the column's number,
// so a rename shows as a changed value and a drop as a missing key.
type columnKey struct {
	rel    int64
	attnum int
}

type columnValue struct {
	table, column, typ string
}

// columns reads every live column of every ordinary or partitioned table in the schema.
func columns(ctx context.Context, db *sql.DB) (map[columnKey]columnValue, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT a.attrelid::bigint, a.attnum, c.relname, a.attname, format_type(a.atttypid, a.atttypmod)
		 FROM pg_attribute a
		 JOIN pg_class c ON c.oid = a.attrelid
		 WHERE c.relnamespace = current_schema()::regnamespace
		   AND c.relkind IN ('r', 'p')
		   AND a.attnum > 0 AND NOT a.attisdropped`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[columnKey]columnValue{}
	for rows.Next() {
		var k columnKey
		var v columnValue
		if err := rows.Scan(&k.rel, &k.attnum, &v.table, &v.column, &v.typ); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, rows.Err()
}

// checkExpandOnly applies a chain's files one at a time, and refuses any file after which
// a column that existed before it is gone, renamed, moved to a renamed table, or retyped.
// The catalogue is compared, not the text: a contraction can be written many ways.
func checkExpandOnly(ctx context.Context, db *sql.DB, source fs.FS, dir string) error {
	entries, err := fs.ReadDir(source, dir)
	if err != nil {
		return err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)

	growing := fstest.MapFS{}
	for i, name := range names {
		body, err := fs.ReadFile(source, dir+"/"+name)
		if err != nil {
			return err
		}
		var before map[columnKey]columnValue
		if i > 0 {
			if before, err = columns(ctx, db); err != nil {
				return fmt.Errorf("%s: read the columns before it: %w", name, err)
			}
		}
		growing[dir+"/"+name] = &fstest.MapFile{Data: body}
		if _, err := apply(ctx, db, growing, dir); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if i == 0 {
			continue
		}
		after, err := columns(ctx, db)
		if err != nil {
			return fmt.Errorf("%s: read the columns after it: %w", name, err)
		}
		var errs []error
		for k, was := range before {
			now, ok := after[k]
			if !ok {
				errs = append(errs, fmt.Errorf("%s drops %s.%s", name, was.table, was.column))
				continue
			}
			if now != was {
				errs = append(errs, fmt.Errorf("%s changes %s.%s (%s) to %s.%s (%s)",
					name, was.table, was.column, was.typ, now.table, now.column, now.typ))
			}
		}
		if err := errors.Join(errs...); err != nil {
			return err
		}
	}
	return nil
}

func TestTheChainOnlyExpands(t *testing.T) {
	db := dbtest.Open(t)
	// With one file it compares nothing; it starts to bite at the second migration, and
	// the planted chains below prove it does.
	if err := checkExpandOnly(context.Background(), db, files, "sql"); err != nil {
		t.Errorf("the embedded chain: %v", err)
	}
}

// plantedChain is the embedded 0001, a 0002 that makes tables and a domain, and a 0003.
func plantedChain(t *testing.T, third string) fstest.MapFS {
	t.Helper()
	first, err := fs.ReadFile(files, "sql/0001_schema_applied.sql")
	if err != nil {
		t.Fatal(err)
	}
	return fstest.MapFS{
		"sql/0001_schema_applied.sql": &fstest.MapFile{Data: first},
		"sql/0002_probe.sql": &fstest.MapFile{Data: []byte(
			`CREATE TABLE probe (a int, b text); CREATE DOMAIN d AS int; CREATE TABLE probe2 (m d);`)},
		"sql/0003_change.sql": &fstest.MapFile{Data: []byte(third)},
	}
}

func TestExpandOnlyRefusesEachContraction(t *testing.T) {
	for _, c := range []struct{ name, sql string }{
		{"drop column", `ALTER TABLE probe DROP COLUMN b`},
		{"drop without COLUMN", `ALTER TABLE probe DROP b`},
		{"rename column", `ALTER TABLE probe RENAME COLUMN b TO c`},
		{"rename without COLUMN", `ALTER TABLE probe RENAME b TO c`},
		{"rename table", `ALTER TABLE probe RENAME TO probe_old`},
		{"change type", `ALTER TABLE probe ALTER COLUMN a TYPE bigint`},
		{"drop and recreate", `DROP TABLE probe; CREATE TABLE probe (a int, b text)`},
		{"drop domain cascade", `DROP DOMAIN d CASCADE`},
		{"drop in a DO block", `DO $$ BEGIN EXECUTE format('ALTER TABLE %I DROP COLUMN %I', 'probe', 'b'); END $$`},
	} {
		t.Run(c.name, func(t *testing.T) {
			db := dbtest.Open(t)
			err := checkExpandOnly(context.Background(), db, plantedChain(t, c.sql), "sql")
			if err == nil || !strings.Contains(err.Error(), "0003_change.sql") {
				t.Errorf("checkExpandOnly = %v, want a refusal naming 0003", err)
			}
		})
	}
}

func TestAnAdditionIsAnExpansion(t *testing.T) {
	db := dbtest.Open(t)
	chain := plantedChain(t, `ALTER TABLE probe ADD COLUMN c int; CREATE TABLE probe3 (x int); CREATE INDEX probe_a ON probe (a)`)
	if err := checkExpandOnly(context.Background(), db, chain, "sql"); err != nil {
		t.Errorf("an addition: %v", err)
	}
}
