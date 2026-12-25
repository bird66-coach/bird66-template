package member

import (
	"errors"
	"strings"
	"testing"
	"time"

	storemember "mentor.example/server/storage/member"
)

var person = storemember.HostIdentity{Issuer: "https://login.example.test", Subject: "PLANTED-SUBJECT-0001"}

// TestAnAccountIsNeverLinkedByEmail holds AD-17: the link is the issuer's word for a person,
// and an address joins nobody to anything, from either side.
func TestAnAccountIsNeverLinkedByEmail(t *testing.T) {
	w, _ := signedIn(t)
	theirs := w.store.Rows[alice]

	for _, address := range []string{alice, strings.ToUpper(alice), " " + alice + " "} {
		if token, err := w.SignInByHost(t.Context(), person, address, ip); !errors.Is(err, ErrTaken) || token != "" {
			t.Errorf("a verified address that is a member's, as %q: %q, %v; want ErrTaken", address, token, err)
		}
	}
	if len(w.store.Links) != 0 || len(w.store.Names) != 1 {
		t.Fatalf("a refusal left %d links and %d members", len(w.store.Links), len(w.store.Names))
	}

	// An address the provider does not vouch for is not even looked up.
	calls := w.store.Calls
	token, err := w.SignInByHost(t.Context(), person, "", ip)
	if err != nil {
		t.Fatal(err)
	}
	if got := w.store.Calls - calls; got != 2 {
		t.Errorf("%d questions to the store; want the link and the new row alone", got)
	}
	se := w.session(t, token)
	if se.Member == theirs || se.Member != w.store.Links[person] {
		t.Errorf("signed in as %q; want a new member, and not %q", se.Member, theirs)
	}
	if again := w.session(t, must(w.SignInByHost(t.Context(), person, "", ip))(t)); again.Member != se.Member {
		t.Errorf("the second sign-in is %q, the first %q", again.Member, se.Member)
	}
	// A person who is linked is not asked about an address that has since become a member's.
	if again := w.session(t, must(w.SignInByHost(t.Context(), person, alice, ip))(t)); again.Member != se.Member {
		t.Errorf("a linked person with a member's address is %q, want %q", again.Member, se.Member)
	}

	// The address a new member came with is kept nowhere, so a code sent to it opens an
	// account of its own.
	bob := storemember.HostIdentity{Issuer: person.Issuer, Subject: "bob"}
	came := w.session(t, must(w.SignInByHost(t.Context(), bob, "bob@example.test", ip))(t))
	if login, err := w.store.LoginIdentifierOf(t.Context(), came.Member); err != nil || login != "" {
		t.Errorf("the new member's address is %q, %v; want none", login, err)
	}
	held, code := w.coded(t, "bob@example.test")
	if byCode := w.session(t, w.verify(t, held, code, nil)); byCode.Member == came.Member {
		t.Error("an emailed code opened the account that came through the provider")
	}

	// A lost race uses the member who is there.
	w.store.Lose = "winner"
	if _, err := w.SignInByHost(t.Context(), storemember.HostIdentity{Issuer: person.Issuer, Subject: "raced"}, "", ip); err != nil {
		t.Errorf("a lost race: %v", err)
	}
	if got := w.store.Links[storemember.HostIdentity{Issuer: person.Issuer, Subject: "raced"}]; got != "winner" {
		t.Errorf("after a lost race the link is to %q", got)
	}
	w.store.Lose = ""

	w.store.Err = errPlanted
	if _, err := w.SignInByHost(t.Context(), person, "", ip); !errors.Is(err, ErrUnavailable) {
		t.Errorf("a store that fails: %v, want ErrUnavailable", err)
	}
	if log := w.log.String(); strings.Contains(log, "PLANTED") || strings.Contains(log, "example.test") {
		t.Errorf("the log names somebody: %s", log)
	}
}

// must is a token, or the test's end.
func must(token string, err error) func(*testing.T) string {
	return func(t *testing.T) string {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
}

func TestTheSignUpLimitHoldsTheProviderToo(t *testing.T) {
	w := open(t)
	who := func(i int) storemember.HostIdentity {
		return storemember.HostIdentity{Issuer: person.Issuer, Subject: strings.Repeat("s", i+1)}
	}
	for i := range signUpsByIP.Max {
		must(w.SignInByHost(t.Context(), who(i), "", ip))(t)
	}
	if _, err := w.SignInByHost(t.Context(), who(signUpsByIP.Max), "", ip); !errors.Is(err, ErrTooMany) {
		t.Errorf("one sign-up past the limit: %v, want ErrTooMany", err)
	}
	must(w.SignInByHost(t.Context(), who(0), "", ip))(t)
	must(w.SignInByHost(t.Context(), who(signUpsByIP.Max), "", "192.0.2.9"))(t)
}

func TestTheSignInKeyRotates(t *testing.T) {
	w := open(t)
	if err := w.Keys.Rotate(t.Context()); !errors.Is(err, ErrNoKey) {
		t.Errorf("a rotation before the first key: %v, want ErrNoKey", err)
	}
	if st, err := w.Keys.State(t.Context()); err != nil || !st.Since.IsZero() || !st.Until.IsZero() {
		t.Errorf("the state before the first key is %+v, %v", st, err)
	}
	held, code := w.coded(t, alice)
	w.verify(t, held, code, nil)
	if err := w.Keys.Retire(t.Context()); !errors.Is(err, ErrNothingToRetire) {
		t.Errorf("the only key retired: %v, want ErrNothingToRetire", err)
	}
	start := w.clock()
	old := must(w.signedIn(t.Context(), w.store.Rows[alice]))(t)
	if err := w.Keys.Rotate(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := w.Keys.Rotate(t.Context()); !errors.Is(err, ErrRotationInHand) {
		t.Errorf("a second rotation: %v, want ErrRotationInHand", err)
	}
	if st, err := w.Keys.State(t.Context()); err != nil || !st.Since.Equal(start) || !st.Until.Equal(start.Add(30*24*time.Hour)) {
		t.Errorf("the state in the overlap is %+v, %v", st, err)
	}
	fresh := must(w.signedIn(t.Context(), w.store.Rows[alice]))(t)
	if strings.Split(old, ".")[0] == strings.Split(fresh, ".")[0] {
		t.Error("the old key signed after the rotation")
	}

	// The old key is accepted for as long as a token it signed can live, and no longer. The
	// token of its last moment ends with it.
	w.pass(30*24*time.Hour - time.Second)
	if _, err := w.Check(t.Context(), old); err != nil {
		t.Errorf("an old key's token in its last second: %v", err)
	}
	if live, err := w.Keys.Live(t.Context(), false); err != nil || len(live) != 2 {
		t.Errorf("%d keys a second before the overlap ends, %v; want two", len(live), err)
	}
	w.pass(time.Second)
	if live, err := w.Keys.Live(t.Context(), false); err != nil || len(live) != 1 {
		t.Errorf("%d keys when the overlap has ended, %v; want one", len(live), err)
	}

	// Stopped at once, the old key's tokens are refused and the new one's are not.
	w.now = start.Add(40 * 24 * time.Hour)
	old = must(w.signedIn(t.Context(), w.store.Rows[alice]))(t)
	if err := w.Keys.Rotate(t.Context()); err != nil {
		t.Fatal(err)
	}
	fresh = must(w.signedIn(t.Context(), w.store.Rows[alice]))(t)
	if _, err := w.Check(t.Context(), old); err != nil {
		t.Errorf("an old key's token in the overlap: %v", err)
	}
	if err := w.Keys.Retire(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Check(t.Context(), old); !errors.Is(err, ErrSignedOut) {
		t.Errorf("a stopped key's token: %v, want ErrSignedOut", err)
	}
	if _, err := w.Check(t.Context(), fresh); err != nil {
		t.Errorf("the new key's token: %v", err)
	}
	for _, line := range []string{"signing key rotated", "signing key retired"} {
		if !strings.Contains(w.log.String(), `msg="`+line+`" purpose=sign_in_token`) {
			t.Errorf("the log does not say %q", line)
		}
	}

	// A store that fails leaves nothing assumed: the keys are read again.
	w.store.Err = errPlanted
	if err := w.Keys.Rotate(t.Context()); !errors.Is(err, ErrUnavailable) {
		t.Errorf("a store that fails: %v, want ErrUnavailable", err)
	}
	if _, err := w.Check(t.Context(), fresh); !errors.Is(err, ErrUnavailable) {
		t.Errorf("a check while the store fails: %v, want ErrUnavailable", err)
	}
	w.store.Err = nil
	if _, err := w.Check(t.Context(), fresh); err != nil {
		t.Errorf("a check once the store answers: %v", err)
	}
}
