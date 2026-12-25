package passkey

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"

	"mentor.example/server/identity/passkey/passkeytest"
)

func TestACeremonyIsAnsweredOnce(t *testing.T) {
	now := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)
	c := NewCeremonies[string](3, func() time.Time { return now })
	begin := func(about string, replaces func(string) bool) string {
		t.Helper()
		raw, name, err := c.Begin(map[string]string{"for": about}, webauthn.SessionData{Challenge: about}, about, replaces)
		if err != nil {
			t.Fatalf("beginning %s: %v", about, err)
		}
		var options map[string]string
		if json.Unmarshal(raw, &options) != nil || options["for"] != about || len(name) != 26 {
			t.Fatalf("beginning %s gave %s, %q", about, raw, name)
		}
		return name
	}
	full := func() {
		t.Helper()
		if _, _, err := c.Begin(nil, webauthn.SessionData{}, "past the bound", nil); !errors.Is(err, ErrFull) {
			t.Fatalf("one past the bound: %v, want ErrFull", err)
		}
	}
	taken := func(name, about string, want bool) {
		t.Helper()
		held, got, ok := c.Take(name)
		if ok != want || (ok && (got != about || held.Challenge != about)) || (!ok && (got != "" || held.Challenge != "")) {
			t.Errorf("taking %s: %q, %q, %v; want %v", about, held.Challenge, got, ok, want)
		}
	}

	one := begin("one", nil)
	taken(one, "one", true)
	taken(one, "one", false)
	taken("nobody's", "", false)

	// It is there until five minutes have passed, and not then.
	one, two := begin("one", nil), begin("two", nil)
	now = now.Add(Lifetime - time.Second)
	taken(one, "one", true)
	now = now.Add(time.Second)
	taken(two, "two", false)
	if Lifetime != 5*time.Minute {
		t.Errorf("Lifetime = %v, want five minutes", Lifetime)
	}

	// The bound holds until one is answered or expires, and what is replaced gives its place.
	one = begin("one", nil)
	now = now.Add(time.Second)
	two, three := begin("two", nil), begin("three", nil)
	full()
	taken(two, "two", true)
	begin("four", nil)
	full()
	again := begin("three", func(about string) bool { return about == "three" })
	taken(three, "three", false)
	taken(again, "three", true)
	begin("five", nil)
	full()
	now = now.Add(Lifetime - time.Second) // the first is five minutes old, and no other
	begin("six", nil)
	taken(one, "one", false)
	full()
}

func TestAPartyNeedsItsSettings(t *testing.T) {
	for name, s := range map[string]Settings{
		"no host":   {Origin: "https://app.example.test", Name: "app.example.test"},
		"no origin": {Host: "app.example.test", Name: "app.example.test"},
		"no name":   {Host: "app.example.test", Origin: "https://app.example.test"},
	} {
		if _, err := NewParty(s); err == nil {
			t.Errorf("a party with %s was taken", name)
		}
	}
}

// TestNobodyFoundIsRefused: a find that names nobody, with no error, refuses the answer, where
// the nil pointer handed on would have been a user to the library.
func TestNobodyFoundIsRefused(t *testing.T) {
	const host, origin = "app.example.test", "https://app.example.test"
	p, err := NewParty(Settings{Host: host, Origin: origin, Name: host})
	if err != nil {
		t.Fatal(err)
	}
	options, held, err := p.BeginGet()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(options)
	if err != nil {
		t.Fatal(err)
	}
	a := passkeytest.New(t, host, origin)
	a.UserHandle = []byte("somebody")
	_, _, err = p.FinishGet(held, a.Get(t, raw), func(id, handle []byte) (*User, error) { return nil, nil })
	if !errors.Is(err, ErrRefused) {
		t.Errorf("a find that names nobody and no error: %v, want ErrRefused", err)
	}
}
