package member

import (
	"errors"
	"strings"
	"testing"

	storemember "mentor.example/server/storage/member"
)

// TestAClosedSignUpMakesNobody: while sign-up is closed a right code and a host's word make no
// member, and whoever is there already signs in by either.
func TestAClosedSignUpMakesNobody(t *testing.T) {
	w := open(t)
	known, code := w.coded(t, alice)
	w.verify(t, known, code, nil)
	must(w.SignInByHost(t.Context(), person, "", ip))(t)
	w.full = true

	held, code := w.coded(t, "new@example.test")
	for range 3 { // the challenge is as it was: no attempt is spent
		if token := w.verify(t, held, code, ErrSignUpClosed); token != "" {
			t.Error("a closed sign-up gave a token")
		}
	}
	newcomer := storemember.HostIdentity{Issuer: person.Issuer, Subject: "newcomer"}
	if token, err := w.SignInByHost(t.Context(), newcomer, "", ip); !errors.Is(err, ErrSignUpClosed) || token != "" {
		t.Errorf("a new link: %q, %v; want ErrSignUpClosed", token, err)
	}
	if len(w.store.Names) != 2 || len(w.store.Links) != 1 || len(w.store.Rows) != 1 {
		t.Errorf("%d members, %d addresses and %d links; want what was there before", len(w.store.Names), len(w.store.Rows), len(w.store.Links))
	}

	again, aliceCode := w.coded(t, alice)
	w.verify(t, again, aliceCode, nil)
	must(w.SignInByHost(t.Context(), person, "", ip))(t)

	// Nor does a refusal count against the sign-ups of an internet address.
	for range signUpsByIP.Max {
		if _, err := w.SignInByHost(t.Context(), newcomer, "", ip); !errors.Is(err, ErrSignUpClosed) {
			t.Fatalf("a closed sign-up: %v", err)
		}
	}
	w.full = false
	w.verify(t, held, code, nil)
	must(w.SignInByHost(t.Context(), newcomer, "", ip))(t)
	if strings.Contains(w.log.String(), "example.test") {
		t.Errorf("the log names somebody: %s", w.log)
	}
}

// TestADoorIsNotMadeWithoutItsSignUpQuestion: whether a new member may be made is asked before
// each is, so a door that cannot ask is refused when it is built and not at the first stranger.
func TestADoorIsNotMadeWithoutItsSignUpQuestion(t *testing.T) {
	w := open(t)
	set := w.settings
	set.SignUpOpen = nil
	if s, err := New(w.store, w.sender, set); err == nil || s != nil || !strings.Contains(err.Error(), "SignUpOpen") {
		t.Errorf("a door with no sign-up question: %v, %v; want a refusal that names it", s, err)
	}
}
