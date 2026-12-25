package member

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

// addMember writes a member row, with a pseudonym of its own.
func addMember(t *testing.T, s *Store, who, pseudonym string, login LoginIdentifier) MemberID {
	t.Helper()
	if err := s.Create(t.Context(), MemberID(id(who)), login, Pseudonym(id(pseudonym)), time.Now()); err != nil {
		t.Fatal(err)
	}
	return MemberID(id(who))
}

func sqlState(err error) string {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		return pg.Code
	}
	return ""
}

func TestThePasskeyStore(t *testing.T) {
	super, identity, s := setup(t)
	ctx := t.Context()
	first, second := addMember(t, s, "a", "b", "first@example.test"), addMember(t, s, "c", "d", "second@example.test")

	if ids, err := s.PasskeyIDs(ctx, first); err != nil || len(ids) != 0 {
		t.Fatalf("PasskeyIDs of a member with none = %v, %v", ids, err)
	}
	synced := Passkey{ID: bytes.Repeat([]byte{1}, 16), PublicKey: []byte("the first key"), BackupEligible: true}
	bound := Passkey{ID: bytes.Repeat([]byte{2}, 1023), PublicKey: bytes.Repeat([]byte{3}, 1024)}
	theirs := Passkey{ID: bytes.Repeat([]byte{4}, 32), PublicKey: []byte{5}}
	for who, keys := range map[MemberID][]Passkey{first: {synced, bound}, second: {theirs}} {
		for _, p := range keys {
			if err := s.AddPasskey(ctx, who, p); err != nil {
				t.Fatal(err)
			}
			got, err := s.Passkey(ctx, who, p.ID)
			if err != nil || !bytes.Equal(got.ID, p.ID) || !bytes.Equal(got.PublicKey, p.PublicKey) || got.BackupEligible != p.BackupEligible {
				t.Errorf("read back %+v, %v; want %+v", got, err, p)
			}
		}
	}
	if ids, err := s.PasskeyIDs(ctx, first); err != nil || len(ids) != 2 || !bytes.Equal(ids[0], synced.ID) || !bytes.Equal(ids[1], bound.ID) {
		t.Errorf("PasskeyIDs = %d identifiers, %v; want the member's own two", len(ids), err)
	}
	// Another member's passkey is not found, and neither is one nobody has.
	for _, c := range []struct {
		who MemberID
		id  []byte
	}{{second, synced.ID}, {first, theirs.ID}, {first, bytes.Repeat([]byte{9}, 16)}, {MemberID(id("e")), synced.ID}, {first, nil}} {
		if got, err := s.Passkey(ctx, c.who, c.id); !errors.Is(err, ErrNoPasskey) {
			t.Errorf("a passkey that is not that member's: %+v, %v; want ErrNoPasskey", got, err)
		}
	}

	if login, err := s.LoginIdentifierOf(ctx, first); err != nil || login != "first@example.test" {
		t.Errorf("LoginIdentifierOf = %q, %v", login, err)
	}
	if _, err := super.ExecContext(ctx, `INSERT INTO member (member_id, pseudonym, created_at) VALUES ($1, $2, now())`, id("g"), id("h")); err != nil {
		t.Fatal(err)
	}
	if login, err := s.LoginIdentifierOf(ctx, MemberID(id("g"))); err != nil || login != "" {
		t.Errorf("LoginIdentifierOf a member with no address = %q, %v", login, err)
	}
	if _, err := s.LoginIdentifierOf(ctx, MemberID(id("e"))); !errors.Is(err, ErrNoMember) {
		t.Errorf("LoginIdentifierOf nobody: %v, want ErrNoMember", err)
	}

	// What is refused, and by what. The identifier is taken whoever has it.
	fine := Passkey{ID: bytes.Repeat([]byte{7}, 16), PublicKey: []byte("PLANTED-KEY")}
	with := func(change func(*Passkey)) Passkey { p := fine; change(&p); return p }
	for name, c := range map[string]struct {
		who  MemberID
		p    Passkey
		want error
		code string
	}{
		"the member's own identifier":  {first, synced, ErrPasskeyTaken, ""},
		"another member's identifier":  {second, synced, ErrPasskeyTaken, ""},
		"a member who is not there":    {MemberID(id("e")), fine, ErrNoMember, ""},
		"an identifier of 15 bytes":    {first, with(func(p *Passkey) { p.ID = p.ID[:15] }), ErrStore, "23514"},
		"an identifier of 1,024 bytes": {first, with(func(p *Passkey) { p.ID = bytes.Repeat([]byte{7}, 1024) }), ErrStore, "23514"},
		"no key":                       {first, with(func(p *Passkey) { p.PublicKey = []byte{} }), ErrStore, "23514"},
		"a key of 1,025 bytes":         {first, with(func(p *Passkey) { p.PublicKey = bytes.Repeat([]byte{7}, 1025) }), ErrStore, "23514"},
	} {
		err := s.AddPasskey(ctx, c.who, c.p)
		if !errors.Is(err, c.want) || !strings.Contains(err.Error(), c.code) {
			t.Errorf("%s: %v, want %v %s", name, err, c.want, c.code)
			continue
		}
		if pg := (*pgconn.PgError)(nil); errors.As(err, &pg) {
			t.Errorf("%s: the driver's error, whose detail holds the row, is in the chain", name)
		}
		for _, held := range []string{hex.EncodeToString(c.p.ID), string(c.who), "PLANTED"} {
			if held != "" && strings.Contains(err.Error(), held) {
				t.Errorf("%s: the error holds a value: %v", name, err)
			}
		}
	}
	for _, stmt := range []string{`UPDATE member_credential SET backup_eligible = false`, `DELETE FROM member_credential`} {
		if _, err := identity.ExecContext(ctx, stmt); sqlState(err) != "42501" {
			t.Errorf("%s: %v, want a permission refusal", stmt, err)
		}
	}
	var rows int
	if err := super.QueryRowContext(ctx, `SELECT count(*) FROM member_credential`).Scan(&rows); err != nil || rows != 3 {
		t.Errorf("%d passkeys, %v; want three", rows, err)
	}
}

func TestAPasskeyDoesNotOutliveItsMember(t *testing.T) {
	super, _, s := setup(t)
	ctx := t.Context()
	who := addMember(t, s, "a", "b", "first@example.test")
	count := func() (n int) {
		t.Helper()
		if err := super.QueryRowContext(ctx, `SELECT count(*) FROM member_credential`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// The member's row does not go before its passkeys.
	if err := s.AddPasskey(ctx, who, Passkey{ID: bytes.Repeat([]byte{1}, 16), PublicKey: []byte{1}}); err != nil {
		t.Fatal(err)
	}
	if _, err := super.ExecContext(ctx, `DELETE FROM member WHERE member_id = $1`, string(who)); sqlState(err) != "23503" {
		t.Errorf("deleting a member who has a passkey: %v, want a refusal by the foreign key", err)
	}

	// An insert that meets a deletion in hand waits for it, and is then refused.
	tx, err := super.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	for _, stmt := range []string{`DELETE FROM member_credential WHERE member_id = $1`, `DELETE FROM member WHERE member_id = $1`} {
		if _, err := tx.ExecContext(ctx, stmt, string(who)); err != nil {
			t.Fatal(err)
		}
	}
	added := make(chan error, 1)
	go func() {
		added <- s.AddPasskey(context.WithoutCancel(ctx), who, Passkey{ID: bytes.Repeat([]byte{2}, 16), PublicKey: []byte{1}})
	}()
	waitForLock(t, super, added)
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if err := <-added; !errors.Is(err, ErrNoMember) {
		t.Errorf("a passkey for a member being deleted: %v, want ErrNoMember", err)
	}
	if n := count(); n != 0 {
		t.Errorf("%d passkeys are left of a member who is gone", n)
	}
}

// waitForLock returns once the insert waits for another transaction, and fails the test if it
// ends instead.
func waitForLock(t *testing.T, super *sql.DB, added chan error) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		var waiting bool
		if err := super.QueryRowContext(t.Context(), `SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE wait_event_type = 'Lock'
			AND query LIKE 'INSERT INTO member_credential%' AND datname = current_database())`).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if waiting {
			return
		}
		select {
		case err := <-added:
			t.Fatalf("the insert did not wait for the deletion: %v", err)
		default:
		}
	}
	t.Fatal("the insert neither waited nor ended")
}
