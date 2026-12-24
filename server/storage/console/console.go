// Package console is the console role's typed store. It appends to a log only through the
// definer function the console role holds EXECUTE on, and it reads and adds revisions and
// their files (revision.go). It removes nothing, and of what is written it changes a
// revision's status and commit alone (publish.go): the role holds no privilege to do more.
package console

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
)

// ErrAppend is returned, wrapped with the database's SQLSTATE and never its message, when
// an append fails.
var ErrAppend = errors.New("console: the append failed")

// Store is the console role's typed store.
type Store struct{ db *sql.DB }

// New returns a store over db, the console role's pool.
func New(db *sql.DB) *Store { return &Store{db: db} }

// PackLoaded appends the pack_loaded instance event: no pseudonym and no session, the
// pack's version and the SHA-256 of its manifest. The append holds the event log's lock
// until commit, so it runs alone in one short transaction.
//
// It is not idempotent. A commit whose reply is lost returns an error though the row is
// written, and a caller that tries again then writes a second row for one start. That is
// accepted: the log records that the pack was loaded, and two rows say nothing false.
func (s *Store) PackLoaded(ctx context.Context, version, hash string) error {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return appendErr(err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx,
		`SELECT append_event_log(NULL, NULL, 'pack_loaded', NULL, $1, NULL, $2)`, version, hash); err != nil {
		return appendErr(err)
	}
	if err := tx.Commit(); err != nil {
		return appendErr(err)
	}
	return nil
}

// appendErr keeps the SQLSTATE and drops the driver's message, which can quote a value.
func appendErr(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		return fmt.Errorf("%w (SQLSTATE %s)", ErrAppend, pg.Code)
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%w: %w", ErrAppend, err)
	}
	return ErrAppend
}
