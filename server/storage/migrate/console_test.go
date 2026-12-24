package migrate

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"mentor.example/server/storage/roles"
	"mentor.example/server/storage/secret"
)

// TestTheConsoleRoleMovesOnlyStatusAndCommit logs in as each serving role: the console's may
// move a revision's status and commit and ask whether it was served; it may write no other
// column, by privilege and before any trigger, and read no log; no other role may do either.
func TestTheConsoleRoleMovesOnlyStatusAndCommit(t *testing.T) {
	f := setup(t)
	f.run(t, secret.Secrets{Current: secretA})
	ctx := context.Background()
	id := strings.Repeat("ab", 32)
	f.exec(t, `INSERT INTO revision (revision_id, author, change_kind, content_hash, status, created_at)
		VALUES ($1, $2, 'content', $1, 'draft', now())`, id, "operator:"+strings.Repeat("a", 26))

	denied := func(role, stmt string, args ...any) {
		t.Helper()
		tx, err := f.super.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback() }()
		if _, err := tx.ExecContext(ctx, `SET LOCAL ROLE `+quote(role)); err != nil {
			t.Fatal(err)
		}
		_, err = tx.ExecContext(ctx, stmt, args...)
		var pg *pgconn.PgError
		if !errors.As(err, &pg) || pg.Code != "42501" {
			t.Errorf("%s as %s: %v, want insufficient privilege", stmt, role, err)
		}
	}
	const move = `UPDATE revision SET status = 'publishing', commit_sha = $1`
	const ask = `SELECT revision_was_served($1, $1)`
	console := f.name(roles.Console)
	for _, column := range []string{"revision_id", "parent_id", "author", "change_kind", "content_hash", "checks"} {
		denied(console, `UPDATE revision SET `+column+` = 'x'`)
	}
	denied(console, `UPDATE revision SET created_at = now()`)
	denied(console, `UPDATE content_file SET body = ''`)
	denied(console, `SELECT version FROM event_log`)
	for _, k := range roles.Serving() {
		if k != roles.Console {
			denied(f.name(k), move, strings.Repeat("c", 40))
			denied(f.name(k), ask, id)
		}
	}

	conn, err := f.super.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	for _, s := range []struct {
		stmt string
		args []any
	}{{`SET ROLE ` + quote(console), nil}, {move, []any{strings.Repeat("c", 40)}}, {ask, []any{id}}, {`RESET ROLE`, nil}} {
		if _, err := conn.ExecContext(ctx, s.stmt, s.args...); err != nil {
			t.Errorf("%s as the console role: %v", s.stmt, err)
		}
	}
}
