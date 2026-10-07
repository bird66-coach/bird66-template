package roles

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"mentor.example/server/storage/secret"
)

type stubConn struct{ driver.Conn }

type stub struct {
	err   error
	calls int
}

func (s *stub) Connect(context.Context) (driver.Conn, error) {
	s.calls++
	if s.err != nil {
		return nil, s.err
	}
	return stubConn{}, nil
}

func (s *stub) Driver() driver.Driver { return nil }

func pgErr(code string) error { return &pgconn.PgError{Code: code} }

// pools builds a login from stubs and a Pools holding its flag.
func pools(current, previous *stub) (*login, *Pools) {
	l := &login{current: current, usedPrevious: &atomic.Bool{}}
	if previous != nil {
		l.previous = previous
	}
	return l, &Pools{flags: map[Kind]*atomic.Bool{Console: l.usedPrevious}}
}

func TestTheCurrentSecretIsTriedFirst(t *testing.T) {
	current, previous := &stub{}, &stub{}
	l, p := pools(current, previous)
	if _, err := l.Connect(context.Background()); err != nil {
		t.Fatal(err)
	}
	if current.calls != 1 || previous.calls != 0 {
		t.Errorf("current called %d times, previous %d; want 1 and 0", current.calls, previous.calls)
	}
	if p.UsingPrevious() {
		t.Error("UsingPrevious after a current login")
	}
}

func TestThePreviousSecretLogsInWhenTheCurrentIsRefused(t *testing.T) {
	current, previous := &stub{err: pgErr("28P01")}, &stub{}
	l, p := pools(current, previous)
	if _, err := l.Connect(context.Background()); err != nil {
		t.Fatalf("Connect = %v, want the previous secret's login", err)
	}
	if previous.calls != 1 {
		t.Errorf("previous called %d times, want 1", previous.calls)
	}
	if !p.UsingPrevious() {
		t.Error("UsingPrevious is false after a previous-secret login")
	}
}

func TestThePreviousSecretIsTriedOnlyOnAnInvalidPassword(t *testing.T) {
	for _, refusal := range []error{pgErr("28000"), pgErr("3D000"), pgErr("42501"), errors.New("plain")} {
		current, previous := &stub{err: refusal}, &stub{}
		l, _ := pools(current, previous)
		_, err := l.Connect(context.Background())
		if previous.calls != 0 {
			t.Errorf("%v: the previous secret was tried", refusal)
		}
		if !errors.Is(err, refusal) {
			t.Errorf("%v: Connect = %v, want the error back", refusal, err)
		}
	}
}

func TestARefusedLoginIsNamed(t *testing.T) {
	cases := []struct {
		name     string
		current  error
		previous *stub
		refused  bool
	}{
		{"28P01 from both", pgErr("28P01"), &stub{err: pgErr("28P01")}, true},
		{"28P01 with no previous", pgErr("28P01"), nil, true},
		{"28000", pgErr("28000"), nil, true},
		{"3D000", pgErr("3D000"), nil, false},
	}
	for _, c := range cases {
		l, _ := pools(&stub{err: c.current}, c.previous)
		_, err := l.Connect(context.Background())
		if errors.Is(err, ErrLoginRefused) != c.refused {
			t.Errorf("%s: errors.Is(err, ErrLoginRefused) = %v, want %v", c.name, !c.refused, c.refused)
		}
	}
}

func TestUsingPreviousFollowsTheLastLogin(t *testing.T) {
	current, previous := &stub{err: pgErr("28P01")}, &stub{}
	l, p := pools(current, previous)
	if _, err := l.Connect(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !p.UsingPrevious() {
		t.Error("UsingPrevious is false after a previous-secret login")
	}
	current.err = nil
	if _, err := l.Connect(context.Background()); err != nil {
		t.Fatal(err)
	}
	if p.UsingPrevious() {
		t.Error("UsingPrevious is still true after a current login")
	}
}

func TestTheBaseURLMayCarryNoCredentials(t *testing.T) {
	s := secret.Secrets{Current: []byte("ROLES-TEST-SECRET-0001-xxxxxxxxxxxxxxxxx")}
	for _, u := range []string{
		"postgres://someone@localhost:5432/app",
		"postgres://someone:pw@localhost:5432/app",
	} {
		if _, err := Open(u, "t1_1_", s); err == nil {
			t.Errorf("Open accepted a base URL with credentials")
		} else if strings.Contains(err.Error(), "someone") {
			t.Errorf("Open's error carries the URL: %v", err)
		}
	}
	for _, prefix := range []string{"T1_1_", "t1_1", "t" + strings.Repeat("a", 47) + "_"} {
		if _, err := Open("postgres://localhost:5432/app", prefix, s); err == nil {
			t.Errorf("Open accepted the prefix %q (%d bytes)", prefix, len(prefix))
		}
	}
	if _, err := Open("postgres://localhost:5432/app", "t1_1_", secret.Secrets{Current: []byte(strings.Repeat("s", 31))}); err == nil {
		t.Error("Open accepted a 31-byte secret")
	}
	p, err := Open("postgres://localhost:5432/app", "t1_1_", s)
	if err != nil {
		t.Fatalf("Open refused a valid base URL and prefix: %v", err)
	}
	if p.DB(Owner) != nil || p.DB(Console) == nil {
		t.Error("DB(Owner) is not nil, or DB(Console) is")
	}
	_ = p.Close()
}

func TestLoginRefusedMatchesBothCodes(t *testing.T) {
	for _, c := range []struct {
		name string
		err  error
		want bool
	}{
		{"28P01", pgErr("28P01"), true},
		{"28000", pgErr("28000"), true},
		{"28P01 wrapped", fmt.Errorf("connect: %w", pgErr("28P01")), true},
		{"28000 wrapped", fmt.Errorf("connect: %w", pgErr("28000")), true},
		{"3D000", pgErr("3D000"), false},
		{"42501", pgErr("42501"), false},
		{"a plain error", errors.New("dial tcp: connection refused"), false},
		{"nil", nil, false},
	} {
		if got := LoginRefused(c.err); got != c.want {
			t.Errorf("%s: LoginRefused = %v, want %v", c.name, got, c.want)
		}
	}
}
