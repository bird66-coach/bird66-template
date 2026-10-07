// Package schema applies plain SQL files. It lives inside the storage module because
// applying schema is touching the database, and seam 2 says nothing outside the storage
// module does that.
//
// AD-8: "One new migration chain from 0001 on the existing hand-rolled runner; applied
// migrations are never edited ... No ORM, no migration framework." This is that runner,
// and it is neither of those. There is no DSL, no rollback engine, no version-graph
// resolution, no generated code and no schema modelling. It reads *.sql files in lexical
// order and runs them.
//
// # Why it records what it applied
//
// A runner that cannot say which files it has applied is not lightweight, it is
// unverifiable. AD-20 needs the answer: the instance does not report ready until the
// schema version it expects is recorded, and the version it expects is the highest
// migration embedded in its binary. schema_applied is that record. It is roughly twenty
// lines of bookkeeping, and the chain's own 0001 states it.
//
// # What it refuses
//
//   - Re-application of a file whose content has changed since it was applied. Silent
//     drift between what the file says and what the database contains is the state AD-8's
//     "applied migrations are never edited" exists to prevent.
//   - An applied file that is no longer present. The database would then be in a state no
//     file describes.
//   - Out-of-order application: a pending file that sorts before an already-applied one.
//     Failing loudly beats skipping, because a skipped file is an invisible divergence.
//
// A clean re-run of an unchanged, in-order set applies nothing and returns no error,
// which is what "idempotent apply on startup" means.
package schema

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"
)

//go:embed sql/*.sql
var files embed.FS

//go:embed sql/schedule.json
var scheduleFile []byte

// ScheduleFile is the machine-readable copy of Appendix C beside the migrations. The
// runner reads only *.sql, so the file is never applied; the schema gate reads it.
func ScheduleFile() []byte {
	return append([]byte(nil), scheduleFile...)
}

// ErrChanged is returned when an already-applied file's contents have changed.
var ErrChanged = errors.New("schema: an already-applied file has changed")

// ErrOutOfOrder is returned when a pending file sorts before an applied one.
var ErrOutOfOrder = errors.New("schema: file is out of order")

// trackingTable is the bookkeeping table. Its shape is the whole of it:
//
//	filename    text primary key  -- the .sql file, exactly as named on disk
//	checksum    text not null     -- sha256 of the file's bytes when it was applied
//	applied_at  timestamptz       -- when
//
// Filename and timestamp are the record AD-20's readiness check reads; the checksum is
// what makes "refuses re-application" mean something stronger than "does not run it twice".
const trackingTable = `
CREATE TABLE IF NOT EXISTS schema_applied (
	filename   text        PRIMARY KEY,
	checksum   text        NOT NULL,
	applied_at timestamptz NOT NULL DEFAULT now()
)`

// Applied is one row of the tracking table.
type Applied struct {
	Filename  string
	Checksum  string
	AppliedAt string
}

// Apply runs every pending SQL file in lexical order and records it.
// It returns the filenames it applied, in order.
func Apply(ctx context.Context, db *sql.DB) ([]string, error) {
	return apply(ctx, db, files, "sql")
}

func apply(ctx context.Context, db *sql.DB, source fs.FS, dir string) ([]string, error) {
	if _, err := db.ExecContext(ctx, trackingTable); err != nil {
		return nil, fmt.Errorf("schema: create tracking table: %w", err)
	}

	onDisk, err := readAll(source, dir)
	if err != nil {
		return nil, err
	}
	applied, err := readApplied(ctx, db)
	if err != nil {
		return nil, err
	}

	// Refuse re-application: an applied file whose bytes have changed.
	for name, sum := range applied {
		body, ok := onDisk[name]
		if !ok {
			return nil, fmt.Errorf("%w: %s was applied but is no longer present", ErrChanged, name)
		}
		if checksum(body) != sum {
			return nil, fmt.Errorf("%w: %s (applied %s, on disk %s)", ErrChanged, name, sum, checksum(body))
		}
	}

	names := make([]string, 0, len(onDisk))
	for name := range onDisk {
		names = append(names, name)
	}
	sort.Strings(names)

	// Refuse out-of-order: a pending file sorting before the highest applied file.
	highestApplied := ""
	for name := range applied {
		if name > highestApplied {
			highestApplied = name
		}
	}

	var ran []string
	for _, name := range names {
		if _, done := applied[name]; done {
			continue
		}
		if highestApplied != "" && name < highestApplied {
			return ran, fmt.Errorf("%w: %s sorts before the already-applied %s", ErrOutOfOrder, name, highestApplied)
		}
		if err := applyOne(ctx, db, name, onDisk[name]); err != nil {
			return ran, err
		}
		ran = append(ran, name)
	}
	return ran, nil
}

func applyOne(ctx context.Context, db *sql.DB, name string, body []byte) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("schema: begin %s: %w", name, err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, string(body)); err != nil {
		return fmt.Errorf("schema: apply %s: %w", name, err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO schema_applied (filename, checksum) VALUES ($1, $2)`,
		name, checksum(body)); err != nil {
		return fmt.Errorf("schema: record %s: %w", name, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("schema: commit %s: %w", name, err)
	}
	return nil
}

// History returns the tracking table, oldest first: which schema files were applied, and
// since when.
func History(ctx context.Context, db *sql.DB) ([]Applied, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT filename, checksum, applied_at::text FROM schema_applied ORDER BY filename`)
	if err != nil {
		return nil, fmt.Errorf("schema: history: %w", err)
	}
	defer rows.Close()
	var out []Applied
	for rows.Next() {
		var a Applied
		if err := rows.Scan(&a.Filename, &a.Checksum, &a.AppliedAt); err != nil {
			return nil, fmt.Errorf("schema: history: %w", err)
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// Expected returns the highest migration file name embedded in this binary.
//
// A binary expects the database to have reached the last migration it carries. Versions
// compare as byte strings: every file name starts with a four-digit number, so string
// order is number order up to 9999.
func Expected() string {
	entries, err := fs.ReadDir(files, "sql")
	if err != nil {
		return ""
	}
	highest := ""
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		if e.Name() > highest {
			highest = e.Name()
		}
	}
	return highest
}

// Recorded returns the highest file name schema_applied records, or "" when the
// table does not exist or holds no row. It writes nothing.
func Recorded(ctx context.Context, db *sql.DB) (string, error) {
	var table sql.NullString
	if err := db.QueryRowContext(ctx, `SELECT to_regclass('schema_applied')::text`).Scan(&table); err != nil {
		return "", fmt.Errorf("schema: recorded: %w", err)
	}
	if !table.Valid {
		return "", nil
	}
	var highest sql.NullString
	if err := db.QueryRowContext(ctx, `SELECT max(filename COLLATE "C") FROM schema_applied`).Scan(&highest); err != nil {
		return "", fmt.Errorf("schema: recorded: %w", err)
	}
	return highest.String, nil
}

func readApplied(ctx context.Context, db *sql.DB) (map[string]string, error) {
	rows, err := db.QueryContext(ctx, `SELECT filename, checksum FROM schema_applied`)
	if err != nil {
		return nil, fmt.Errorf("schema: read applied: %w", err)
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var name, sum string
		if err := rows.Scan(&name, &sum); err != nil {
			return nil, fmt.Errorf("schema: read applied: %w", err)
		}
		out[name] = sum
	}
	return out, rows.Err()
}

func readAll(source fs.FS, dir string) (map[string][]byte, error) {
	entries, err := fs.ReadDir(source, dir)
	if err != nil {
		return nil, fmt.Errorf("schema: read %s: %w", dir, err)
	}
	out := map[string][]byte{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		body, err := fs.ReadFile(source, dir+"/"+e.Name())
		if err != nil {
			return nil, fmt.Errorf("schema: read %s: %w", e.Name(), err)
		}
		out[e.Name()] = body
	}
	return out, nil
}

func checksum(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
