package operator

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"

	"mentor.example/server/identity/passkey/passkeytest"
	storeop "mentor.example/server/storage/operator"
)

const (
	testOrigin = "https://console.example.test"
	testRPID   = "console.example.test"
	testEmail  = "operator@example.test"
)

// memStore is the store in memory. beforeCreate, when set, runs inside CreateOperator
// before the write; fail, when set, is what every read returns.
type memStore struct {
	mu           sync.Mutex
	op           *storeop.Operator
	creds        []storeop.Credential
	beforeCreate func()
	fail         error
	failOfAll    error // what Credentials alone returns
}

func (m *memStore) Operator(context.Context) (storeop.Operator, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail != nil {
		return storeop.Operator{}, m.fail
	}
	if m.op == nil {
		return storeop.Operator{}, storeop.ErrNoOperator
	}
	return *m.op, nil
}

func (m *memStore) CreateOperator(_ context.Context, o storeop.Operator) (storeop.Operator, error) {
	if m.beforeCreate != nil {
		m.beforeCreate()
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.op == nil {
		m.op = &o
	}
	return *m.op, nil
}

func (m *memStore) Credentials(_ context.Context, id string) ([]storeop.Credential, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []storeop.Credential
	for _, c := range m.creds {
		if c.OperatorID == id {
			out = append(out, c)
		}
	}
	return out, m.failOfAll
}

func (m *memStore) Credential(_ context.Context, id []byte) (storeop.Credential, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail != nil {
		return storeop.Credential{}, m.fail
	}
	for _, c := range m.creds {
		if bytes.Equal(c.ID, id) {
			return c, nil
		}
	}
	return storeop.Credential{}, storeop.ErrNoCredential
}

func (m *memStore) AddCredential(_ context.Context, c storeop.Credential) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.creds = append(m.creds, c)
	return nil
}

// clock is a settable time.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.now }
func (c *clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// door is a service under test with the codes it has sent. sendErr, when set, is what the
// sender returns, and nothing is recorded as sent.
type door struct {
	*Service
	store   *memStore
	clock   *clock
	mu      sync.Mutex
	sent    []string
	sendErr error
}

func newDoor(t *testing.T) *door {
	t.Helper()
	d := &door{store: &memStore{}, clock: &clock{now: time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)}}
	svc, err := New(d.store, func(_ context.Context, to, subject, body string) error {
		if to != testEmail {
			t.Errorf("a code was sent to %q", to)
		}
		d.mu.Lock()
		defer d.mu.Unlock()
		if d.sendErr != nil {
			return d.sendErr
		}
		d.sent = append(d.sent, regexp.MustCompile(`[0-9]{6}`).FindString(body))
		return nil
	}, Settings{RPID: testRPID, Origin: testOrigin, OperatorEmail: testEmail, Now: d.clock.Now})
	if err != nil {
		t.Fatal(err)
	}
	d.Service = svc
	return d
}

func (d *door) lastCode(t *testing.T) string {
	t.Helper()
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.sent) == 0 || d.sent[len(d.sent)-1] == "" {
		t.Fatal("no code was sent")
	}
	return d.sent[len(d.sent)-1]
}

// ticket sends a code and verifies it.
func (d *door) ticket(t *testing.T) string {
	t.Helper()
	if err := d.SendCode(context.Background()); err != nil {
		t.Fatalf("SendCode: %v", err)
	}
	tk, err := d.VerifyCode(d.lastCode(t))
	if err != nil {
		t.Fatalf("VerifyCode: %v", err)
	}
	return tk
}

// enrol registers a's passkey through the code path and returns the session.
func (d *door) enrol(t *testing.T, a *passkeytest.Authenticator) string {
	t.Helper()
	ctx := context.Background()
	tk := d.ticket(t)
	opts, cer, err := d.BeginRegistration(ctx, tk)
	if err != nil {
		t.Fatalf("BeginRegistration: %v", err)
	}
	sess, err := d.FinishRegistration(ctx, tk, cer, a.Create(t, opts))
	if err != nil {
		t.Fatalf("FinishRegistration: %v", err)
	}
	return sess
}

func (d *door) signIn(t *testing.T, a *passkeytest.Authenticator) (string, error) {
	t.Helper()
	opts, cer, err := d.BeginSignIn()
	if err != nil {
		t.Fatalf("BeginSignIn: %v", err)
	}
	return d.FinishSignIn(context.Background(), cer, a.Get(t, opts))
}

func TestEnrolmentAndSignIn(t *testing.T) {
	d := newDoor(t)
	ctx := context.Background()
	if st, err := d.State(ctx); err != nil || st.Enrolled {
		t.Fatalf("State before enrolment = %+v, %v", st, err)
	}
	a := passkeytest.New(t, testRPID, testOrigin)
	sess := d.enrol(t, a)
	if op, ok := d.Session(sess); !ok || op != d.store.op.ID {
		t.Fatalf("the registration's session = %q, %v", op, ok)
	}
	if d.store.op.LoginIdentifier != testEmail || d.store.op.Role != Role {
		t.Fatalf("the operator row is %+v", *d.store.op)
	}
	if len(d.store.creds) != 1 || !d.store.creds[0].BackupEligible || !bytes.Equal(d.store.creds[0].ID, a.ID) {
		t.Fatalf("the stored credentials are %+v", d.store.creds)
	}
	if st, _ := d.State(ctx); !st.Enrolled {
		t.Fatal("State after enrolment is not enrolled")
	}
	a.Count = 1
	signed, err := d.signIn(t, a)
	if err != nil {
		t.Fatalf("sign-in: %v", err)
	}
	if op, ok := d.Session(signed); !ok || op != d.store.op.ID {
		t.Fatalf("the sign-in's session = %q, %v", op, ok)
	}
	// A second device enrols through the code path and keeps the same operator row.
	b := passkeytest.New(t, testRPID, testOrigin)
	d.clock.Advance(SendInterval)
	d.enrol(t, b)
	if len(d.store.creds) != 2 {
		t.Fatalf("a second passkey: %d credentials", len(d.store.creds))
	}
	if _, err := d.signIn(t, b); err != nil {
		t.Fatalf("sign-in with the second passkey: %v", err)
	}
}

// TestTheConsoleOffersTheLibrarysAlgorithms: the member's door has a list of its own, and
// the console's stays as it was.
func TestTheConsoleOffersTheLibrarysAlgorithms(t *testing.T) {
	d := newDoor(t)
	raw, _, err := d.BeginRegistration(context.Background(), d.ticket(t))
	if err != nil {
		t.Fatal(err)
	}
	var options struct {
		PublicKey struct {
			Parameters []protocol.CredentialParameter `json:"pubKeyCredParams"`
		} `json:"publicKey"`
	}
	if err := json.Unmarshal(raw, &options); err != nil {
		t.Fatal(err)
	}
	if got, want := options.PublicKey.Parameters, webauthn.CredentialParametersDefault(); len(got) < 4 || !reflect.DeepEqual(got, want) {
		t.Errorf("the console offers %v, want the library's %v", got, want)
	}
}

func TestTheCodeRules(t *testing.T) {
	ctx := context.Background()
	t.Run("five wrong attempts spend the code", func(t *testing.T) {
		d := newDoor(t)
		if err := d.SendCode(ctx); err != nil {
			t.Fatal(err)
		}
		code := d.lastCode(t)
		wrong := "000000"
		if code == wrong {
			wrong = "111111"
		}
		for i := 1; i < CodeAttempts; i++ {
			if _, err := d.VerifyCode(wrong); !errors.Is(err, ErrCodeWrong) {
				t.Fatalf("wrong attempt %d: %v", i, err)
			}
		}
		if _, err := d.VerifyCode(wrong); !errors.Is(err, ErrCodeSpent) {
			t.Fatalf("the fifth wrong attempt: %v, want ErrCodeSpent", err)
		}
		if _, err := d.VerifyCode(code); !errors.Is(err, ErrCodeSpent) {
			t.Fatalf("the right code after five wrong ones: %v, want ErrCodeSpent", err)
		}
		if CodeAttempts != 5 {
			t.Fatalf("CodeAttempts = %d, want 5", CodeAttempts)
		}
	})
	t.Run("the code expires at ten minutes", func(t *testing.T) {
		d := newDoor(t)
		if err := d.SendCode(ctx); err != nil {
			t.Fatal(err)
		}
		d.clock.Advance(10 * time.Minute)
		if _, err := d.VerifyCode(d.lastCode(t)); !errors.Is(err, ErrCodeSpent) {
			t.Fatalf("a ten-minute-old code: %v, want ErrCodeSpent", err)
		}
		d2 := newDoor(t)
		if err := d2.SendCode(ctx); err != nil {
			t.Fatal(err)
		}
		d2.clock.Advance(10*time.Minute - time.Second)
		if _, err := d2.VerifyCode(d2.lastCode(t)); err != nil {
			t.Fatalf("a code just inside ten minutes: %v", err)
		}
	})
	t.Run("a code works once", func(t *testing.T) {
		d := newDoor(t)
		if err := d.SendCode(ctx); err != nil {
			t.Fatal(err)
		}
		code := d.lastCode(t)
		if _, err := d.VerifyCode(code); err != nil {
			t.Fatal(err)
		}
		if _, err := d.VerifyCode(code); !errors.Is(err, ErrCodeSpent) {
			t.Fatalf("a used code: %v, want ErrCodeSpent", err)
		}
	})
	t.Run("a new code replaces the old", func(t *testing.T) {
		d := newDoor(t)
		if err := d.SendCode(ctx); err != nil {
			t.Fatal(err)
		}
		old := d.lastCode(t)
		d.clock.Advance(SendInterval)
		if err := d.SendCode(ctx); err != nil {
			t.Fatal(err)
		}
		if fresh := d.lastCode(t); fresh != old {
			if _, err := d.VerifyCode(old); err == nil {
				t.Fatal("the replaced code still works")
			}
		}
	})
	t.Run("the send limits", func(t *testing.T) {
		d := newDoor(t)
		if err := d.SendCode(ctx); err != nil {
			t.Fatal(err)
		}
		if err := d.SendCode(ctx); !errors.Is(err, ErrRateLimited) {
			t.Fatalf("a second send inside a minute: %v, want ErrRateLimited", err)
		}
		for i := 2; i <= SendsPerHour; i++ {
			d.clock.Advance(SendInterval)
			if err := d.SendCode(ctx); err != nil {
				t.Fatalf("send %d: %v", i, err)
			}
		}
		d.clock.Advance(SendInterval)
		if err := d.SendCode(ctx); !errors.Is(err, ErrRateLimited) {
			t.Fatalf("a sixth send inside the hour: %v, want ErrRateLimited", err)
		}
		d.clock.Advance(time.Hour)
		if err := d.SendCode(ctx); err != nil {
			t.Fatalf("a send an hour later: %v", err)
		}
	})
	t.Run("a failed send keeps the live code and is not counted", func(t *testing.T) {
		d := newDoor(t)
		if err := d.SendCode(ctx); err != nil {
			t.Fatal(err)
		}
		code := d.lastCode(t)
		d.clock.Advance(SendInterval)
		d.mu.Lock()
		d.sendErr = errors.New("relay down")
		d.mu.Unlock()
		for i := 0; i < SendsPerHour; i++ {
			if err := d.SendCode(ctx); err == nil || errors.Is(err, ErrRateLimited) {
				t.Fatalf("failed send %d: %v, want the relay's error", i+1, err)
			}
		}
		d.mu.Lock()
		d.sendErr = nil
		d.mu.Unlock()
		if err := d.SendCode(ctx); err != nil {
			t.Fatalf("a send after the relay came back: %v", err)
		}
		if fresh := d.lastCode(t); fresh == code {
			t.Fatal("no new code was sent")
		}
		// The code that arrived stayed live through the failures, until the new one replaced it.
		d2 := newDoor(t)
		if err := d2.SendCode(ctx); err != nil {
			t.Fatal(err)
		}
		arrived := d2.lastCode(t)
		d2.clock.Advance(SendInterval)
		d2.mu.Lock()
		d2.sendErr = errors.New("relay down")
		d2.mu.Unlock()
		if err := d2.SendCode(ctx); err == nil {
			t.Fatal("a failed send reported success")
		}
		if _, err := d2.VerifyCode(arrived); err != nil {
			t.Fatalf("the code that arrived was spent by a failed send: %v", err)
		}
	})
	t.Run("the compare is constant-time", func(t *testing.T) {
		src, err := os.ReadFile("operator.go")
		if err != nil {
			t.Fatal(err)
		}
		body := string(src)
		start := strings.Index(body, "func (s *Service) VerifyCode(")
		if start < 0 {
			t.Fatal("VerifyCode not found")
		}
		fn := body[start:]
		if end := strings.Index(fn, "\n}\n"); end > 0 {
			fn = fn[:end]
		}
		// The one compare is the library's, over the whole code; no plain compare of the
		// value sits beside it.
		if !strings.Contains(fn, "subtle.ConstantTimeCompare([]byte(strings.TrimSpace(code)), []byte(c.value))") ||
			strings.Contains(fn, "== c.value") || strings.Contains(fn, "!= c.value") || strings.Contains(fn, "c.value ==") || strings.Contains(fn, "c.value !=") {
			t.Fatalf("VerifyCode does not compare in constant time:\n%s", fn)
		}
	})
	t.Run("six digits", func(t *testing.T) {
		d := newDoor(t)
		if err := d.SendCode(ctx); err != nil {
			t.Fatal(err)
		}
		if !regexp.MustCompile(`^[0-9]{6}$`).MatchString(d.lastCode(t)) {
			t.Fatalf("the code is %q", d.lastCode(t))
		}
	})
}

func TestTheCeremonyRefusals(t *testing.T) {
	ctx := context.Background()
	t.Run("a wrong origin", func(t *testing.T) {
		d := newDoor(t)
		a := passkeytest.New(t, testRPID, testOrigin)
		a.Origin = "https://app.example.test"
		tk := d.ticket(t)
		opts, cer, _ := d.BeginRegistration(ctx, tk)
		if _, err := d.FinishRegistration(ctx, tk, cer, a.Create(t, opts)); !errors.Is(err, ErrCeremony) {
			t.Fatalf("a registration from another origin: %v", err)
		}
	})
	t.Run("a wrong relying party", func(t *testing.T) {
		d := newDoor(t)
		a := passkeytest.New(t, testRPID, testOrigin)
		a.RPID = "app.example.test"
		tk := d.ticket(t)
		opts, cer, _ := d.BeginRegistration(ctx, tk)
		if _, err := d.FinishRegistration(ctx, tk, cer, a.Create(t, opts)); !errors.Is(err, ErrCeremony) {
			t.Fatalf("a registration for another relying party: %v", err)
		}
	})
	t.Run("an expired challenge", func(t *testing.T) {
		d := newDoor(t)
		a := passkeytest.New(t, testRPID, testOrigin)
		d.enrol(t, a)
		opts, cer, _ := d.BeginSignIn()
		d.clock.Advance(CeremonyLifetime)
		if _, err := d.FinishSignIn(ctx, cer, a.Get(t, opts)); !errors.Is(err, ErrCeremony) {
			t.Fatalf("a sign-in after the ceremony expired: %v", err)
		}
	})
	t.Run("a replayed challenge", func(t *testing.T) {
		d := newDoor(t)
		a := passkeytest.New(t, testRPID, testOrigin)
		d.enrol(t, a)
		opts, cer, _ := d.BeginSignIn()
		body := a.Get(t, opts)
		if _, err := d.FinishSignIn(ctx, cer, body); err != nil {
			t.Fatal(err)
		}
		if _, err := d.FinishSignIn(ctx, cer, body); !errors.Is(err, ErrCeremony) {
			t.Fatalf("a replayed sign-in: %v", err)
		}
	})
	t.Run("an unknown credential", func(t *testing.T) {
		d := newDoor(t)
		a := passkeytest.New(t, testRPID, testOrigin)
		d.enrol(t, a)
		stranger := passkeytest.New(t, testRPID, testOrigin)
		stranger.UserHandle = a.UserHandle
		if _, err := d.signIn(t, stranger); !errors.Is(err, ErrUnknownCredential) {
			t.Fatalf("an unregistered passkey: %v", err)
		}
	})
	t.Run("a clone warning", func(t *testing.T) {
		d := newDoor(t)
		a := passkeytest.New(t, testRPID, testOrigin)
		a.Count = 7
		d.enrol(t, a)
		// No sign count is stored, so a counter that goes back to 0 signs in, as a synced
		// passkey does; the refusal of a flagged credential is checked on its own.
		a.Count = 0
		if _, err := d.signIn(t, a); err != nil {
			t.Fatalf("a counter of 0: %v", err)
		}
		if err := checkClone(cloneResult(true)); !errors.Is(err, ErrCloneWarning) {
			t.Fatalf("a clone warning: %v, want ErrCloneWarning", err)
		}
		if err := checkClone(cloneResult(false)); err != nil {
			t.Fatalf("no clone warning: %v", err)
		}
	})
	t.Run("a changed operator address", func(t *testing.T) {
		d := newDoor(t)
		d.store.op = &storeop.Operator{ID: "op0001", LoginIdentifier: "earlier@example.test", Role: Role}
		tk := d.ticket(t)
		if _, _, err := d.BeginRegistration(ctx, tk); !errors.Is(err, ErrEmailChanged) {
			t.Fatalf("enrolment under a changed address: %v, want ErrEmailChanged", err)
		}
	})
	t.Run("a registration that lost the race for the operator row", func(t *testing.T) {
		d := newDoor(t)
		a := passkeytest.New(t, testRPID, testOrigin)
		tk := d.ticket(t)
		opts, cer, err := d.BeginRegistration(ctx, tk)
		if err != nil {
			t.Fatal(err)
		}
		// Between this registration's read and its write, another made the row.
		d.store.beforeCreate = func() {
			d.store.mu.Lock()
			defer d.store.mu.Unlock()
			if d.store.op == nil {
				d.store.op = &storeop.Operator{ID: "op-other", LoginIdentifier: testEmail, Role: Role}
			}
		}
		if _, err := d.FinishRegistration(ctx, tk, cer, a.Create(t, opts)); !errors.Is(err, ErrCeremony) {
			t.Fatalf("a registration under another row's identifier: %v, want ErrCeremony", err)
		}
		if len(d.store.creds) != 0 {
			t.Fatalf("a credential was stored against a row that is not there: %+v", d.store.creds)
		}
		if !d.TicketLive(tk) {
			t.Fatal("the ticket was spent by the lost race")
		}
	})
	t.Run("a store failure at sign-in is not an unknown credential", func(t *testing.T) {
		d := newDoor(t)
		a := passkeytest.New(t, testRPID, testOrigin)
		d.enrol(t, a)
		d.store.mu.Lock()
		d.store.fail = storeop.ErrStore
		d.store.mu.Unlock()
		if _, err := d.signIn(t, a); !errors.Is(err, ErrStore) {
			t.Fatalf("a sign-in with the store down: %v, want ErrStore", err)
		}
		d.store.mu.Lock()
		d.store.fail, d.store.failOfAll = nil, storeop.ErrStore
		d.store.mu.Unlock()
		if _, err := d.signIn(t, a); !errors.Is(err, ErrStore) {
			t.Fatalf("a sign-in with the operator's passkeys unread: %v, want ErrStore", err)
		}
	})
	t.Run("the ceremonies are bounded", func(t *testing.T) {
		d := newDoor(t)
		for i := 0; i < MaxCeremonies; i++ {
			if _, _, err := d.BeginSignIn(); err != nil {
				t.Fatalf("begin %d: %v", i+1, err)
			}
		}
		if _, _, err := d.BeginSignIn(); !errors.Is(err, ErrRateLimited) {
			t.Fatalf("begin %d: %v, want ErrRateLimited", MaxCeremonies+1, err)
		}
		d.clock.Advance(CeremonyLifetime)
		if _, _, err := d.BeginSignIn(); err != nil {
			t.Fatalf("a begin after the ceremonies expired: %v", err)
		}
		if MaxCeremonies != 64 {
			t.Fatalf("MaxCeremonies = %d, want 64", MaxCeremonies)
		}
	})
	t.Run("a registration needs its ticket", func(t *testing.T) {
		d := newDoor(t)
		if _, _, err := d.BeginRegistration(ctx, "no-such-ticket"); !errors.Is(err, ErrNoTicket) {
			t.Fatalf("a registration with no ticket: %v", err)
		}
	})
}

func TestSessionsExpire(t *testing.T) {
	d := newDoor(t)
	a := passkeytest.New(t, testRPID, testOrigin)
	sess := d.enrol(t, a)
	d.clock.Advance(SessionLifetime - time.Second)
	if _, ok := d.Session(sess); !ok {
		t.Fatal("a session just inside eight hours has ended")
	}
	d.clock.Advance(time.Second)
	if _, ok := d.Session(sess); ok {
		t.Fatal("a session outlived eight hours")
	}
	if SessionLifetime != 8*time.Hour {
		t.Fatalf("SessionLifetime = %v, want eight hours", SessionLifetime)
	}
	signed, err := d.signIn(t, a)
	if err != nil {
		t.Fatal(err)
	}
	d.SignOut(signed)
	if _, ok := d.Session(signed); ok {
		t.Fatal("a session survived sign-out")
	}
}

func cloneResult(flagged bool) *webauthn.Credential {
	c := &webauthn.Credential{}
	c.Authenticator.CloneWarning = flagged
	return c
}
