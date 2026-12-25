package schema

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"mentor.example/server/storage/dbtest"
)

// TestTheFrontDoorVocabularyIsHeld tries 0013's CHECKs, each by its name, and the two bounds
// it narrows.
func TestTheFrontDoorVocabularyIsHeld(t *testing.T) {
	db := dbtest.Open(t)
	ctx := context.Background()
	if _, err := Apply(ctx, db); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	id := func(c string) string { return strings.Repeat(c, 26) }
	key := func(pseudonym string, login, issuer, subject any) error {
		_, err := db.ExecContext(ctx, `INSERT INTO consent_key (consent_pseudonym, login_identifier, host_issuer, host_member_id, retention_date)
			VALUES ($1, $2, $3, $4, '2030-01-01')`, pseudonym, login, issuer, subject)
		return err
	}
	// Straight into the logs, since the append functions name no constraint.
	consent := func(kind string) error {
		_, err := db.ExecContext(ctx, `INSERT INTO consent_record (consent_pseudonym, consent_kind, version) VALUES ($1, $2, 'v1')`, id("a"), kind)
		return err
	}
	event := func(modality any) error {
		_, err := db.ExecContext(ctx, `INSERT INTO event_log (pseudonym, event_type, modality, version) VALUES ($1, 'disclosure', $2, 'v1')`, id("a"), modality)
		return err
	}
	refused := func(what, constraint string, err error) {
		t.Helper()
		var pg *pgconn.PgError
		if !errors.As(err, &pg) || pg.ConstraintName != constraint {
			t.Errorf("%s: %v, want a refusal by %s", what, err, constraint)
		}
	}

	const address, issuer = "member@example.test", "https://login.example.test"
	for _, bad := range []string{"", strings.Repeat("a", 25), strings.Repeat("a", 27), id("A"), id("1"), id("a") + "\n"} {
		refused("the consent pseudonym "+bad, "consent_key_consent_pseudonym_bound", key(bad, address, nil, nil))
	}
	for what, k := range map[string][3]any{
		"neither identity":      {nil, nil, nil},
		"both identities":       {address, issuer, "s"},
		"an address and a host": {address, issuer, nil},
		"an address and a name": {address, nil, "s"},
		"a host alone":          {nil, issuer, nil},
		"a name alone":          {nil, nil, "s"},
	} {
		refused(what, "consent_key_one_identity", key(id("a"), k[0], k[1], k[2]))
	}
	for _, bad := range []string{"", "processing", "Member_terms", "member_terms "} {
		refused("the kind "+bad, "consent_record_consent_kind_bound", consent(bad))
	}
	for _, bad := range []string{"", "voice", "TEXT"} {
		refused("the modality "+bad, "event_log_modality_bound", event(bad))
	}
	for what, err := range map[string]error{
		"a key by address":      key(id("a"), address, nil, nil),
		"a key by host":         key(id("b"), nil, issuer, "s"),
		"the member terms":      consent("member_terms"),
		"the special category":  consent("special_category"),
		"text":                  event("text"),
		"audio":                 event("audio"),
		"an event with no mode": event(nil),
	} {
		if err != nil {
			t.Errorf("%s was refused: %v", what, err)
		}
	}
	var result string
	if err := db.QueryRowContext(ctx, `SELECT pg_get_function_result('front_door_events(text)'::regprocedure)`).Scan(&result); err != nil || result != "TABLE(event_type text, version text)" {
		t.Errorf("the function returns %q, %v; want a type and a version, and no other column of the log", result, err)
	}
}
