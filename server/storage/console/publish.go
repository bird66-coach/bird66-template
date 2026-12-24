package console

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"mentor.example/server/core"
)

// What publishing reads and changes (Story 3.4). A revision's status and commit are the only
// columns that move, by the guard of migration 0007 and by the role's own grant.

// The stored words of a revision's status.
const (
	StatusDraft      = "draft"
	StatusPublishing = "publishing"
	StatusPassed     = "passed"
	StatusFailed     = "failed"
)

// ErrStatus is returned by Move and Pass when the revision is not at the status the caller
// read: nothing was changed.
var ErrStatus = errors.New("console: the revision is not at that status")

// Row is one revision's row, and its place in the history: the first revision is 1.
type Row struct {
	Position    int
	RevisionID  string
	ParentID    string // empty for the first revision
	Author      string
	ChangeKind  string
	ContentHash string
	Checks      []byte
	Commit      string // empty for a draft
	Status      string
	CreatedAt   time.Time
}

// The history has its own order: from the first revision along each one's only child. The
// time a row holds is the instance's clock's and orders nothing. The three readings below
// walk it by the same words, each written whole where it runs, so that the seam check can
// read which tables it names.

func (r *Row) fields() []any {
	return []any{&r.Position, &r.RevisionID, &r.ParentID, &r.Author, &r.ChangeKind, &r.ContentHash, &r.Checks, &r.Commit, &r.Status, &r.CreatedAt}
}

// allRows reads what a query answered and closes it.
func allRows(rows *sql.Rows, err error) ([]Row, error) {
	if err != nil {
		return nil, revisionErr(err)
	}
	defer rows.Close()
	var out []Row
	for rows.Next() {
		var r Row
		if err := rows.Scan(r.fields()...); err != nil {
			return nil, revisionErr(err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, revisionErr(err)
	}
	return out, nil
}

// Standing is what publishing turns on, newest first: the head, whatever its status, and
// every revision that was ever published.
func (s *Store) Standing(ctx context.Context) ([]Row, error) {
	return allRows(s.db.QueryContext(ctx,
		`WITH RECURSIVE line AS (
			SELECT revision_id, 1 AS n FROM revision WHERE parent_id IS NULL
			UNION ALL
			SELECT r.revision_id, line.n + 1 FROM revision r, line WHERE r.parent_id = line.revision_id
		)
		SELECT line.n, r.revision_id, coalesce(r.parent_id, ''), r.author, r.change_kind, r.content_hash,
			coalesce(r.checks, ''), coalesce(r.commit_sha, ''), r.status, r.created_at
		FROM revision r, line
		WHERE r.revision_id = line.revision_id
			AND (r.status <> 'draft' OR NOT EXISTS (SELECT 1 FROM revision c WHERE c.parent_id = r.revision_id))
		ORDER BY line.n DESC`))
}

// History is the newest revisions, at most limit of them, newest first. The first one's
// Position is how many there are.
func (s *Store) History(ctx context.Context, limit int) ([]Row, error) {
	return allRows(s.db.QueryContext(ctx,
		`WITH RECURSIVE line AS (
			SELECT revision_id, 1 AS n FROM revision WHERE parent_id IS NULL
			UNION ALL
			SELECT r.revision_id, line.n + 1 FROM revision r, line WHERE r.parent_id = line.revision_id
		)
		SELECT line.n, r.revision_id, coalesce(r.parent_id, ''), r.author, r.change_kind, r.content_hash,
			coalesce(r.checks, ''), coalesce(r.commit_sha, ''), r.status, r.created_at
		FROM revision r, line
		WHERE r.revision_id = line.revision_id
		ORDER BY line.n DESC LIMIT $1`, limit))
}

// EachRevision calls each with every revision, oldest first, and the path and hash of each
// of its files, from the three file tables. The rows are read as they are handed on, from one statement and so from one
// moment. An error of each ends the reading and is returned as it is.
func (s *Store) EachRevision(ctx context.Context, each func(Row, []core.SnapshotFile) error) error {
	rows, err := s.db.QueryContext(ctx,
		`WITH RECURSIVE line AS (
			SELECT revision_id, 1 AS n FROM revision WHERE parent_id IS NULL
			UNION ALL
			SELECT r.revision_id, line.n + 1 FROM revision r, line WHERE r.parent_id = line.revision_id
		)
		SELECT line.n, r.revision_id, coalesce(r.parent_id, ''), r.author, r.change_kind, r.content_hash,
			coalesce(r.checks, ''), coalesce(r.commit_sha, ''), r.status, r.created_at,
			coalesce((SELECT json_agg(json_build_object('path', f.path, 'sha256', f.sha256) ORDER BY f.path COLLATE "C") FROM (
				SELECT path, sha256 FROM content_file WHERE revision_id = r.revision_id
				UNION ALL
				SELECT path, sha256 FROM configuration_file WHERE revision_id = r.revision_id
				UNION ALL
				SELECT path, sha256 FROM overlay_file WHERE revision_id = r.revision_id
				UNION ALL
				SELECT path, sha256 FROM processor_terms_file WHERE revision_id = r.revision_id
			) f), '[]')
		FROM revision r, line
		WHERE r.revision_id = line.revision_id
		ORDER BY line.n`)
	if err != nil {
		return revisionErr(err)
	}
	defer rows.Close()
	for rows.Next() {
		var r Row
		var list []byte
		if err := rows.Scan(append(r.fields(), &list)...); err != nil {
			return revisionErr(err)
		}
		var files []core.SnapshotFile
		if err := json.Unmarshal(list, &files); err != nil {
			return ErrRevision
		}
		if err := each(r, files); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return revisionErr(err)
	}
	return nil
}

// Snapshot returns one revision with the bytes of its files, from the three file tables, as
// they are stored: the caller verifies them. A path met in two tables is an error, as it is
// in Head.
func (s *Store) Snapshot(ctx context.Context, id string) (core.Snapshot, error) {
	out := core.Snapshot{RevisionID: id, Bodies: map[string][]byte{}}
	if err := s.db.QueryRowContext(ctx, `SELECT coalesce(parent_id, ''), content_hash FROM revision WHERE revision_id = $1`, id).
		Scan(&out.ParentID, &out.ContentHash); err != nil {
		return core.Snapshot{}, revisionErr(err)
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT path, sha256, body FROM (
			SELECT path, sha256, body FROM content_file WHERE revision_id = $1
			UNION ALL
			SELECT path, sha256, body FROM configuration_file WHERE revision_id = $1
			UNION ALL
			SELECT path, sha256, body FROM overlay_file WHERE revision_id = $1
			UNION ALL
			SELECT path, sha256, body FROM processor_terms_file WHERE revision_id = $1
		 ) f ORDER BY path COLLATE "C"`, id)
	if err != nil {
		return core.Snapshot{}, revisionErr(err)
	}
	defer rows.Close()
	for rows.Next() {
		var f core.SnapshotFile
		var body []byte
		if err := rows.Scan(&f.Path, &f.SHA256, &body); err != nil {
			return core.Snapshot{}, revisionErr(err)
		}
		if _, seen := out.Bodies[f.Path]; seen {
			return core.Snapshot{}, twice(f.Path)
		}
		out.Files = append(out.Files, f)
		out.Bodies[f.Path] = body
	}
	if err := rows.Err(); err != nil {
		return core.Snapshot{}, revisionErr(err)
	}
	return out, nil
}

// Move takes a revision from one status to another. commit is the commit it is published
// as, for a move to publishing; for any other the row's own stays, but for a move back to a
// draft, which names none.
func (s *Store) Move(ctx context.Context, id, from, to, commit string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE revision SET status = $3,
		commit_sha = CASE $3 WHEN 'publishing' THEN $4 WHEN 'draft' THEN NULL ELSE commit_sha END
		WHERE revision_id = $1 AND status = $2`, id, from, to, commit)
	return movedOne(res, err)
}

func movedOne(res sql.Result, err error) error {
	if err != nil {
		return revisionErr(err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return revisionErr(err)
	} else if n != 1 {
		return ErrStatus
	}
	return nil
}

// Passed is a revision that passed: the status it is at now, and, when it is about to be
// served, the assembled prompt hash and the pack's hash. An empty prompt hash writes no
// event.
type Passed struct {
	RevisionID string
	From       string
	PromptHash string
	PackHash   string
}

// Pass moves a revision to passed and appends its revision_served event, in one transaction:
// both or neither. A row already passed is not touched, since the guard refuses any update
// of one, and a pair of revision and prompt hash the log already holds is not written again.
// The append is last, because it holds the event log's lock until the commit.
func (s *Store) Pass(ctx context.Context, p Passed) error {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return revisionErr(err)
	}
	defer tx.Rollback()
	for _, arrow := range [][2]string{{StatusFailed, StatusPublishing}, {StatusPublishing, StatusPassed}} {
		if p.From == StatusPassed || p.From == StatusPublishing && arrow[0] == StatusFailed {
			continue
		}
		res, err := tx.ExecContext(ctx, `UPDATE revision SET status = $3 WHERE revision_id = $1 AND status = $2`, p.RevisionID, arrow[0], arrow[1])
		if err := movedOne(res, err); err != nil {
			return err
		}
	}
	if p.PromptHash != "" {
		var served bool
		if err := tx.QueryRowContext(ctx, `SELECT revision_was_served(revision_id, $2) FROM revision WHERE revision_id = $1`,
			p.RevisionID, p.PromptHash).Scan(&served); err != nil {
			return revisionErr(err)
		}
		if !served {
			if _, err := tx.ExecContext(ctx, `SELECT append_event_log(NULL, NULL, 'revision_served', NULL, $1, $2, $3)`,
				p.RevisionID, p.PromptHash, p.PackHash); err != nil {
				return appendErr(err)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", revisionErr(err))
	}
	return nil
}

// WasServed reports whether the log holds the revision served under that prompt hash.
func (s *Store) WasServed(ctx context.Context, id, promptHash string) (bool, error) {
	var served bool
	if err := s.db.QueryRowContext(ctx, `SELECT revision_was_served(revision_id, $2) FROM revision WHERE revision_id = $1`,
		id, promptHash).Scan(&served); err != nil {
		return false, revisionErr(err)
	}
	return served, nil
}
