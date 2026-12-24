package schema

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"mentor.example/server/storage/dbtest"
)

// TestTheSignInVocabularyIsHeld tries the five CHECKs of 0009, each by its name.
func TestTheSignInVocabularyIsHeld(t *testing.T) {
	db := dbtest.Open(t)
	ctx := context.Background()
	if _, err := Apply(ctx, db); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	id := func(c string) string { return strings.Repeat(c, 26) }
	member := func(memberID string, login any, pseudonym string) error {
		_, err := db.ExecContext(ctx, `INSERT INTO member (member_id, login_identifier, pseudonym, created_at)
			VALUES ($1, $2, $3, '2026-12-25T00:00:00Z')`, memberID, login, pseudonym)
		return err
	}
	key := func(keyID, purpose string) error {
		_, err := db.ExecContext(ctx, `INSERT INTO sealed_key (key_id, purpose, private_key_sealed, created_at)
			VALUES ($1, $2, '\x01', '2026-12-25T00:00:00Z')`, keyID, purpose)
		return err
	}
	refused := func(what, constraint string, err error) {
		t.Helper()
		var pg *pgconn.PgError
		if !errors.As(err, &pg) || pg.ConstraintName != constraint {
			t.Errorf("%s: %v, want a refusal by %s", what, err, constraint)
		}
	}

	const address = "member@example.test"
	for _, bad := range []string{"", "a", strings.Repeat("a", 25), strings.Repeat("a", 27), id("A"), id("1"), id("a") + "\n"} {
		refused("the member identifier "+bad, "member_member_id_bound", member(bad, address, id("b")))
		refused("the pseudonym "+bad, "member_pseudonym_bound", member(id("a"), address, bad))
		refused("the key identifier "+bad, "sealed_key_key_id_bound", key(bad, "sign_in_token"))
	}
	for _, bad := range []string{"", "Member@example.test", "a b@example.test", "a@example.test\n", "é@example.test", strings.Repeat("a", 255)} {
		refused("the login identifier "+bad, "member_login_identifier_bound", member(id("a"), bad, id("b")))
	}
	for _, bad := range []string{"", "sign-in", "SIGN_IN_TOKEN", "vault"} {
		refused("the purpose "+bad, "sealed_key_purpose_bound", key(id("a"), bad))
	}

	for i, login := range []any{address, "o'neil+a%b@example.test", strings.Repeat("a", 254), nil, nil} {
		c := string(rune('a' + i))
		if err := member(id(c), login, id(string(rune('m'+i)))); err != nil {
			t.Errorf("the login identifier %v was refused: %v", login, err)
		}
	}
	for i, purpose := range []string{"sign_in_token", "id_token", "operator_statement"} {
		if err := key(id(string(rune('a'+i))), purpose); err != nil {
			t.Errorf("the purpose %s was refused: %v", purpose, err)
		}
	}
}
