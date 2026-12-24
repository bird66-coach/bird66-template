package schema

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"mentor.example/server/storage/dbtest"
)

// inRevisions gives the test a transaction with one draft in it, and a function that runs a
// statement under a savepoint and returns the refusal, or "" for a statement that ran. keep
// leaves what ran in place.
func inRevisions(t *testing.T) (*sql.Tx, string, func(keep bool, stmt string, args ...any) string) {
	t.Helper()
	db := dbtest.Open(t)
	ctx := context.Background()
	if _, err := Apply(ctx, db); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback() })
	try := func(keep bool, stmt string, args ...any) string {
		t.Helper()
		if _, err := tx.ExecContext(ctx, `SAVEPOINT s`); err != nil {
			t.Fatal(err)
		}
		_, err := tx.ExecContext(ctx, stmt, args...)
		if err != nil || !keep {
			if _, back := tx.ExecContext(ctx, `ROLLBACK TO SAVEPOINT s`); back != nil {
				t.Fatal(back)
			}
		}
		if err != nil {
			return err.Error()
		}
		return ""
	}
	id := hashOf("first")
	if msg := try(true, `INSERT INTO revision (revision_id, author, change_kind, content_hash, status, created_at)
		VALUES ($1, $2, 'content', $3, 'draft', '2026-12-25T00:00:00Z')`, id, testAuthor, hashOf("content")); msg != "" {
		t.Fatal(msg)
	}
	return tx, id, try
}

// TestTheGuardLetsTheCommitChangeOnlyWithTheStatus walks every pair of statuses with a commit
// given, kept, changed, malformed and cleared: 16 pairs, five commits.
func TestTheGuardLetsTheCommitChangeOnlyWithTheStatus(t *testing.T) {
	_, id, try := inRevisions(t)
	own, other := strings.Repeat("a1", 20), strings.Repeat("b2", 20)
	const set = `UPDATE revision SET status = $2, commit_sha = $3 WHERE revision_id = $1`

	if msg := try(false, `INSERT INTO revision (revision_id, parent_id, author, change_kind, content_hash, commit_sha, status, created_at)
		VALUES ($1, $2, $3, 'content', $1, $4, 'draft', now())`, hashOf("second"), id, testAuthor, own); !strings.Contains(msg, "revision is born with no commit") {
		t.Errorf("a draft born with a commit: %q", msg)
	}

	states := []string{"draft", "publishing", "passed", "failed"}
	path := map[string][]string{
		"draft": nil, "publishing": {"publishing"}, "passed": {"publishing", "passed"}, "failed": {"publishing", "failed"},
	}
	// The commits an arrow lets the row hold afterwards.
	allowed := map[[2]string][]any{
		{"draft", "publishing"}:  {own, other},
		{"publishing", "passed"}: {own},
		{"publishing", "failed"}: {own},
		{"publishing", "draft"}:  {nil},
		{"failed", "publishing"}: {own, other},
	}
	for _, from := range states {
		for _, to := range states {
			commits, arrow := allowed[[2]string{from, to}]
			for _, commit := range []any{own, other, nil, own[:39], strings.ToUpper(own)} {
				if msg := try(true, `SAVEPOINT walk`); msg != "" {
					t.Fatal(msg)
				}
				for _, step := range path[from] {
					if msg := try(true, set, id, step, own); msg != "" {
						t.Fatalf("to %s: %s", from, msg)
					}
				}
				want := "revision status transition refused"
				if arrow {
					want = "revision commit refused"
					for _, c := range commits {
						if c == commit {
							want = ""
						}
					}
				}
				if msg := try(true, set, id, to, commit); (want == "") != (msg == "") || !strings.Contains(msg, want) {
					t.Errorf("%s to %s with the commit %v: %q, want %q", from, to, commit, msg, want)
				}
				// Nothing else moves with the status.
				if arrow && want == "" {
					for column, value := range map[string]string{
						"author": "operator:" + strings.Repeat("z", 26), "content_hash": hashOf("x"), "change_kind": "overlay",
						"checks": "{}", "created_at": "1999-01-01T00:00:00Z", "parent_id": hashOf("p"), "revision_id": hashOf("r"),
					} {
						if msg := try(true, `ROLLBACK TO SAVEPOINT walk`); msg != "" {
							t.Fatal(msg)
						}
						for _, step := range path[from] {
							if msg := try(true, set, id, step, own); msg != "" {
								t.Fatal(msg)
							}
						}
						if msg := try(true, `UPDATE revision SET status = $2, commit_sha = $3, `+column+` = '`+value+`' WHERE revision_id = $1`,
							id, to, commit); !strings.Contains(msg, "revision is immutable except status and commit") {
							t.Errorf("%s to %s with %s changed: %q", from, to, column, msg)
						}
					}
				}
				if msg := try(true, `ROLLBACK TO SAVEPOINT walk`); msg != "" {
					t.Fatal(msg)
				}
			}
		}
	}
	for _, stmt := range []string{`DELETE FROM revision`, `TRUNCATE revision CASCADE`} {
		if msg := try(false, stmt); !strings.Contains(msg, "revision is append-only") {
			t.Errorf("%s: %q", stmt, msg)
		}
	}

	// The CHECK holds the same at rest, with the guard out of the way.
	if msg := try(true, `ALTER TABLE revision DISABLE TRIGGER guard`); msg != "" {
		t.Fatal(msg)
	}
	for _, c := range []struct {
		status string
		commit any
		ok     bool
	}{
		{"draft", nil, true}, {"draft", own, false}, {"publishing", own, true}, {"publishing", nil, false},
		{"passed", own, true}, {"passed", nil, false}, {"failed", own, true}, {"failed", own[:39], false},
	} {
		msg := try(false, set, id, c.status, c.commit)
		if c.ok != (msg == "") || !c.ok && !strings.Contains(msg, "revision_commit_sha_bound") {
			t.Errorf("a row at %s with the commit %v: %q", c.status, c.commit, msg)
		}
	}
}

func TestRevisionWasServed(t *testing.T) {
	tx, id, try := inRevisions(t)
	prompt, other := hashOf("prompt"), hashOf("another")
	served := func(revision, prompt string) bool {
		t.Helper()
		var yes bool
		if err := tx.QueryRow(`SELECT revision_was_served($1, $2)`, revision, prompt).Scan(&yes); err != nil {
			t.Fatal(err)
		}
		return yes
	}
	if served(id, prompt) {
		t.Error("an empty log says the revision was served")
	}
	const add = `SELECT append_event_log(NULL, NULL, $1, NULL, $2, $3, NULL)`
	for _, e := range [][3]any{{"revision_served", id, prompt}, {"session_start", other, prompt}, {"revision_served", other, other}} {
		if msg := try(true, add, e[0], e[1], e[2]); msg != "" {
			t.Fatal(msg)
		}
	}
	if !served(id, prompt) {
		t.Error("a revision served under its hash reads as not served")
	}
	for _, c := range [][2]string{{id, other}, {other, prompt}, {hashOf("nothing"), prompt}} {
		if served(c[0], c[1]) {
			t.Errorf("%v reads as served", c)
		}
	}
	var result string
	if err := tx.QueryRow(`SELECT pg_get_function_result('revision_was_served(text,text)'::regprocedure)`).Scan(&result); err != nil || result != "boolean" {
		t.Errorf("the function returns %q, %v; want a boolean and no row of the log", result, err)
	}
}
