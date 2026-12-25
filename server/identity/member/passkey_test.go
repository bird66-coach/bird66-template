package member

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"

	"mentor.example/server/identity"
	"mentor.example/server/identity/passkey/passkeytest"
	storemember "mentor.example/server/storage/member"
)

// session is the sign-in a token stands for.
func (w *world) session(t *testing.T, token string) Session {
	t.Helper()
	se, err := w.Check(t.Context(), token)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	return se
}

// joined signs an address in by code, from an internet address of its own.
func (w *world) joined(t *testing.T, email string) Session {
	t.Helper()
	held, sent := w.ask(t, email, "from "+email, "")
	return w.session(t, w.verify(t, held, sent[0].code(), nil))
}

func device(t *testing.T) *passkeytest.Authenticator { return passkeytest.New(t, host, origin) }

func (w *world) begin(t *testing.T, se Session) (json.RawMessage, string) {
	t.Helper()
	options, name, err := w.BeginPasskey(t.Context(), se)
	if err != nil {
		t.Fatalf("BeginPasskey: %v", err)
	}
	return options, name
}

func (w *world) add(t *testing.T, se Session, a *passkeytest.Authenticator) {
	t.Helper()
	options, name := w.begin(t, se)
	if err := w.FinishPasskey(t.Context(), se, name, a.Create(t, options)); err != nil {
		t.Fatalf("FinishPasskey: %v", err)
	}
}

// use signs in with a passkey, from an internet address.
func (w *world) use(t *testing.T, a *passkeytest.Authenticator, ip string) (string, error) {
	t.Helper()
	options, name, err := w.BeginPasskeySignIn(ip)
	if err != nil {
		t.Fatalf("BeginPasskeySignIn: %v", err)
	}
	return w.FinishPasskeySignIn(t.Context(), name, a.Get(t, options))
}

func TestAPasskeyIsAddedAndUsed(t *testing.T) {
	type options struct {
		PublicKey struct {
			RP                     struct{ ID, Name string }
			User                   struct{ ID, Name, DisplayName string }
			PubKeyCredParams       []struct{ Alg int }
			ExcludeCredentials     []struct{ Type, ID string }
			Attestation            string
			Timeout                int
			AuthenticatorSelection struct {
				ResidentKey        string
				RequireResidentKey bool
				UserVerification   string
			}
		}
	}
	read := func(raw json.RawMessage) (o options) {
		t.Helper()
		if err := json.Unmarshal(raw, &o); err != nil {
			t.Fatal(err)
		}
		return o
	}
	b64 := base64.RawURLEncoding.EncodeToString

	w := open(t)
	se := w.joined(t, alice)
	first, second := device(t), device(t)
	second.Backup = false
	raw, name := w.begin(t, se)
	got := read(raw).PublicKey
	if got.RP.ID != host || got.RP.Name != host {
		t.Errorf("the relying party is %+v, want the app's host twice", got.RP)
	}
	if got.User.Name != alice || got.User.DisplayName != alice || got.User.ID != b64([]byte(se.Member)) || len(se.Member) != 26 {
		t.Errorf("the user is %+v, want the address and the member's 26 characters", got.User)
	}
	if want := []struct{ Alg int }{{-8}, {-7}, {-257}}; !reflect.DeepEqual(got.PubKeyCredParams, want) {
		t.Errorf("the algorithms are %v, want %v", got.PubKeyCredParams, want)
	}
	if s := got.AuthenticatorSelection; s.ResidentKey != "required" || !s.RequireResidentKey || s.UserVerification != "required" {
		t.Errorf("the authenticator is asked for %+v", s)
	}
	if got.Attestation != "none" || got.Timeout != 300_000 || len(got.ExcludeCredentials) != 0 {
		t.Errorf("attestation %q, %d ms, %d excluded", got.Attestation, got.Timeout, len(got.ExcludeCredentials))
	}
	if err := w.FinishPasskey(t.Context(), se, name, first.Create(t, raw)); err != nil {
		t.Fatal(err)
	}

	raw, name = w.begin(t, se)
	if ex := read(raw).PublicKey.ExcludeCredentials; len(ex) != 1 || ex[0].Type != "public-key" || ex[0].ID != b64(first.ID) {
		t.Errorf("the second registration excludes %+v, want the first passkey", ex)
	}
	if err := w.FinishPasskey(t.Context(), se, name, second.Create(t, raw)); err != nil {
		t.Fatal(err)
	}
	want := []storemember.Passkey{
		{ID: first.ID, PublicKey: first.PublicKey(t), BackupEligible: true},
		{ID: second.ID, PublicKey: second.PublicKey(t), BackupEligible: false},
	}
	if got := w.store.Passes; len(got) != 1 || !reflect.DeepEqual(got[se.Member], want) {
		t.Errorf("the store holds %+v, want %+v for the member", got, want)
	}
	if n := strings.Count(w.log.String(), `msg="member passkey added"`); n != 2 {
		t.Errorf("%d lines say a passkey was added, want 2", n)
	}

	for _, a := range []*passkeytest.Authenticator{first, second, first} {
		token, err := w.use(t, a, ip)
		if err != nil {
			t.Fatalf("signing in: %v", err)
		}
		if in := w.session(t, token); in.Member != se.Member {
			t.Errorf("the passkey signs in %q, want %q", in.Member, se.Member)
		}
	}
	// The sign-in's options name nobody and nothing.
	raw, _, err := w.BeginPasskeySignIn(ip)
	if err != nil {
		t.Fatal(err)
	}
	for _, held := range []string{alice, b64([]byte(se.Member)), b64(first.ID), "allowCredentials"} {
		if strings.Contains(string(raw), held) {
			t.Errorf("the sign-in's options hold %q: %s", held, raw)
		}
	}
	if !strings.Contains(string(raw), `"rpId":"`+host+`"`) || !strings.Contains(string(raw), `"userVerification":"required"`) {
		t.Errorf("the sign-in's options are %s", raw)
	}

	// A member with no address is named by the app's host.
	const bare = "bbbbbbbbbbbbbbbbbbbbbbbbbb"
	w.store.Rows[""] = bare
	raw, _ = w.begin(t, Session{Member: bare, SignedInAt: w.clock()})
	if u := read(raw).PublicKey.User; u.Name != host || u.ID != b64([]byte(bare)) {
		t.Errorf("a member with no address is %+v", u)
	}
}

func TestBothWaysIssueOneKindOfToken(t *testing.T) {
	w := open(t)
	held, code := w.coded(t, alice)
	byCode := w.verify(t, held, code, nil)
	a := device(t)
	w.add(t, w.session(t, byCode), a)
	w.pass(time.Hour)
	byPasskey, err := w.use(t, a, ip)
	if err != nil {
		t.Fatal(err)
	}
	read := func(token string) (string, map[string]any, []string) {
		parts := strings.Split(token, ".")
		var claims map[string]any
		if err := json.Unmarshal([]byte(dec(t, parts[1])), &claims); err != nil {
			t.Fatal(err)
		}
		return parts[0], claims, slices.Sorted(maps.Keys(claims))
	}
	codeHeader, codeClaims, codeNames := read(byCode)
	header, claims, names := read(byPasskey)
	if header != codeHeader || !slices.Equal(names, codeNames) {
		t.Errorf("by passkey the token has the header %s and the claims %q; by code %s and %q", dec(t, header), names, dec(t, codeHeader), codeNames)
	}
	life := func(c map[string]any) float64 { return c["exp"].(float64) - c["iat"].(float64) }
	if life(claims) != life(codeClaims) || claims["iat"].(float64)-codeClaims["iat"].(float64) != 3600 {
		t.Errorf("by passkey the token lives %v seconds, and by code %v", life(claims), life(codeClaims))
	}
	for _, same := range []string{"iss", "aud", "sub"} {
		if claims[same] != codeClaims[same] {
			t.Errorf("%s is %v by passkey and %v by code", same, claims[same], codeClaims[same])
		}
	}
	if one, other := w.session(t, byCode), w.session(t, byPasskey); one.Member != other.Member || !other.SignedInAt.Equal(w.clock()) {
		t.Errorf("the check reads %+v by code and %+v by passkey", one, other)
	}
}

func TestAddingNeedsAFreshSignIn(t *testing.T) {
	w := open(t)
	se := w.joined(t, alice)
	a := device(t)
	w.add(t, se, a)
	holds := func(how string, se Session) {
		t.Helper()
		w.pass(4*time.Minute + 59*time.Second)
		if _, _, err := w.BeginPasskey(t.Context(), se); err != nil || !w.Fresh(se) {
			t.Errorf("by %s, 4 minutes 59 seconds old: %v", how, err)
		}
		w.pass(time.Second)
		if _, _, err := w.BeginPasskey(t.Context(), se); !errors.Is(err, ErrPasskeyStale) || w.Fresh(se) {
			t.Errorf("by %s, five minutes old: %v, want ErrPasskeyStale", how, err)
		}
	}
	holds("code", se)
	token, err := w.use(t, a, ip)
	if err != nil {
		t.Fatal(err)
	}
	holds("passkey", w.session(t, token))
}

func TestARegistrationIsItsMembers(t *testing.T) {
	w := open(t)
	one, two := w.joined(t, alice), w.joined(t, "bob@example.test")
	refused := func(what string, se Session, name string, answer []byte) {
		t.Helper()
		if err := w.FinishPasskey(t.Context(), se, name, answer); !errors.Is(err, ErrPasskeyFailed) {
			t.Errorf("%s: %v, want ErrPasskeyFailed", what, err)
		}
	}

	options, name := w.begin(t, one)
	refused("another member's ceremony", two, name, device(t).Create(t, options))
	old, oldName := w.begin(t, one)
	theirs, theirName := w.begin(t, two)
	options, name = w.begin(t, one)
	refused("a replaced ceremony", one, oldName, device(t).Create(t, old))
	a := device(t)
	if err := w.FinishPasskey(t.Context(), one, name, a.Create(t, options)); err != nil {
		t.Fatalf("the one that replaced it: %v", err)
	}
	if err := w.FinishPasskey(t.Context(), two, theirName, device(t).Create(t, theirs)); err != nil {
		t.Errorf("another member's begin took a ceremony away: %v", err)
	}
	refused("an answered ceremony", one, name, device(t).Create(t, options))
	options, name = w.begin(t, one)
	w.pass(5 * time.Minute)
	refused("an expired ceremony", one, name, device(t).Create(t, options))

	// A sign-in's ceremony adds nothing, and what the library refuses is not stored.
	one = w.joined(t, alice)
	signIn, signInName, err := w.BeginPasskeySignIn(ip)
	if err != nil {
		t.Fatal(err)
	}
	refused("a sign-in's ceremony", one, signInName, device(t).Create(t, signIn))
	options, name = w.begin(t, one)
	refused("no answer", one, name, []byte("null"))
	for what, change := range map[string]func(*passkeytest.Authenticator){
		"another host":                 func(d *passkeytest.Authenticator) { d.RPID = "console.example.test" },
		"another origin":               func(d *passkeytest.Authenticator) { d.Origin = "https://console.example.test" },
		"a user who was not verified":  func(d *passkeytest.Authenticator) { d.Unverified = true },
		"an identifier that is taken":  func(d *passkeytest.Authenticator) { d.ID = a.ID },
		"an identifier of 15 bytes":    func(d *passkeytest.Authenticator) { d.ID = d.ID[:15] },
		"an identifier of 1,024 bytes": func(d *passkeytest.Authenticator) { d.ID = bytes.Repeat([]byte{7}, 1024) },
	} {
		d := device(t)
		change(d)
		options, name := w.begin(t, one)
		refused(what, one, name, d.Create(t, options))
	}
	if n := len(w.store.Passes[one.Member]) + len(w.store.Passes[two.Member]); n != 2 {
		t.Errorf("%d passkeys are stored, want one each", n)
	}

	// Ten passkeys are the most.
	w.pass(time.Hour)
	one = w.joined(t, alice)
	for range MaxPasskeys - 1 {
		w.add(t, one, device(t))
	}
	if _, _, err := w.BeginPasskey(t.Context(), one); !errors.Is(err, ErrPasskeyFull) || len(w.store.Passes[one.Member]) != 10 {
		t.Errorf("with %d passkeys: %v, want ErrPasskeyFull at ten", len(w.store.Passes[one.Member]), err)
	}
	w.begin(t, w.joined(t, "bob@example.test"))

	// A failing store, an instance that is not ready, and a member who has gone meanwhile.
	two = w.joined(t, "bob@example.test")
	options, name = w.begin(t, two)
	w.store.Err = errPlanted
	if err := w.FinishPasskey(t.Context(), two, name, device(t).Create(t, options)); !errors.Is(err, ErrUnavailable) {
		t.Errorf("finishing with the store down: %v, want ErrUnavailable", err)
	}
	if _, _, err := w.BeginPasskey(t.Context(), two); !errors.Is(err, ErrUnavailable) {
		t.Errorf("beginning with the store down: %v, want ErrUnavailable", err)
	}
	w.store.Err, w.store.ErrOf = nil, errPlanted
	if _, _, err := w.BeginPasskey(t.Context(), two); !errors.Is(err, ErrUnavailable) {
		t.Errorf("beginning with the address unread: %v, want ErrUnavailable", err)
	}
	w.store.ErrOf = nil
	options, name = w.begin(t, two)
	w.settings.Ready = func() error { return errPlanted }
	if _, _, err := w.BeginPasskey(t.Context(), two); !errors.Is(err, ErrNotReady) {
		t.Errorf("beginning before the instance is ready: %v", err)
	}
	if err := w.FinishPasskey(t.Context(), two, name, nil); !errors.Is(err, ErrNotReady) {
		t.Errorf("finishing before the instance is ready: %v", err)
	}
	w.settings.Ready = func() error { return nil }
	delete(w.store.Rows, "bob@example.test")
	if err := w.FinishPasskey(t.Context(), two, name, device(t).Create(t, options)); !errors.Is(err, ErrSignedOut) {
		t.Errorf("finishing for a member who has gone: %v, want ErrSignedOut", err)
	}
	if _, _, err := w.BeginPasskey(t.Context(), two); !errors.Is(err, ErrSignedOut) {
		t.Errorf("beginning for a member who has gone: %v, want ErrSignedOut", err)
	}
	if strings.Contains(w.log.String(), "planted") {
		t.Error("the store's error is in the log")
	}
}

func TestAPasskeyIsRefusedAlike(t *testing.T) {
	w := open(t)
	one, two := w.joined(t, alice), w.joined(t, "bob@example.test")
	a, b := device(t), device(t)
	w.add(t, one, a)
	w.add(t, two, b)
	works := func() {
		t.Helper()
		if _, err := w.use(t, a, ip); err != nil {
			t.Fatalf("control: the passkey as it is: %v", err)
		}
	}
	works()

	for what, change := range map[string]func(*passkeytest.Authenticator){
		"an unknown identifier":   func(d *passkeytest.Authenticator) { d.ID = []byte("nobody has this one") },
		"another member's handle": func(d *passkeytest.Authenticator) { d.UserHandle = b.UserHandle },
		"a handle nobody has":     func(d *passkeytest.Authenticator) { d.UserHandle = []byte(strings.Repeat("z", 26)) },
		"an unverified user":      func(d *passkeytest.Authenticator) { d.Unverified = true },
		"a changed backup flag":   func(d *passkeytest.Authenticator) { d.Backup = false },
		"the console's host":      func(d *passkeytest.Authenticator) { d.RPID = "console.example.test" },
		"the console's origin":    func(d *passkeytest.Authenticator) { d.Origin = "https://console.example.test" },
		"another key's signature": func(d *passkeytest.Authenticator) {
			other := *b
			other.ID, other.UserHandle = a.ID, a.UserHandle
			*d = other
		},
		"no handle":                 func(d *passkeytest.Authenticator) { d.UserHandle = nil },
		"a handle in upper case":    func(d *passkeytest.Authenticator) { d.UserHandle = bytes.ToUpper(a.UserHandle) },
		"a handle that is no text":  func(d *passkeytest.Authenticator) { d.UserHandle = []byte("\x00\xff") },
		"a handle that is too long": func(d *passkeytest.Authenticator) { d.UserHandle = append([]byte("a"), a.UserHandle...) },
	} {
		d := *a
		change(&d)
		before := w.store.Calls
		token, err := w.use(t, &d, ip)
		if err != ErrPasskeyRefused || token != "" {
			t.Errorf("%s: %q, %v; want ErrPasskeyRefused itself", what, token, err)
		}
		if !identity.IsID(string(d.UserHandle)) && w.store.Calls != before {
			t.Errorf("%s reached the store", what)
		}
	}

	options, name, err := w.BeginPasskeySignIn(ip)
	if err != nil {
		t.Fatal(err)
	}
	answer := a.Get(t, options)
	if _, err := w.FinishPasskeySignIn(t.Context(), name, answer); err != nil {
		t.Fatal(err)
	}
	registration, registrationName := w.begin(t, one)
	expired, expiredName, _ := w.BeginPasskeySignIn(ip)
	for what, c := range map[string]struct {
		name   string
		answer []byte
	}{
		"an answered ceremony":        {name, answer},
		"no ceremony":                 {"", answer},
		"a registration's ceremony":   {registrationName, a.Get(t, registration)},
		"an answer that is no answer": {func() string { _, n, _ := w.BeginPasskeySignIn(ip); return n }(), []byte("{}")},
	} {
		if _, err := w.FinishPasskeySignIn(t.Context(), c.name, c.answer); err != ErrPasskeyRefused {
			t.Errorf("%s: %v, want ErrPasskeyRefused itself", what, err)
		}
	}
	w.pass(5 * time.Minute)
	if _, err := w.FinishPasskeySignIn(t.Context(), expiredName, a.Get(t, expired)); err != ErrPasskeyRefused {
		t.Errorf("an expired ceremony: %v, want ErrPasskeyRefused itself", err)
	}
	works()

	// The store failing is not the passkey refused.
	w.store.Err = errPlanted
	if _, err := w.use(t, a, ip); err != ErrUnavailable {
		t.Errorf("with the store down: %v, want ErrUnavailable", err)
	}
	w.store.Err = nil
	options, name, _ = w.BeginPasskeySignIn(ip)
	w.settings.Ready = func() error { return errPlanted }
	if _, _, err := w.BeginPasskeySignIn(ip); !errors.Is(err, ErrNotReady) {
		t.Errorf("beginning before the instance is ready: %v", err)
	}
	if _, err := w.FinishPasskeySignIn(t.Context(), name, a.Get(t, options)); !errors.Is(err, ErrNotReady) {
		t.Errorf("finishing before the instance is ready: %v", err)
	}
}

func TestThePasskeyLimits(t *testing.T) {
	t.Run("registrations by member", func(t *testing.T) {
		w := open(t)
		se, other := w.joined(t, alice), w.joined(t, "bob@example.test")
		for range 20 {
			w.begin(t, se)
		}
		if _, _, err := w.BeginPasskey(t.Context(), se); !errors.Is(err, ErrTooMany) {
			t.Errorf("the 21st: %v, want ErrTooMany", err)
		}
		w.begin(t, other)
		w.pass(time.Hour - time.Second)
		if _, _, err := w.BeginPasskey(t.Context(), w.joined(t, alice)); !errors.Is(err, ErrTooMany) {
			t.Errorf("a second before the hour: %v, want ErrTooMany", err)
		}
		w.pass(time.Second)
		w.begin(t, w.joined(t, alice))
	})
	t.Run("passkeys of a member", func(t *testing.T) {
		w := open(t)
		se := w.joined(t, alice)
		for i := range 10 {
			w.store.Passes[se.Member] = append(w.store.Passes[se.Member], storemember.Passkey{ID: []byte{byte(i)}})
			if _, _, err := w.BeginPasskey(t.Context(), se); (i < 9) != (err == nil) || (i == 9 && !errors.Is(err, ErrPasskeyFull)) {
				t.Errorf("with %d passkeys: %v", i+1, err)
			}
		}
	})
	t.Run("sign-ins by internet address", func(t *testing.T) {
		w := open(t)
		for i := range 100 {
			if _, _, err := w.BeginPasskeySignIn(ip); err != nil {
				t.Fatalf("sign-in %d: %v", i+1, err)
			}
		}
		if _, _, err := w.BeginPasskeySignIn(ip); !errors.Is(err, ErrTooMany) {
			t.Errorf("the 101st: %v, want ErrTooMany", err)
		}
		if _, _, err := w.BeginPasskeySignIn("192.0.2.2"); err != nil {
			t.Errorf("from another address: %v", err)
		}
		w.pass(time.Hour - time.Second)
		if _, _, err := w.BeginPasskeySignIn(ip); !errors.Is(err, ErrTooMany) {
			t.Errorf("a second before the hour: %v, want ErrTooMany", err)
		}
		w.pass(time.Second)
		if _, _, err := w.BeginPasskeySignIn(ip); err != nil {
			t.Errorf("an hour later: %v", err)
		}
	})
	t.Run("ceremonies live at once", func(t *testing.T) {
		w := open(t)
		full := func(what string, begin func(i int) error) {
			t.Helper()
			for i := 0; ; i++ {
				err := begin(i)
				if err != nil && (i != 10_000 || !errors.Is(err, ErrBusy)) {
					t.Fatalf("%s %d: %v", what, i+1, err)
				}
				if i == 10_000 {
					if err == nil {
						t.Errorf("ten thousand and one of the kind %s are live", what)
					}
					return
				}
			}
		}
		signIn := func(i int) error {
			_, _, err := w.BeginPasskeySignIn(fmt.Sprintf("ip%d", i))
			return err
		}
		full("sign-in", signIn)
		// Strangers who fill the sign-ins leave the registrations open.
		w.begin(t, w.joined(t, alice))
		w.pass(5 * time.Minute)
		se := w.joined(t, alice)
		full("registration", func(i int) error { // for so many members, in the store the door has
			_, _, err := begun(w.registrations.Begin(nil, webauthn.SessionData{}, storemember.MemberID(fmt.Sprint(i)), nil))
			return err
		})
		if _, _, err := w.BeginPasskey(t.Context(), se); !errors.Is(err, ErrBusy) {
			t.Errorf("a registration past ten thousand: %v, want ErrBusy", err)
		}
		w.pass(5 * time.Minute)
		if err := signIn(0); err != nil {
			t.Errorf("a sign-in once they have expired: %v", err)
		}
		w.begin(t, w.joined(t, alice))
	})
}
