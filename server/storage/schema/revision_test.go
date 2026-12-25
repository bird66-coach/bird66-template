package schema

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"mentor.example/server/storage/dbtest"
)

const testAuthor = "operator:abcdefghijklmnopqrstuvwxyz"

func hashOf(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// TestTheRevisionVocabularyIsHeld tries each CHECK, the unique key and the foreign keys of
// 0005, each by its name. The guard answers before a CHECK, so the status's own CHECK is
// reached only with the guard disabled, inside a transaction that is rolled back.
func TestTheRevisionVocabularyIsHeld(t *testing.T) {
	db := dbtest.Open(t)
	ctx := context.Background()
	if _, err := Apply(ctx, db); err != nil {
		t.Fatalf("Apply: %v", err)
	}

	type revision struct {
		id, author, kind, hash, status string
		parent                         any
	}
	good := func(id string, parent any) revision {
		return revision{hashOf(id), testAuthor, "content", hashOf("content"), "draft", parent}
	}
	insert := func(tx *sql.Tx, r revision) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO revision (revision_id, parent_id, author, change_kind, content_hash, status, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, '2026-12-25T00:00:00Z')`, r.id, r.parent, r.author, r.kind, r.hash, r.status)
		return err
	}
	file := func(tx *sql.Tx, table, id, path, sum string) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO `+table+` (revision_id, path, body, sha256) VALUES ($1, $2, 'x', $3)`, id, path, sum)
		return err
	}
	// refused runs try under a savepoint and requires the named constraint's refusal.
	refused := func(t *testing.T, tx *sql.Tx, what, constraint string, try func() error) {
		t.Helper()
		if _, err := tx.ExecContext(ctx, `SAVEPOINT s`); err != nil {
			t.Fatal(err)
		}
		err := try()
		var pg *pgconn.PgError
		if !errors.As(err, &pg) || pg.ConstraintName != constraint {
			t.Errorf("%s: %v, want a refusal by %s", what, err, constraint)
		}
		if _, err := tx.ExecContext(ctx, `ROLLBACK TO SAVEPOINT s`); err != nil {
			t.Fatal(err)
		}
	}

	for _, mode := range []string{"origin", "replica"} {
		t.Run(mode, func(t *testing.T) {
			tx, err := db.BeginTx(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = tx.Rollback() }()
			if _, err := tx.ExecContext(ctx, `SET LOCAL session_replication_role = `+mode); err != nil {
				t.Fatal(err)
			}
			first, second := good("first", nil), good("second", hashOf("first"))
			for _, r := range []revision{first, second} {
				if err := insert(tx, r); err != nil {
					t.Fatalf("a good row was refused: %v", err)
				}
			}

			for _, c := range []struct {
				what, constraint string
				change           func(*revision)
			}{
				{"an identifier in upper case", "revision_revision_id_bound", func(r *revision) { r.id = strings.ToUpper(r.id) }},
				{"a short identifier", "revision_revision_id_bound", func(r *revision) { r.id = r.id[:63] }},
				{"a parent that is no hash", "revision_parent_id_bound", func(r *revision) { r.parent = "first" }},
				{"a row that names itself as parent", "revision_parent_id_bound", func(r *revision) { r.parent = r.id }},
				{"an address for an author", "revision_author_bound", func(r *revision) { r.author = "operator:someone@mentor.example" }},
				{"a role alone for an author", "revision_author_bound", func(r *revision) { r.author = "operator" }},
				{"another role for an author", "revision_author_bound", func(r *revision) { r.author = "member:abcdefghijklmnopqrstuvwxyz" }},
				{"an author with more after it", "revision_author_bound", func(r *revision) { r.author = testAuthor + "a" }},
				{"a change kind outside the four", "revision_change_kind_bound", func(r *revision) { r.kind = "branding" }},
				{"a content hash that is none", "revision_content_hash_bound", func(r *revision) { r.hash = "none" }},
			} {
				refused(t, tx, c.what, c.constraint, func() error {
					r := good("third", hashOf("second"))
					c.change(&r)
					return insert(tx, r)
				})
			}
			refused(t, tx, "a status outside the four", "revision_status_bound", func() error {
				if _, err := tx.ExecContext(ctx, `ALTER TABLE revision DISABLE TRIGGER guard`); err != nil {
					return err
				}
				// With a commit, which 0007's CHECK asks of every row that is no draft.
				_, err := tx.ExecContext(ctx, `INSERT INTO revision (revision_id, parent_id, author, change_kind, content_hash, status, commit_sha, created_at)
					VALUES ($1, $2, $3, 'content', $1, 'live', $4, now())`, hashOf("third"), second.id, testAuthor, strings.Repeat("c", 40))
				return err
			})

			// A history is one line.
			refused(t, tx, "a second child of one parent", "revision_parent_id_key", func() error {
				return insert(tx, good("third", hashOf("first")))
			})
			refused(t, tx, "a second first revision", "revision_parent_id_key", func() error {
				return insert(tx, good("third", nil))
			})

			// A file's path and hash.
			for _, path := range []string{"", "/a", "a/", "a//b", "A.txt", "a b", "..", "../a", "a/../b", "./a", "a/.", "a\\b", "a\n", "é", strings.Repeat("a", 201)} {
				refused(t, tx, "the path "+path, "content_file_path_bound", func() error {
					return file(tx, "content_file", first.id, path, hashOf("x"))
				})
			}
			refused(t, tx, "a file hash that is none", "content_file_sha256_bound", func() error {
				return file(tx, "content_file", first.id, "a.txt", "none")
			})
			for _, path := range []string{"intended-purpose.txt", "branding/business.json", "a_b/..c", strings.Repeat("a", 200)} {
				if err := file(tx, "content_file", first.id, path, hashOf("x")); err != nil {
					t.Fatalf("the path %q was refused: %v", path, err)
				}
			}

			if mode == "replica" {
				return // a foreign key's own triggers do not fire here: see 0005's story
			}
			refused(t, tx, "a parent that is not there", "revision_parent_id_fkey", func() error {
				return insert(tx, good("third", hashOf("nowhere")))
			})
			for _, table := range []string{"content_file", "configuration_file", "processor_terms_file", "overlay_file"} {
				path := "configuration/a.json" // which every table's own bound takes but the two below
				switch table {
				case "overlay_file":
					path = "overlays/a.json"
				case "processor_terms_file":
					path = "processor-terms/a.json"
				}
				refused(t, tx, "a file of no revision in "+table, table+"_revision_id_fkey", func() error {
					return file(tx, table, hashOf("nowhere"), path, hashOf("x"))
				})
			}
		})
	}
}

// TestTheConfigurationVocabularyIsHeld tries the two CHECKs of 0006, each by its name.
func TestTheConfigurationVocabularyIsHeld(t *testing.T) {
	vocabularyIsHeld(t, "configuration_file", "configuration", []string{
		"processor-terms/records.json", "configurations/a.json", "a/configuration/b.json", "/configuration/a.json",
	})
}

// TestTheProcessorTermsVocabularyIsHeld tries the two CHECKs of 0008, each by its name.
func TestTheProcessorTermsVocabularyIsHeld(t *testing.T) {
	vocabularyIsHeld(t, "processor_terms_file", "processor-terms", []string{
		"configuration/profile.json", "processor/a.json", "processor-term/a.json", "processor-terms-2/a.json",
		"a/processor-terms/b.json", "/processor-terms/a.json",
	})
}

// vocabularyIsHeld tries a file table's two CHECKs: a path outside its first segment, the
// strays among them, or of no path's form, and a hash that is none.
func vocabularyIsHeld(t *testing.T, table, first string, strays []string) {
	t.Helper()
	db := dbtest.Open(t)
	ctx := context.Background()
	if _, err := Apply(ctx, db); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	id := hashOf("first")
	if _, err := db.ExecContext(ctx, `INSERT INTO revision (revision_id, author, change_kind, content_hash, status, created_at)
		VALUES ($1, $2, 'configuration', $1, 'draft', '2026-12-25T00:00:00Z')`, id, testAuthor); err != nil {
		t.Fatal(err)
	}
	insert := func(path, sum string) error {
		_, err := db.ExecContext(ctx, `INSERT INTO `+table+` (revision_id, path, body, sha256) VALUES ($1, $2, 'x', $3)`, id, path, sum)
		return err
	}
	refused := func(what, constraint string, err error) {
		t.Helper()
		var pg *pgconn.PgError
		if !errors.As(err, &pg) || pg.ConstraintName != constraint {
			t.Errorf("%s: %v, want a refusal by %s", what, err, constraint)
		}
	}
	under := first + "/"
	for _, path := range append([]string{
		"", "branding/business.json", "profile.json",
		first, under, under + "/a", under + "a/", under + "A.json", under + "a b", under + "..", under + "../a", under + "./a",
		under + "a\n", under + "é", under + strings.Repeat("a", 201-len(under)),
	}, strays...) {
		refused("the path "+path, table+"_path_bound", insert(path, hashOf("x")))
	}
	for name, sum := range map[string]string{"no hash": "none", "upper case": strings.ToUpper(hashOf("x")), "a short one": hashOf("x")[:63]} {
		refused(name, table+"_sha256_bound", insert(under+"a.json", sum))
	}
	for _, path := range []string{under + "profile.json", under + "a_b/..c", under + strings.Repeat("a", 200-len(under))} {
		if err := insert(path, hashOf("x")); err != nil {
			t.Errorf("the path %q was refused: %v", path, err)
		}
	}
}

// TestTheOverlayVocabularyIsHeld tries the two CHECKs of 0009, each by its name.
func TestTheOverlayVocabularyIsHeld(t *testing.T) {
	db := dbtest.Open(t)
	ctx := context.Background()
	if _, err := Apply(ctx, db); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	id := hashOf("first")
	if _, err := db.ExecContext(ctx, `INSERT INTO revision (revision_id, author, change_kind, content_hash, status, created_at)
		VALUES ($1, $2, 'overlay', $1, 'draft', '2026-12-25T00:00:00Z')`, id, testAuthor); err != nil {
		t.Fatal(err)
	}
	insert := func(path, sum string) error {
		_, err := db.ExecContext(ctx, `INSERT INTO overlay_file (revision_id, path, body, sha256) VALUES ($1, $2, 'x', $3)`, id, path, sum)
		return err
	}
	refused := func(what, constraint string, err error) {
		t.Helper()
		var pg *pgconn.PgError
		if !errors.As(err, &pg) || pg.ConstraintName != constraint {
			t.Errorf("%s: %v, want a refusal by %s", what, err, constraint)
		}
	}
	const under = "overlays/"
	for _, path := range []string{
		"", "branding/business.json", "resources.json", "configuration/a.json", "overlay/a.json", "a/overlays/b.json", "/overlays/a.json",
		"overlays", under, under + "/a", under + "a/", under + "A.json", under + "a b", under + "..", under + "../a", under + "./a",
		under + "a\n", under + "é", under + strings.Repeat("a", 192),
	} {
		refused("the path "+path, "overlay_file_path_bound", insert(path, hashOf("x")))
	}
	for name, sum := range map[string]string{"no hash": "none", "upper case": strings.ToUpper(hashOf("x")), "a short one": hashOf("x")[:63]} {
		refused(name, "overlay_file_sha256_bound", insert(under+"a.json", sum))
	}
	for _, path := range []string{under + "resources.json", under + "a_b/..c", under + strings.Repeat("a", 191)} {
		if err := insert(path, hashOf("x")); err != nil {
			t.Errorf("the path %q was refused: %v", path, err)
		}
	}
}
