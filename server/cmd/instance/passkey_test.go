package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"reflect"
	"testing"
	"time"

	"mentor.example/server/app"
	"mentor.example/server/identity/member"
	"mentor.example/server/identity/passkey/passkeytest"
	consolehttp "mentor.example/server/transport/console"
	memberhttp "mentor.example/server/transport/member"
)

const added = `{"status":"added"}`

// finishing is the body that ends a passkey ceremony at either door.
func finishing(ceremony string, credential []byte) string {
	return `{"ceremony":"` + ceremony + `","credential":` + string(credential) + `}`
}

// begin starts a ceremony at the browser's door.
func (b *browser) begin(pattern string) (string, json.RawMessage) {
	b.m.t.Helper()
	w := b.do(pattern, `{}`)
	var body struct {
		Ceremony string
		Options  json.RawMessage
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || w.Code != 200 || body.Ceremony == "" {
		b.m.t.Fatalf("%s: %d %s", pattern, w.Code, w.Body.String())
	}
	return body.Ceremony, body.Options
}

// signIn signs the browser in at the app with a code.
func (b *browser) signIn(email string) {
	b.m.t.Helper()
	b.ask(email)
	b.want(memberhttp.VerifyPath, typing((<-b.m.posts).code), 200, signedIn)
}

// add adds a passkey for the member who is signed in.
func (b *browser) add(a *passkeytest.Authenticator) {
	b.m.t.Helper()
	ceremony, options := b.begin(memberhttp.PasskeyBeginPath)
	b.want(memberhttp.PasskeyFinishPath, finishing(ceremony, a.Create(b.m.t, options)), 200, added)
}

// passkeyDoor is one door as a passkey meets it: its host, its sign-in routes and its answer to a
// passkey that is not its own, and the table and the user its passkeys are under.
type passkeyDoor struct {
	name          string
	browser       *browser
	host          string
	begin, finish string
	refusal       string
	plant         string // puts a passkey in the door's own table, under its own user
	user          string
}

// try signs in at the door with a passkey, and returns the status.
func (d passkeyDoor) try(a *passkeytest.Authenticator) (int, string) {
	d.browser.m.t.Helper()
	ceremony, options := d.browser.begin(d.begin)
	w := d.browser.do(d.finish, finishing(ceremony, a.Get(d.browser.m.t, options)))
	return w.Code, w.Body.String()
}

// TestTheTwoDoorsRefuseEachOthersPasskeys is AC 4, over the instance's own wiring: a passkey
// of one door does not sign in at the other, whichever of its two bindings is put right, and
// though the other door's table names it. With both put right it does, so the refusals are
// the bindings' and not the plant's.
func TestTheTwoDoorsRefuseEachOthersPasskeys(t *testing.T) {
	for _, hosts := range []struct{ name, console, app string }{
		{"two sibling hosts", consoleHost, appHost},
		{"the console's host under the app's", "console." + appHost, appHost},
	} {
		t.Run(hosts.name, func(t *testing.T) {
			m := openDoors(t, slog.New(slog.DiscardHandler), hosts.console, hosts.app)
			m.served.Set(withTheRelay)

			atApp := m.browser("192.0.2.1")
			atApp.signIn("alice@example.test")
			members := passkeytest.New(t, hosts.app, "https://"+hosts.app)
			atApp.add(members)

			atConsole := m.console()
			atConsole.want(consolehttp.CodePath, `{}`, 202, requested)
			atConsole.want(consolehttp.VerifyPath, typing((<-m.posts).code), 200, `{"status":"verified"}`)
			operators := passkeytest.New(t, hosts.console, "https://"+hosts.console)
			ceremony, options := atConsole.begin(consolehttp.PasskeyBeginPath)
			atConsole.want(consolehttp.PasskeyFinishPath, finishing(ceremony, operators.Create(t, options)), 200, signedIn)

			doors := map[*passkeytest.Authenticator]passkeyDoor{
				members: {name: "the app", browser: atApp, host: hosts.app, begin: memberhttp.PasskeySignInBeginPath, finish: memberhttp.PasskeySignInFinishPath,
					refusal: errorIs("passkey_refused"), user: string(members.UserHandle),
					plant: `INSERT INTO member_credential (credential_id, public_key, backup_eligible, member_id) VALUES ($1, $2, $3, $4)`},
				operators: {name: "the console", browser: atConsole, host: hosts.console, begin: consolehttp.SignInBeginPath, finish: consolehttp.SignInFinishPath,
					refusal: errorIs("sign_in_refused"), user: string(operators.UserHandle),
					plant: `INSERT INTO operator_credential (credential_id, public_key, backup_eligible, operator_id) VALUES ($1, $2, $3, $4)`},
			}
			for own, door := range doors {
				if code, body := door.try(own); code != 200 {
					t.Fatalf("%s refuses its own passkey: %d %s", door.name, code, body)
				}
			}
			for own, other := range map[*passkeytest.Authenticator]passkeyDoor{members: doors[operators], operators: doors[members]} {
				refused := func(what string, a passkeytest.Authenticator) {
					t.Helper()
					if code, body := other.try(&a); code != 401 || body != other.refusal+"\n" {
						t.Errorf("%s, %s: %d %s", other.name, what, code, body)
					}
				}
				refused("the other door's passkey as it is", *own)
				if _, err := m.super.ExecContext(t.Context(), other.plant, own.ID, own.PublicKey(t), own.Backup, other.user); err != nil {
					t.Fatal(err)
				}
				planted := *own
				refused("planted in its table", planted)
				planted.UserHandle = []byte(other.user)
				refused("planted under its user", planted)
				party, origin := planted, planted
				party.RPID = other.host
				refused("with the relying party put right and the origin not", party)
				origin.Origin = "https://" + other.host
				refused("with the origin put right and the relying party not", origin)
				both := party
				both.Origin = origin.Origin
				if code, body := other.try(&both); code != 200 {
					t.Errorf("control: %s refuses a planted passkey that is right in both: %d %s", other.name, code, body)
				}
			}
		})
	}
}

func TestAMemberSignsInByPasskey(t *testing.T) {
	m := openMembers(t, slog.New(slog.DiscardHandler))
	m.served.Set(withTheRelay)
	b := m.browser("192.0.2.1")
	b.signIn("alice@example.test")
	id := b.subject()
	pass := passkeytest.New(t, appHost, appOrigin)
	before := m.counts()
	b.add(pass)
	before["member_credential"]++
	if got := m.counts(); !reflect.DeepEqual(got, before) {
		t.Errorf("after adding the tables hold %v, want %v", got, before)
	}
	var key []byte
	var of string
	var backup bool
	if err := m.super.QueryRowContext(t.Context(), `SELECT member_id, public_key, backup_eligible FROM member_credential WHERE credential_id = $1`, pass.ID).Scan(&of, &key, &backup); err != nil {
		t.Fatal(err)
	}
	if of != id || !reflect.DeepEqual(key, pass.PublicKey(t)) || !backup {
		t.Errorf("the row is %q, %x, %v for the member %q", of, key, backup, id)
	}
	b.want(memberhttp.SignOutPath, `{}`, 204, "")

	in := func(b *browser, status int, answer string) {
		t.Helper()
		ceremony, options := b.begin(memberhttp.PasskeySignInBeginPath)
		b.want(memberhttp.PasskeySignInFinishPath, finishing(ceremony, pass.Get(t, options)), status, answer)
	}
	in(b, 200, signedIn)
	b.want(memberhttp.StatePath, "", 200, stateIs(true, true))
	if b.subject() != id {
		t.Errorf("the passkey signed in %q, and the code %q", b.subject(), id)
	}
	b.want(memberhttp.SignOutPath, `{}`, 204, "")

	// The relay's record is withdrawn: no code goes out, and a passkey needs none.
	m.served.Set(app.Snapshot{})
	b.want(memberhttp.CodePath, asking("alice@example.test"), 503, errorIs("sign_in_closed"))
	in(b, 200, signedIn)
	b.want(memberhttp.StatePath, "", 200, stateIs(false, true))
	b.want(memberhttp.SignOutPath, `{}`, 204, "")

	// A sign-in changed no row.
	if got := m.counts(); !reflect.DeepEqual(got, before) {
		t.Errorf("after signing in the tables hold %v, want %v", got, before)
	}

	// The member is gone, with what they had.
	for _, table := range []string{"member_credential", "member"} {
		if _, err := m.super.ExecContext(t.Context(), `DELETE FROM `+table+` WHERE member_id = $1`, id); err != nil {
			t.Fatal(err)
		}
	}
	in(b, 401, errorIs("passkey_refused"))
	b.want(memberhttp.StatePath, "", 200, stateIs(false, false))
}

func TestNoChallengeIsStored(t *testing.T) {
	log := slog.New(slog.DiscardHandler)
	m := openMembers(t, log)
	m.served.Set(withTheRelay)
	b := m.browser("192.0.2.1")
	b.signIn("alice@example.test")
	pass := passkeytest.New(t, appHost, appOrigin)
	b.add(pass)

	before := m.counts()
	adding, addOptions := b.begin(memberhttp.PasskeyBeginPath)
	using, useOptions := b.begin(memberhttp.PasskeySignInBeginPath)
	if got := m.counts(); !reflect.DeepEqual(got, before) {
		t.Errorf("after two begins the tables hold %v, want %v", got, before)
	}

	// A second process over the same database knows the member and the passkey, and neither
	// ceremony.
	other, err := newMembers(m.cfg, m.pools, m.keys, m.send, m.served, m.isReady, time.Now, log)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ended, cancel := context.WithCancel(context.Background())
		cancel()
		other.Close(ended)
	})
	se, err := other.Check(t.Context(), b.cookies[memberhttp.MemberCookie])
	if err != nil {
		t.Fatalf("the second process does not know the sign-in: %v", err)
	}
	second := passkeytest.New(t, appHost, appOrigin)
	if err := other.FinishPasskey(t.Context(), se, adding, second.Create(t, addOptions)); !errors.Is(err, member.ErrPasskeyFailed) {
		t.Errorf("a registration begun in another process: %v", err)
	}
	if _, err := other.FinishPasskeySignIn(t.Context(), using, pass.Get(t, useOptions)); !errors.Is(err, member.ErrPasskeyRefused) {
		t.Errorf("a sign-in begun in another process: %v", err)
	}
	// Control: the first process holds both.
	b.want(memberhttp.PasskeyFinishPath, finishing(adding, second.Create(t, addOptions)), 200, added)
	b.want(memberhttp.PasskeySignInFinishPath, finishing(using, pass.Get(t, useOptions)), 200, signedIn)
}
