package schema

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"mentor.example/server/storage/dbtest"
)

// TestTheHostLinkVocabularyIsHeld tries the three CHECKs and the foreign key of 0012, each by
// its name, at its bound and past it.
func TestTheHostLinkVocabularyIsHeld(t *testing.T) {
	db := dbtest.Open(t)
	ctx := context.Background()
	if _, err := Apply(ctx, db); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	id := func(c string) string { return strings.Repeat(c, 26) }
	if _, err := db.ExecContext(ctx, `INSERT INTO member (member_id, pseudonym, created_at) VALUES ($1, $2, now())`, id("a"), id("b")); err != nil {
		t.Fatal(err)
	}
	link := func(issuer, subject, member string) error {
		_, err := db.ExecContext(ctx, `INSERT INTO host_link (host_issuer, host_member_id, member_id) VALUES ($1, $2, $3)`, issuer, subject, member)
		return err
	}
	key := func(keyID, retiredAt, seq any) error {
		_, err := db.ExecContext(ctx, `INSERT INTO sealed_key (key_id, purpose, private_key_sealed, created_at, retired_at, retirement_seq)
			VALUES ($1, 'id_token', '\x01', now(), $2::timestamptz, $3::bigint)`, keyID, retiredAt, seq)
		return err
	}
	refused := func(what, constraint string, err error) {
		t.Helper()
		var pg *pgconn.PgError
		if !errors.As(err, &pg) || pg.ConstraintName != constraint {
			t.Errorf("%s: %v, want a refusal by %s", what, err, constraint)
		}
	}

	const issuer = "https://login.example.test"
	long := issuer + "/" + strings.Repeat("x", 512-len(issuer)-1)
	for _, bad := range []string{"", "https://a b.test", issuer + "\n", "https://é.test", long + "x"} {
		refused("the issuer "+bad, "host_link_host_issuer_bound", link(bad, "s", id("a")))
	}
	for _, bad := range []string{"", strings.Repeat("s", 256), strings.Repeat("é", 128)} {
		refused("the subject "+bad, "host_link_host_member_id_bound", link(issuer, bad, id("a")))
	}
	refused("a member who is not there", "host_link_member_id_fkey", link(issuer, "s", id("c")))
	refused("a date without a number", "sealed_key_retirement_whole", key(id("a"), "2026-12-25T00:00:00Z", nil))
	refused("a number without a date", "sealed_key_retirement_whole", key(id("a"), nil, 1))

	for what, err := range map[string]error{
		"an issuer of 512 bytes": link(long, "s", id("a")),
		"a subject of 255 bytes": link(issuer, strings.Repeat("s", 255), id("a")),
		"a live key":             key(id("a"), nil, nil),
		"a retired key":          key(id("b"), "2026-12-25T00:00:00Z", 1),
	} {
		if err != nil {
			t.Errorf("%s was refused: %v", what, err)
		}
	}
	_, err := db.ExecContext(ctx, `DELETE FROM member WHERE member_id = $1`, id("a"))
	refused("a member's row before its links", "host_link_member_id_fkey", err)
}
