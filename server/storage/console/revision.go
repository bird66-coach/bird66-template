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

// A snapshot stands in three tables: the content files in content_file, the configuration
// files in configuration_file, the overlay files in overlay_file, the processor terms records
// in processor_terms_file. Every read and every save here covers all four, or a file would
// leave the snapshot with nothing to say so.

// Head returns the head, with every file's path and hash, and the bodies of the named paths
// it holds. A revision's rows never change once written, so the reads agree.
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
		`SELECT path, sha256, body FROM (
			SELECT path, sha256, CASE WHEN path = ANY($2) THEN body END AS body FROM content_file WHERE revision_id = $1
			UNION ALL
			SELECT path, sha256, CASE WHEN path = ANY($2) THEN body END FROM configuration_file WHERE revision_id = $1
			UNION ALL
			SELECT path, sha256, CASE WHEN path = ANY($2) THEN body END FROM overlay_file WHERE revision_id = $1
			UNION ALL
			SELECT path, sha256, CASE WHEN path = ANY($2) THEN body END FROM processor_terms_file WHERE revision_id = $1
		 ) f ORDER BY path COLLATE "C"`,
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
		if n := len(h.Files); n > 0 && h.Files[n-1].Path == f.Path {
			return Head{}, twice(f.Path)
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

// twice is the error for a path that stands in two file tables of one revision. Nothing
// writes such a snapshot; one that is there cannot be read whole, so it is not read at all.
func twice(path string) error {
	return fmt.Errorf("%w: a path in two file tables: %s", ErrRevision, path)
}

// Files returns every file of a revision, by path: its whole snapshot, bodies and all. A
// revision that is not there has none. A path met in two tables is an error, as it is in
// Head: the database keeps every other path out of configuration_file (0006),
// processor_terms_file (0008) and overlay_file (0009) and nothing out of content_file, so
// this is where a stray would show.
func (s *Store) Files(ctx context.Context, revisionID string) (map[string][]byte, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT path, body FROM content_file WHERE revision_id = $1
		 UNION ALL
		 SELECT path, body FROM configuration_file WHERE revision_id = $1
		 UNION ALL
		 SELECT path, body FROM overlay_file WHERE revision_id = $1
		 UNION ALL
		 SELECT path, body FROM processor_terms_file WHERE revision_id = $1`, revisionID)
	if err != nil {
		return nil, revisionErr(err)
	}
	defer rows.Close()
	out := map[string][]byte{}
	for rows.Next() {
		var path string
		var body []byte
		if err := rows.Scan(&path, &body); err != nil {
			return nil, revisionErr(err)
		}
		if _, seen := out[path]; seen {
			return nil, twice(path)
		}
		out[path] = body
	}
	if err := rows.Err(); err != nil {
		return nil, revisionErr(err)
	}
	return out, nil
}

// Document is one knowledge document's file as a list of them needs it: its path, how many
// bytes it is, and its opening, which holds its name.
type Document struct {
	Path    string
	Size    int
	Opening []byte
}

// Documents returns a revision's knowledge documents, by path, without their texts: the
// longest document name is 480 bytes.
func (s *Store) Documents(ctx context.Context, revisionID string) ([]Document, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT path, octet_length(body), substring(body FROM 1 FOR 512) FROM content_file
		 WHERE revision_id = $1 AND starts_with(path, 'knowledge/') ORDER BY path COLLATE "C"`, revisionID)
	if err != nil {
		return nil, revisionErr(err)
	}
	defer rows.Close()
	var out []Document
	for rows.Next() {
		var d Document
		if err := rows.Scan(&d.Path, &d.Size, &d.Opening); err != nil {
			return nil, revisionErr(err)
		}
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		return nil, revisionErr(err)
	}
	return out, nil
}

// HeadFile returns the head's content file at one of the named paths, with the path it is
// at. No such file, or no revision, is an empty path and no error.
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

// File is one file a save writes, and the file table it goes to: core.TableContent,
// core.TableConfiguration, core.TableOverlay or core.TableProcessorTerms.
type File struct {
	core.SnapshotFile
	Table string
	Body  []byte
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

	// OptionChange appends an option_change event that names the revision, with the save or
	// not at all.
	OptionChange bool
}

// SaveDraft stores one revision and its whole snapshot in one transaction: the row, the
// files this save writes, and every other file of the parent in any of the tables, copied
// inside the database. The row is born a draft and names no commit. The event of a changed
// option is appended last, because the append holds the event log's lock until the commit,
// and the log takes a row under READ COMMITTED alone.
func (s *Store) SaveDraft(ctx context.Context, d Draft) error {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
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
		switch f.Table {
		case core.TableContent:
			_, err = tx.ExecContext(ctx,
				`INSERT INTO content_file (revision_id, path, body, sha256) VALUES ($1, $2, $3, $4)`,
				d.RevisionID, f.Path, f.Body, f.SHA256)
		case core.TableConfiguration:
			_, err = tx.ExecContext(ctx,
				`INSERT INTO configuration_file (revision_id, path, body, sha256) VALUES ($1, $2, $3, $4)`,
				d.RevisionID, f.Path, f.Body, f.SHA256)
		case core.TableOverlay:
			_, err = tx.ExecContext(ctx,
				`INSERT INTO overlay_file (revision_id, path, body, sha256) VALUES ($1, $2, $3, $4)`,
				d.RevisionID, f.Path, f.Body, f.SHA256)
		case core.TableProcessorTerms:
			_, err = tx.ExecContext(ctx,
				`INSERT INTO processor_terms_file (revision_id, path, body, sha256) VALUES ($1, $2, $3, $4)`,
				d.RevisionID, f.Path, f.Body, f.SHA256)
		default:
			return fmt.Errorf("%w: a file with no table", ErrRevision)
		}
		if err != nil {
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
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO configuration_file (revision_id, path, body, sha256)
			 SELECT $1, path, body, sha256 FROM configuration_file WHERE revision_id = $2 AND path <> ALL($3)`,
			d.RevisionID, d.ParentID, made(d.NotCarried)); err != nil {
			return revisionErr(err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO overlay_file (revision_id, path, body, sha256)
			 SELECT $1, path, body, sha256 FROM overlay_file WHERE revision_id = $2 AND path <> ALL($3)`,
			d.RevisionID, d.ParentID, made(d.NotCarried)); err != nil {
			return revisionErr(err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO processor_terms_file (revision_id, path, body, sha256)
			 SELECT $1, path, body, sha256 FROM processor_terms_file WHERE revision_id = $2 AND path <> ALL($3)`,
			d.RevisionID, d.ParentID, made(d.NotCarried)); err != nil {
			return revisionErr(err)
		}
	}
	if d.OptionChange {
		if _, err := tx.ExecContext(ctx, `SELECT append_event_log(NULL, NULL, 'option_change', NULL, $1, NULL, NULL)`, d.RevisionID); err != nil {
			return appendErr(err)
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
