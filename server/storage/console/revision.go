package console

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"mentor.example/server/core"
)

var (
	// ErrParentTaken is returned, wrapped, when a draft's parent already has a child, or the
	// same draft is already stored: another save landed first. Nothing was stored.
	ErrParentTaken = errors.New("console: the parent revision already has a child")

	// ErrRevision is returned, wrapped with the database's SQLSTATE and never its message,
	// for every other failure to read or store a revision.
	ErrRevision = errors.New("console: the revision store failed")
)

// Head is the newest revision: the one no other names as its parent. The zero Head is an
// instance with no revision.
type Head struct {
	RevisionID  string
	ContentHash string
	Files       []core.SnapshotFile
	Bodies      map[string][]byte // the bodies of the paths the caller named, by path
}

// Head returns the head, with every file's path and hash, and the bodies of the named paths
// it holds. A revision's rows never change once written, so the two reads agree.
func (s *Store) Head(ctx context.Context, bodies []string) (Head, error) {
	h := Head{Bodies: map[string][]byte{}}
	err := s.db.QueryRowContext(ctx,
		`SELECT r.revision_id, r.content_hash FROM revision r
		 WHERE NOT EXISTS (SELECT 1 FROM revision c WHERE c.parent_id = r.revision_id)`).Scan(&h.RevisionID, &h.ContentHash)
	if errors.Is(err, sql.ErrNoRows) {
		return h, nil
	}
	if err != nil {
		return Head{}, revisionErr(err)
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT path, sha256, CASE WHEN path = ANY($2) THEN body END FROM content_file WHERE revision_id = $1 ORDER BY path COLLATE "C"`,
		h.RevisionID, made(bodies))
	if err != nil {
		return Head{}, revisionErr(err)
	}
	defer rows.Close()
	for rows.Next() {
		var f core.SnapshotFile
		var body []byte
		if err := rows.Scan(&f.Path, &f.SHA256, &body); err != nil {
			return Head{}, revisionErr(err)
		}
		h.Files = append(h.Files, f)
		if body != nil {
			h.Bodies[f.Path] = body
		}
	}
	if err := rows.Err(); err != nil {
		return Head{}, revisionErr(err)
	}
	return h, nil
}

// HeadFile returns the head's file at one of the named paths, with the path it is at. No
// such file, or no revision, is an empty path and no error.
func (s *Store) HeadFile(ctx context.Context, paths []string) (string, []byte, error) {
	var path string
	var body []byte
	err := s.db.QueryRowContext(ctx,
		`SELECT f.path, f.body FROM content_file f JOIN revision r ON r.revision_id = f.revision_id
		 WHERE f.path = ANY($1) AND NOT EXISTS (SELECT 1 FROM revision c WHERE c.parent_id = r.revision_id)`,
		made(paths)).Scan(&path, &body)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, nil
	}
	if err != nil {
		return "", nil, revisionErr(err)
	}
	return path, body, nil
}

// File is one file a save writes.
type File struct {
	core.SnapshotFile
	Body []byte
}

// Draft is one save: the revision's row, the files it writes, and the paths of its parent's
// that it does not carry on.
type Draft struct {
	RevisionID  string
	ParentID    string // empty for the first revision
	Author      string
	ChangeKind  string
	ContentHash string
	Checks      []byte
	CreatedAt   time.Time
	Written     []File
	NotCarried  []string // every path written, a cleared file's, and an image slot's other
}

// SaveDraft stores one revision and its whole snapshot in one transaction: the row, the
// files this save writes, and every other file of the parent, copied inside the database.
// The row is born a draft and names no commit.
func (s *Store) SaveDraft(ctx context.Context, d Draft) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return revisionErr(err)
	}
	defer tx.Rollback()
	parent := sql.NullString{String: d.ParentID, Valid: d.ParentID != ""}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO revision (revision_id, parent_id, author, change_kind, content_hash, checks, commit_sha, status, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, NULL, 'draft', $7)`,
		d.RevisionID, parent, d.Author, d.ChangeKind, d.ContentHash, string(d.Checks), d.CreatedAt); err != nil {
		return revisionErr(err)
	}
	for _, f := range d.Written {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO content_file (revision_id, path, body, sha256) VALUES ($1, $2, $3, $4)`,
			d.RevisionID, f.Path, f.Body, f.SHA256); err != nil {
			return revisionErr(err)
		}
	}
	if parent.Valid {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO content_file (revision_id, path, body, sha256)
			 SELECT $1, path, body, sha256 FROM content_file WHERE revision_id = $2 AND path <> ALL($3)`,
			d.RevisionID, d.ParentID, made(d.NotCarried)); err != nil {
			return revisionErr(err)
		}
	}
	if err := tx.Commit(); err != nil {
		return revisionErr(err)
	}
	return nil
}

// made returns list, or an empty slice for nil: a nil slice is a NULL array, and no path
// compares as unlike a NULL, so nothing would be carried.
func made(list []string) []string {
	if list == nil {
		return []string{}
	}
	return list
}

// uniqueViolation is the SQLSTATE of a row a unique key refuses.
const uniqueViolation = "23505"

// revisionErr keeps the SQLSTATE and drops the driver's message, which can quote a value. A
// unique violation on revision is another save on the same parent, or this one sent twice;
// one on a file table is the store's own fault.
func revisionErr(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		if pg.Code == uniqueViolation && pg.TableName == "revision" {
			return fmt.Errorf("%w (SQLSTATE %s)", ErrParentTaken, pg.Code)
		}
		return fmt.Errorf("%w (SQLSTATE %s)", ErrRevision, pg.Code)
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%w: %w", ErrRevision, err)
	}
	return ErrRevision
}
