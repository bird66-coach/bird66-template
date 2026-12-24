package isolationgate

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"

	"mentor.example/server/storage/roles"
)

// The revision tables' triggers, tried in a database the real migrator made. Every refusal
// is read by its message: a test that asked only for an error would pass on a foreign
// key's, or a typing mistake's, with the trigger gone.

const (
	immutable    = "revision is immutable except status and commit"
	bornDraft    = "revision is born draft"
	noTransition = "revision status transition refused"
)

var fileTables = []string{"content_file", "configuration_file", "processor_terms_file", "overlay_file"}

var statuses = []string{"draft", "publishing", "passed", "failed"}

// arrows are the five transitions a status may make.
var arrows = map[[2]string]bool{
	{"draft", "publishing"}:  true,
	{"publishing", "passed"}: true,
	{"publishing", "failed"}: true,
	{"publishing", "draft"}:  true,
	{"failed", "publishing"}: true,
}

// pathTo is how a row born a draft reaches each status.
var pathTo = map[string][]string{
	"draft":      nil,
	"publishing": {"publishing"},
	"passed":     {"publishing", "passed"},
	"failed":     {"publishing", "failed"},
}

// commitSHA is the commit the tests publish as.
var commitSHA = strings.Repeat("c0", 20)

// move takes a row to a status along one arrow, with the commit the guard asks for there: a
// commit into publishing, none back to a draft, and the row's own on every other arrow.
func move(to string) string {
	switch to {
	case "publishing":
		return `UPDATE revision SET status = 'publishing', commit_sha = '` + commitSHA + `' WHERE revision_id = $1`
	case "draft":
		return `UPDATE revision SET status = 'draft', commit_sha = NULL WHERE revision_id = $1`
	}
	return `UPDATE revision SET status = '` + to + `' WHERE revision_id = $1`
}

// addRevision inserts one draft, with parent "" for the first, and returns its identifier.
func addRevision(t *testing.T, x execer, parent string) string {
	t.Helper()
	id := digest(t)
	var p any
	if parent != "" {
		p = parent
	}
	mustExec(t, x, `INSERT INTO revision (revision_id, parent_id, author, change_kind, content_hash, checks, commit_sha, status, created_at)
		VALUES ($1, $2, $3, 'content', $4, NULL, NULL, 'draft', '2026-12-25T00:00:00Z')`, id, p, "operator:"+pseudonym(t), digest(t))
	return id
}

func addFiles(t *testing.T, x execer, revision string) {
	t.Helper()
	for _, table := range fileTables {
		path := "configuration/a.json" // which every table's own bound takes but the two below
		switch table {
		case "overlay_file":
			path = "overlays/a.json"
		case "processor_terms_file":
			path = "processor-terms/a.json"
		}
		mustExec(t, x, `INSERT INTO `+table+` (revision_id, path, body, sha256) VALUES ($1, $2, 'x', $3)`, revision, path, digest(t))
	}
}

// refusedWith runs stmt under a savepoint and requires the refusal's own message.
func refusedWith(t *testing.T, tx *sql.Tx, message, stmt string, args ...any) {
	t.Helper()
	mustExec(t, tx, `SAVEPOINT refusal`)
	_, err := tx.ExecContext(context.Background(), stmt, args...)
	if err == nil || !strings.Contains(err.Error(), message) {
		t.Errorf("%s = %v, want %q", stmt, err, message)
	}
	mustExec(t, tx, `ROLLBACK TO SAVEPOINT refusal`)
}

// revisionColumns are the columns the catalogue lists for revision, so one a later
// migration adds is tried without this test being told.
func revisionColumns(t *testing.T, x interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}) map[string]string {
	t.Helper()
	rows, err := x.QueryContext(context.Background(), `SELECT a.attname, format_type(a.atttypid, a.atttypmod) FROM pg_attribute a
		WHERE a.attrelid = 'revision'::regclass AND a.attnum > 0 AND NOT a.attisdropped`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var name, typ string
		if err := rows.Scan(&name, &typ); err != nil {
			t.Fatal(err)
		}
		out[name] = typ
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestRevisionRowsAreImmutableExceptStatusAndCommit holds the guard of 0007: the status
// moves along five arrows, the commit moves with it and never alone (the schema package's
// TestTheGuardLetsTheCommitChangeOnlyWithTheStatus walks its rule), and nothing else does.
func TestRevisionRowsAreImmutableExceptStatusAndCommit(t *testing.T) {
	db, _, prefix := migrated(t)
	for _, actor := range []struct {
		name, role string
		replica    bool
	}{
		{"the owner", roles.Name(prefix, roles.Owner), false},
		{"the superuser in replica mode", "", true},
	} {
		t.Run(actor.name, func(t *testing.T) {
			tx := begin(t, db, actor.role)
			defer func() { _ = tx.Rollback() }()
			if actor.replica {
				mustExec(t, tx, `SET LOCAL session_replication_role = replica`)
			}

			// A row is born a draft and nothing else, a word that is no status included.
			for _, status := range []string{"publishing", "passed", "failed", "live"} {
				refusedWith(t, tx, bornDraft, `INSERT INTO revision (revision_id, author, change_kind, content_hash, status, created_at)
					VALUES ($1, $2, 'content', $1, $3, now())`, digest(t), "operator:"+pseudonym(t), status)
			}

			first := addRevision(t, tx, "")
			second := addRevision(t, tx, first)
			addFiles(t, tx, second)

			// Every column but the two, alone and together with an arrow that is allowed: a
			// changed value, a NULL filled in, and a value set to NULL. The commit alone is
			// no move at all.
			refusedWith(t, tx, noTransition, `UPDATE revision SET commit_sha = $1 WHERE revision_id = $2`, commitSHA, second)
			columns := revisionColumns(t, tx)
			if len(columns) != 9 {
				t.Fatalf("revision has %d columns, want nine: %v", len(columns), columns)
			}
			for column, typ := range columns {
				if column == "status" || column == "commit_sha" {
					continue
				}
				other := `'` + digest(t) + `'`
				if typ != "text" {
					other = `'1999-01-01T00:00:00Z'`
				}
				for _, value := range []string{other, "NULL"} {
					var isNull bool
					if err := tx.QueryRowContext(context.Background(), `SELECT `+column+` IS NULL FROM revision WHERE revision_id = $1`, second).Scan(&isNull); err != nil {
						t.Fatal(err)
					}
					if value == "NULL" && isNull {
						continue // already NULL: nothing would change
					}
					refusedWith(t, tx, immutable, `UPDATE revision SET `+column+` = `+value+` WHERE revision_id = $1`, second)
					refusedWith(t, tx, immutable, `UPDATE revision SET `+column+` = `+value+`, status = 'publishing', commit_sha = $2 WHERE revision_id = $1`, second, commitSHA)
				}
			}

			// The sixteen pairs of statuses: five arrows, and eleven that are refused, the four
			// that change nothing among them.
			tried := 0
			for _, from := range statuses {
				for _, to := range statuses {
					tried++
					mustExec(t, tx, `SAVEPOINT walk`)
					for _, step := range pathTo[from] {
						mustExec(t, tx, move(step), second)
					}
					if arrows[[2]string{from, to}] {
						mustExec(t, tx, move(to), second)
						var now string
						if err := tx.QueryRowContext(context.Background(), `SELECT status FROM revision WHERE revision_id = $1`, second).Scan(&now); err != nil || now != to {
							t.Errorf("%s to %s left the row at %q, %v", from, to, now, err)
						}
					} else {
						refusedWith(t, tx, noTransition, move(to), second)
					}
					mustExec(t, tx, `ROLLBACK TO SAVEPOINT walk`)
				}
			}
			if tried != 16 || len(arrows) != 5 {
				t.Fatalf("%d pairs tried over %d arrows, want 16 over 5", tried, len(arrows))
			}
			refusedWith(t, tx, noTransition, `UPDATE revision SET status = NULL WHERE revision_id = $1`, second)
			refusedWith(t, tx, noTransition, `UPDATE revision SET status = 'live' WHERE revision_id = $1`, second)

			// No row leaves.
			refusedWith(t, tx, "revision is append-only", `DELETE FROM revision WHERE revision_id = $1`, second)
			refusedWith(t, tx, "revision is append-only", `TRUNCATE revision CASCADE`)
			for _, table := range fileTables {
				for _, stmt := range []string{
					`UPDATE ` + table + ` SET body = 'y'`,
					`UPDATE ` + table + ` SET body = 'y' WHERE false`,
					`DELETE FROM ` + table,
					`DELETE FROM ` + table + ` WHERE false`,
					`TRUNCATE ` + table,
				} {
					refusedWith(t, tx, table+" is append-only", stmt)
				}
			}
		})
	}
}

// TestEachRevisionTriggerRefusesAlone holds each trigger by what it does with its
// neighbour out of the way, so that one of a pair cannot stand in for the other.
func TestEachRevisionTriggerRefusesAlone(t *testing.T) {
	db, _, prefix := migrated(t)
	tx := begin(t, db, roles.Name(prefix, roles.Owner))
	defer func() { _ = tx.Rollback() }()
	first := addRevision(t, tx, "")
	addFiles(t, tx, first)
	without := func(change string, then func()) {
		t.Helper()
		mustExec(t, tx, `SAVEPOINT without`)
		mustExec(t, tx, change)
		then()
		mustExec(t, tx, `ROLLBACK TO SAVEPOINT without`)
	}

	// The cascade reaches the file tables, whose own refusal then answers.
	without(`DROP TRIGGER refuse_statement ON revision`, func() {
		refusedWith(t, tx, "content_file is append-only", `TRUNCATE revision CASCADE`)
	})
	// Without the guard an author can be rewritten: nothing else holds that line.
	without(`DROP TRIGGER guard ON revision`, func() {
		mustExec(t, tx, `UPDATE revision SET author = $1 WHERE revision_id = $2`, "operator:"+pseudonym(t), first)
	})
	without(`DROP TRIGGER refuse_statement ON revision`, func() {
		refusedWith(t, tx, "revision is append-only", `DELETE FROM revision`)
	})
	for _, table := range fileTables {
		without(fmt.Sprintf(`ALTER TABLE %s DISABLE TRIGGER refuse_statement`, table), func() {
			refusedWith(t, tx, table+" is append-only", `UPDATE `+table+` SET body = 'y'`)
			refusedWith(t, tx, table+" is append-only", `DELETE FROM `+table)
		})
		without(fmt.Sprintf(`ALTER TABLE %s DISABLE TRIGGER refuse_row`, table), func() {
			refusedWith(t, tx, table+" is append-only", `UPDATE `+table+` SET body = 'y' WHERE false`)
			refusedWith(t, tx, table+" is append-only", `TRUNCATE `+table)
		})
	}
}
