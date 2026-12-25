package member

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

const provider = "https://login.example.test"

func TestTheHostLink(t *testing.T) {
	super, identity, s := setup(t)
	ctx := context.Background()
	at := time.Date(2026, 12, 25, 1, 2, 3, 0, time.UTC)
	count := func(table string) (n int) {
		t.Helper()
		if err := super.QueryRowContext(ctx, `SELECT count(*) FROM `+table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	who := HostIdentity{provider, "person-1"}
	if _, err := s.ByHostIdentity(ctx, who); !errors.Is(err, ErrNoMember) {
		t.Fatalf("a lookup in an empty table: %v, want ErrNoMember", err)
	}
	first := MemberID(id("a"))
	if err := s.CreateLinked(ctx, first, who, Pseudonym(id("b")), at); err != nil {
		t.Fatal(err)
	}
	if got, err := s.ByHostIdentity(ctx, who); err != nil || got != first {
		t.Errorf("ByHostIdentity = %q, %v; want the member just made", got, err)
	}
	if login, err := s.LoginIdentifierOf(ctx, first); err != nil || login != "" {
		t.Errorf("the member's address is %q, %v; want none", login, err)
	}

	// The same person again leaves no second member, and what is there stays.
	if err := s.CreateLinked(ctx, MemberID(id("c")), who, Pseudonym(id("d")), at); !errors.Is(err, ErrLinkTaken) {
		t.Errorf("a second member for one identity: %v, want ErrLinkTaken", err)
	}
	if m, l := count("member"), count("host_link"); m != 1 || l != 1 {
		t.Errorf("%d members and %d links; want one of each", m, l)
	}
	// So does a race: one of twenty makes the member.
	other := HostIdentity{provider, "person-2"}
	var wg sync.WaitGroup
	errs := make([]error, 20)
	for i := range errs {
		wg.Go(func() {
			letter := string(rune('e' + i))
			errs[i] = s.CreateLinked(ctx, MemberID(id(letter)), other, Pseudonym(id(letter)), at)
		})
	}
	wg.Wait()
	made := 0
	for _, err := range errs {
		if err == nil {
			made++
		} else if !errors.Is(err, ErrLinkTaken) {
			t.Errorf("a lost race: %v, want ErrLinkTaken", err)
		}
	}
	if m, l := count("member"), count("host_link"); made != 1 || m != 2 || l != 2 {
		t.Errorf("%d of twenty made a member; %d members and %d links, want two of each", made, m, l)
	}

	// The same subject at another issuer is another person.
	if _, err := s.ByHostIdentity(ctx, HostIdentity{"https://other.example.test", "person-1"}); !errors.Is(err, ErrNoMember) {
		t.Errorf("another issuer's person of the same name: %v, want ErrNoMember", err)
	}
	if _, err := s.ByHostIdentity(ctx, HostIdentity{provider, "Person-1"}); !errors.Is(err, ErrNoMember) {
		t.Errorf("the same name in another case: %v, want ErrNoMember", err)
	}

	for what, bad := range map[string]HostIdentity{
		"an empty subject":         {provider, ""},
		"a subject of 256 bytes":   {provider, strings.Repeat("s", 256)},
		"a space in the issuer":    {provider + "/a b", "s"},
		"an issuer of 513 bytes":   {provider + strings.Repeat("x", 513-len(provider)), "s"},
		"an issuer of no bytes":    {"", "s"},
		"a subject with a planted": {provider, strings.Repeat("PLANTED", 40)},
	} {
		err := s.CreateLinked(ctx, MemberID(id("z")), bad, Pseudonym(id("z")), at)
		if !errors.Is(err, ErrStore) || !strings.Contains(err.Error(), "23514") || strings.Contains(err.Error(), "PLANTED") {
			t.Errorf("%s: %v, want ErrStore with a CHECK's SQLSTATE and no value", what, err)
		}
	}
	if m := count("member"); m != 2 {
		t.Errorf("%d members after the refusals, want two", m)
	}

	// The database holds a link to a member who is there, at both ends.
	_, err := identity.ExecContext(ctx, `INSERT INTO host_link (host_issuer, host_member_id, member_id) VALUES ($1, 'nobody', $2)`, provider, id("y"))
	if sqlState(err) != "23503" {
		t.Errorf("a link to a member who is not there: %v, want a foreign key's refusal", err)
	}
	if _, err := super.ExecContext(ctx, `DELETE FROM member WHERE member_id = $1`, string(first)); sqlState(err) != "23503" {
		t.Errorf("a member's row deleted before the link: %v, want a foreign key's refusal", err)
	}
	for _, stmt := range []string{
		`DELETE FROM host_link WHERE member_id = '` + string(first) + `'`,
		`DELETE FROM member WHERE member_id = '` + string(first) + `'`,
	} {
		if _, err := super.ExecContext(ctx, stmt); err != nil {
			t.Errorf("%s: %v", stmt, err)
		}
	}
}

func TestAKeyIsRetired(t *testing.T) {
	super, identity, s := setup(t)
	ctx := context.Background()
	at := time.Date(2026, 12, 25, 1, 2, 3, 0, time.UTC)
	const day = 24 * time.Hour
	key := func(c string, created time.Time) SigningKey {
		return SigningKey{ID: id(c), Private: bytes.Repeat([]byte(c), 32), CreatedAt: created}
	}
	live := func(purpose KeyPurpose, now time.Time) (ids []string) {
		t.Helper()
		keys, err := s.SigningKeys(ctx, purpose, now)
		if err != nil {
			t.Fatal(err)
		}
		for _, k := range keys {
			ids = append(ids, k.ID[:1])
		}
		return ids
	}
	seq := func(c string) (n int64) {
		t.Helper()
		if err := super.QueryRowContext(ctx, `SELECT coalesce(retirement_seq, 0) FROM sealed_key WHERE key_id = $1`, id(c)).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	if err := s.RotateSigningKey(ctx, IDToken, key("a", at), at, at.Add(day)); !errors.Is(err, ErrNoKey) {
		t.Errorf("a rotation with no key: %v, want ErrNoKey", err)
	}
	if err := s.RetireSigningKey(ctx, IDToken, at); !errors.Is(err, ErrNothingToRetire) {
		t.Errorf("a retirement with no key: %v, want ErrNothingToRetire", err)
	}
	for _, p := range []struct {
		purpose KeyPurpose
		k       SigningKey
	}{{IDToken, key("a", at)}, {SignInToken, key("s", at)}} {
		if err := s.AddSigningKey(ctx, p.purpose, p.k); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.RetireSigningKey(ctx, IDToken, at); !errors.Is(err, ErrNothingToRetire) {
		t.Errorf("the only key retired: %v, want ErrNothingToRetire", err)
	}

	// The number is one more than the greatest anywhere, a deleted member's included.
	if _, err := super.ExecContext(ctx, `INSERT INTO deletion_tombstone (deleted_member_id, deleted_at, tombstone_seq) VALUES ($1, now(), 41)`, id("t")); err != nil {
		t.Fatal(err)
	}
	if err := s.RotateSigningKey(ctx, IDToken, key("b", at), at, at.Add(day)); err != nil {
		t.Fatal(err)
	}
	if got := seq("a"); got != 42 {
		t.Errorf("the first rotation's number is %d, want 42", got)
	}
	// The key made last comes first, though both were made in the same moment.
	if got := live(IDToken, at); !slices.Equal(got, []string{"b", "a"}) {
		t.Errorf("the live keys in the overlap are %v, want the new one first", got)
	}
	if got := live(IDToken, at.Add(day)); !slices.Equal(got, []string{"b"}) {
		t.Errorf("the live keys at the overlap's end are %v, want the new one alone", got)
	}
	if got := live(SignInToken, at); !slices.Equal(got, []string{"s"}) || seq("s") != 0 {
		t.Errorf("the other purpose's keys are %v, numbered %d; want its one, not retired", got, seq("s"))
	}
	if err := s.RotateSigningKey(ctx, IDToken, key("c", at), at.Add(time.Hour), at.Add(2*day)); !errors.Is(err, ErrRotationInHand) {
		t.Errorf("a rotation in an overlap: %v, want ErrRotationInHand", err)
	}
	if err := s.RetireSigningKey(ctx, IDToken, at.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if got := live(IDToken, at.Add(time.Hour)); !slices.Equal(got, []string{"b"}) || seq("a") != 43 {
		t.Errorf("after the retirement the live keys are %v and the number %d; want the new one and 43", got, seq("a"))
	}
	if err := s.RetireSigningKey(ctx, IDToken, at.Add(time.Hour)); !errors.Is(err, ErrNothingToRetire) {
		t.Errorf("a second retirement: %v, want ErrNothingToRetire", err)
	}

	// Twenty rotations at once make one key.
	var wg sync.WaitGroup
	errs := make([]error, 20)
	for i := range errs {
		wg.Go(func() {
			k := key(string(rune('a'+i%6)), at.Add(2*time.Hour))
			k.ID = strings.Repeat(string(rune('c'+i%20)), 25) + "q"
			errs[i] = s.RotateSigningKey(ctx, IDToken, k, at.Add(2*time.Hour), at.Add(2*time.Hour+day))
		})
	}
	wg.Wait()
	made := 0
	for _, err := range errs {
		if err == nil {
			made++
		} else if !errors.Is(err, ErrRotationInHand) {
			t.Errorf("a rotation beside another: %v, want ErrRotationInHand", err)
		}
	}
	if got := live(IDToken, at.Add(2*time.Hour)); made != 1 || len(got) != 2 {
		t.Errorf("%d of twenty rotations made a key, and %d are live; want one, and two", made, len(got))
	}

	// Twenty keys retired at once, each in a transaction of its own: no number twice.
	names := make([]string, 20)
	for i := range names {
		names[i] = fmt.Sprintf("%s%s", strings.Repeat("w", 25), string(rune('a'+i)))
		if _, err := super.ExecContext(ctx, `INSERT INTO sealed_key (key_id, purpose, private_key_sealed, created_at) VALUES ($1, 'operator_statement', '\x00', now())`, names[i]); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range names {
		wg.Go(func() {
			tx, err := identity.BeginTx(ctx, nil)
			if err != nil {
				t.Error(err)
				return
			}
			defer func() { _ = tx.Rollback() }()
			var n int64
			if err := tx.QueryRowContext(ctx, `SELECT next_revocation_seq() FROM sealed_key WHERE key_id = $1`, name).Scan(&n); err != nil {
				t.Error(err)
				return
			}
			if _, err := tx.ExecContext(ctx, `UPDATE sealed_key SET retired_at = now(), retirement_seq = $2 WHERE key_id = $1`, name, n); err != nil {
				t.Error(err)
				return
			}
			if err := tx.Commit(); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	var numbered, different int
	if err := super.QueryRowContext(ctx, `SELECT count(*), count(DISTINCT retirement_seq) FROM sealed_key WHERE purpose = 'operator_statement' AND retirement_seq > 43`).
		Scan(&numbered, &different); err != nil || numbered != 20 || different != 20 {
		t.Errorf("%d keys numbered with %d numbers, %v; want twenty with twenty", numbered, different, err)
	}

	// What the role may write, the guard and the CHECK still hold: forward only, and whole.
	retired := id("a")
	for _, c := range []struct{ what, stmt, state string }{
		{"a retirement undone", `UPDATE sealed_key SET retired_at = NULL, retirement_seq = NULL WHERE key_id = $1`, "P0001"},
		{"a retirement put later", `UPDATE sealed_key SET retired_at = retired_at + interval '1 second', retirement_seq = 9999 WHERE key_id = $1`, "P0001"},
		{"a retirement numbered lower", `UPDATE sealed_key SET retired_at = retired_at - interval '1 second', retirement_seq = 1 WHERE key_id = $1`, "P0001"},
		{"a retirement moved under its old number", `UPDATE sealed_key SET retired_at = retired_at - interval '1 second' WHERE key_id = $1`, "P0001"},
		{"a date without a number", `UPDATE sealed_key SET retired_at = now() WHERE key_id <> $1 AND retired_at IS NULL`, "23514"},
		{"another column", `UPDATE sealed_key SET created_at = now() WHERE key_id = $1`, "42501"},
		{"the key itself", `UPDATE sealed_key SET private_key_sealed = '\x00' WHERE key_id = $1`, "42501"},
	} {
		if _, err := identity.ExecContext(ctx, c.stmt, retired); sqlState(err) != c.state {
			t.Errorf("%s: %v, want SQLSTATE %s", c.what, err, c.state)
		}
	}
	conn, err := identity.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, `BEGIN ISOLATION LEVEL REPEATABLE READ`); err != nil {
		t.Fatal(err)
	}
	_, err = conn.ExecContext(ctx, `SELECT next_revocation_seq() FROM sealed_key LIMIT 1`)
	if sqlState(err) != "25000" {
		t.Errorf("a number under REPEATABLE READ: %v, want SQLSTATE 25000", err)
	}
	if _, err := conn.ExecContext(ctx, `ROLLBACK`); err != nil {
		t.Fatal(err)
	}
}
