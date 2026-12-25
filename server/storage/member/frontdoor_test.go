package member

import (
	"context"
	"database/sql"
	"errors"
	"maps"
	"strings"
	"testing"
	"time"

	"mentor.example/server/core"
)

// logged is one row of the event log or the consent record, as the superuser reads it.
type logged struct{ who, kind, modality, version string }

func TestTheFrontDoorIsRecorded(t *testing.T) {
	super, identity, s := setup(t)
	ctx := context.Background()
	at := time.Date(2026, 12, 25, 1, 2, 3, 0, time.UTC)
	until := time.Date(2027, 1, 24, 23, 59, 0, 0, time.UTC)

	read := func(query string) (out []logged) {
		t.Helper()
		rows, err := super.QueryContext(ctx, query)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		for rows.Next() {
			var l logged
			var who, modality, version sql.NullString
			if err := rows.Scan(&who, &l.kind, &modality, &version); err != nil {
				t.Fatal(err)
			}
			l.who, l.modality, l.version = who.String, modality.String, version.String
			if !who.Valid {
				l.who = "NULL"
			}
			if !modality.Valid {
				l.modality = "NULL"
			}
			out = append(out, l)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		return out
	}
	events := func() []logged {
		t.Helper()
		return read(`SELECT pseudonym, event_type, modality, version FROM event_log ORDER BY chain_seq`)
	}
	consents := func() []logged {
		t.Helper()
		return read(`SELECT consent_pseudonym, consent_kind, NULL::text, version FROM consent_record ORDER BY chain_seq`)
	}
	type key struct{ consent, login, issuer, subject, until string }
	keys := func() map[string]key {
		t.Helper()
		rows, err := super.QueryContext(ctx, `SELECT consent_pseudonym, coalesce(login_identifier, 'NULL'), coalesce(host_issuer, 'NULL'),
			coalesce(host_member_id, 'NULL'), retention_date::text FROM consent_key`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		out := map[string]key{}
		for rows.Next() {
			var k key
			if err := rows.Scan(&k.consent, &k.login, &k.issuer, &k.subject, &k.until); err != nil {
				t.Fatal(err)
			}
			out[k.consent] = k
		}
		return out
	}
	unchanged := func(what string, do func()) {
		t.Helper()
		e, c, k := len(events()), len(consents()), len(keys())
		do()
		if e2, c2, k2 := len(events()), len(consents()), len(keys()); e != e2 || c != c2 || k != k2 {
			t.Errorf("%s left %d events, %d consent records and %d keys; want none", what, e2-e, c2-c, k2-k)
		}
	}

	byAddress, linked, bare := MemberID(id("a")), MemberID(id("c")), MemberID(id("e"))
	if err := s.Create(ctx, byAddress, "first@example.test", Pseudonym(id("b")), at); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateLinked(ctx, linked, HostIdentity{provider, "person-1"}, Pseudonym(id("d")), at); err != nil {
		t.Fatal(err)
	}
	if _, err := super.ExecContext(ctx, `INSERT INTO member (member_id, pseudonym, created_at) VALUES ($1, $2, $3)`, string(bare), id("f"), at); err != nil {
		t.Fatal(err)
	}

	// Each event stands under the member's own pseudonym.
	if err := s.AppendFrontDoorEvent(ctx, byAddress, core.EventDisclosure, core.ModalityText, "d1"); err != nil {
		t.Fatal(err)
	}
	if err := s.AcceptTerms(ctx, byAddress, Pseudonym(id("m")), "t1", until); err != nil {
		t.Fatal(err)
	}
	if err := s.AppendFrontDoorEvent(ctx, byAddress, core.EventAttestation, "", "s1"); err != nil {
		t.Fatal(err)
	}
	want := []logged{{id("b"), "disclosure", "text", "d1"}, {id("b"), "terms", "NULL", "t1"}, {id("b"), "attestation", "NULL", "s1"}}
	if got := events(); len(got) != 3 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Errorf("the events are %v, want %v", got, want)
	}
	// The consent record stands under the key's pseudonym, at the event's version.
	if got := consents(); len(got) != 1 || got[0] != (logged{id("m"), "member_terms", "NULL", "t1"}) {
		t.Errorf("the consent records are %v", got)
	}
	if got := keys(); len(got) != 1 || got[id("m")] != (key{id("m"), "first@example.test", "NULL", "NULL", "2027-01-24"}) {
		t.Errorf("the keys are %v", got)
	}

	// A second acceptance has a key and a pseudonym of its own; a linked member's key holds
	// the pair and no address.
	if err := s.AcceptTerms(ctx, byAddress, Pseudonym(id("n")), "t2", until.AddDate(0, 0, 1)); err != nil {
		t.Fatal(err)
	}
	if err := s.AcceptTerms(ctx, linked, Pseudonym(id("o")), "t2", until); err != nil {
		t.Fatal(err)
	}
	wantKeys := map[string]key{
		id("m"): {id("m"), "first@example.test", "NULL", "NULL", "2027-01-24"},
		id("n"): {id("n"), "first@example.test", "NULL", "NULL", "2027-01-25"},
		id("o"): {id("o"), "NULL", provider, "person-1", "2027-01-24"},
	}
	if got := keys(); !maps.Equal(got, wantKeys) {
		t.Errorf("the keys are %v, want %v", got, wantKeys)
	}
	if got := consents(); len(got) != 3 || got[1].who != id("n") || got[2].who != id("o") {
		t.Errorf("the consent records are %v", got)
	}

	// Whatever is refused leaves nothing in any of the three.
	gone := MemberID(id("z"))
	for what, c := range map[string]struct {
		do   func() error
		want error
	}{
		"an event of a member who is gone":  {func() error { return s.AppendFrontDoorEvent(ctx, gone, core.EventDisclosure, "text", "d1") }, ErrNoMember},
		"terms of a member who is gone":     {func() error { return s.AcceptTerms(ctx, gone, Pseudonym(id("p")), "t1", until) }, ErrNoMember},
		"terms of a member no one can name": {func() error { return s.AcceptTerms(ctx, bare, Pseudonym(id("p")), "t1", until) }, ErrStore},
		"terms at a version a log refuses": {func() error {
			return s.AcceptTerms(ctx, byAddress, Pseudonym(id("p")), "a version with spaces", until)
		}, ErrStore},
		"terms under a pseudonym that is taken":   {func() error { return s.AcceptTerms(ctx, byAddress, Pseudonym(id("m")), "t3", until) }, ErrStore},
		"terms under a pseudonym of no such kind": {func() error { return s.AcceptTerms(ctx, byAddress, "short", "t3", until) }, ErrStore},
		"an event in a modality there is not": {func() error {
			return s.AppendFrontDoorEvent(ctx, byAddress, core.EventDisclosure, "voice", "d1")
		}, ErrStore},
	} {
		unchanged(what, func() {
			if err := c.do(); !errors.Is(err, c.want) {
				t.Errorf("%s: %v, want %v", what, err, c.want)
			}
		})
	}

	// What the schema refuses the identity role itself, whatever this package's statements are:
	// a kind of consent that is not listed, and a key that names a person both ways.
	for what, c := range map[string]struct{ statement, bound string }{
		"a consent of a kind there is not": {
			`SELECT append_consent_record('` + id("p") + `', 'processing', 'v1')`, "a value is out of bounds (SQLSTATE 23514)"},
		"a key that names a person both ways": {
			`INSERT INTO consent_key (consent_pseudonym, login_identifier, host_issuer, host_member_id, retention_date)
				VALUES ('` + id("p") + `', 'both@example.test', 'https://host.example.test', 'subject', now())`, "consent_key_one_identity"},
	} {
		unchanged(what, func() {
			if _, err := identity.ExecContext(ctx, c.statement); err == nil || !strings.Contains(err.Error(), c.bound) {
				t.Errorf("%s, as the identity role: %v, want a refusal by %s", what, err, c.bound)
			}
		})
	}

	// A consent record that fails takes the key and the event with it.
	if _, err := super.ExecContext(ctx, `ALTER FUNCTION append_consent_record(text, text, text) RENAME TO gone`); err != nil {
		t.Fatal(err)
	}
	unchanged("terms whose consent record fails", func() {
		if err := s.AcceptTerms(ctx, byAddress, Pseudonym(id("p")), "t3", until); !errors.Is(err, ErrStore) {
			t.Errorf("terms whose consent record fails: %v, want ErrStore", err)
		}
	})
	if _, err := super.ExecContext(ctx, `ALTER FUNCTION gone(text, text, text) RENAME TO append_consent_record`); err != nil {
		t.Fatal(err)
	}

	if p, err := s.PseudonymOf(ctx, linked); err != nil || p != Pseudonym(id("d")) {
		t.Errorf("PseudonymOf = %q, %v; want the member's own", p, err)
	}
	if p, err := s.PseudonymOf(ctx, gone); !errors.Is(err, ErrNoMember) || p != "" {
		t.Errorf("PseudonymOf a member who is gone = %q, %v; want ErrNoMember", p, err)
	}

	for log, n := range map[string]int64{"event_log": 5, "consent_record": 3} {
		var ok bool
		var rows int64
		if err := super.QueryRowContext(ctx, `SELECT ok, rows_checked FROM verify_chain($1)`, log).Scan(&ok, &rows); err != nil || !ok || rows != n {
			t.Errorf("verify_chain(%s) = %v, %d rows, %v; want it sound over %d", log, ok, rows, err, n)
		}
	}
}

func TestTheNewestVersionIsRead(t *testing.T) {
	super, _, s := setup(t)
	ctx := context.Background()
	at := time.Date(2026, 12, 25, 1, 2, 3, 0, time.UTC)
	one, two := MemberID(id("a")), MemberID(id("c"))
	if err := s.Create(ctx, one, "first@example.test", Pseudonym(id("b")), at); err != nil {
		t.Fatal(err)
	}
	if err := s.Create(ctx, two, "second@example.test", Pseudonym(id("d")), at); err != nil {
		t.Fatal(err)
	}
	wants := func(who MemberID, want map[string]string) {
		t.Helper()
		if got, err := s.FrontDoorEvents(ctx, who); err != nil || !maps.Equal(got, want) {
			t.Errorf("FrontDoorEvents(%s) = %v, %v; want %v", who, got, err, want)
		}
	}
	wants(one, map[string]string{})

	// The versions fall as the log grows, so that neither order of the words is the log's.
	for _, version := range []string{"v9", "v1"} {
		for _, event := range []string{core.EventAttestation, core.EventTerms, core.EventDisclosure} {
			if err := s.AppendFrontDoorEvent(ctx, one, event, "", version); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := s.AppendFrontDoorEvent(ctx, two, core.EventTerms, "", "other"); err != nil {
		t.Fatal(err)
	}
	if err := s.AppendFrontDoorEvent(ctx, one, "session_start", "", "v5"); err != nil {
		t.Fatal(err)
	}
	if _, err := super.ExecContext(ctx, `SELECT append_event_log(NULL, NULL, 'terms', NULL, 'nobody', NULL, NULL)`); err != nil {
		t.Fatal(err)
	}
	wants(one, map[string]string{"disclosure": "v1", "terms": "v1", "attestation": "v1"})
	wants(two, map[string]string{"terms": "other"})

	if got, err := s.FrontDoorEvents(ctx, MemberID(id("z"))); !errors.Is(err, ErrNoMember) || got != nil {
		t.Errorf("a member who is gone: %v, %v; want ErrNoMember", got, err)
	}
}
