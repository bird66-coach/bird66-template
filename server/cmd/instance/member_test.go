package main

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"log/slog"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"mentor.example/server/app"
	"mentor.example/server/config"
	"mentor.example/server/core"
	"mentor.example/server/identity/passkey/passkeytest"
	"mentor.example/server/storage/console"
	"mentor.example/server/storage/roles"
	"mentor.example/server/storage/secret"
	"mentor.example/server/transport"
	memberhttp "mentor.example/server/transport/member"
)

const (
	appHost   = "app.example.test"
	appOrigin = "https://app.example.test"
	relayHost = "smtp.mail.example"

	operatorAddress = "operator@example.test"
)

// withTheRelay is a snapshot that holds a complete record of the relay's terms.
var withTheRelay = forMembers(app.Snapshot{ProcessorTerms: []core.ProcessorTerms{{Party: core.Party{Role: core.RoleMailRelay, Host: "mail.example"},
	Name: "Example Mail", TermsVersion: "v1", Training: "off", HumanAccess: "none", DPA: "2026-01-01"}}})

// forMembers is a snapshot with what the front door and sign-up need of one: a profile and the
// four texts. With retentionDays in the configuration, somebody new may sign up.
func forMembers(s app.Snapshot) app.Snapshot {
	s.Profile, s.HasProfile = core.ProfileSetting{Profile: core.ProfileTeaching, CoursePosition: "hidden"}, true
	s.Documents = core.MemberDocuments{
		Purpose: "A place to practise.", Terms: "Be kind to the mentor.", PrivacyNotice: "We keep little.", Suitability: "Not for an emergency.",
	}
	return s
}

const retentionDays = 30

// post is one the relay was given, with the code in it.
type post struct{ to, code string }

// members is the instance's own wiring over a database, but for the relay: a test takes the
// place of its Send, and of readiness.
type members struct {
	t      *testing.T
	super  *sql.DB
	pools  *roles.Pools
	cfg    config.Config
	keys   secret.Secrets
	served *app.Served
	side   *memberSide
	h      http.Handler
	posts  chan post

	mu    sync.Mutex
	ready error
	relay func(ctx context.Context, to, body string) error // nil accepts
}

func openMembers(t *testing.T, log *slog.Logger) *members {
	t.Helper()
	return openDoors(t, log, consoleHost, appHost)
}

// openDoors is openMembers with each door's host given.
func openDoors(t *testing.T, log *slog.Logger, consoleAt, appAt string) *members {
	t.Helper()
	return openWith(t, log, config.Config{
		Console:              config.ConsoleConfig{Origin: "https://" + consoleAt, Host: consoleAt, RPID: consoleAt, OperatorEmail: operatorAddress, Mail: config.MailConfig{Host: relayHost}},
		App:                  config.AppConfig{Origin: "https://" + appAt, Host: appAt, RPID: appAt, ClientIPHeader: "X-Real-IP"},
		ConsentRetentionDays: retentionDays,
	}, nil)
}

// openWith is openMembers over a configuration, with a console's door of the test's own when
// one is given.
func openWith(t *testing.T, log *slog.Logger, cfg config.Config, operators consoleDoor) *members {
	t.Helper()
	super, base, prefix, superURL, schema := migrated(t)
	s := secret.Secrets{Current: newSecret(t)}
	runMigrator(t, superURL, schema, prefix, s)
	pools, err := roles.Open(base, prefix, s)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pools.Close() })
	m := &members{t: t, super: super, pools: pools, cfg: cfg, keys: s, posts: make(chan post, 200)}
	if operators == nil {
		if operators, err = newDoor(cfg, pools, m.send); err != nil {
			t.Fatal(err)
		}
	}
	store, ps := console.New(pools.DB(roles.Console)), loadPack(goodPack(t), slog.New(slog.DiscardHandler))
	pub := newPublishing(context.Background(), always, cfg, "", store, ps, &app.Served{}, testLexicon(t), noIdentity, time.Now, log)
	m.served = pub.publisher.Served
	service, err := newMembers(cfg, pools, s, m.send, m.served, m.isReady, time.Now, log)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ended, cancel := context.WithCancel(context.Background())
		cancel()
		service.Close(ended)
	})
	m.side = service
	m.h = transport.AccessLog(routes(cfg, operators, service, store, ps, testLexicon(t), pub, false, m.isReady, time.Now, log), log)
	return m
}

func (m *members) set(change func()) {
	m.mu.Lock()
	defer m.mu.Unlock()
	change()
}

func (m *members) isReady() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.ready
}

func (m *members) send(ctx context.Context, to, _, body string) error {
	m.mu.Lock()
	relay := m.relay
	m.mu.Unlock()
	if relay != nil {
		return relay(ctx, to, body)
	}
	m.posts <- post{to, regexp.MustCompile(`[0-9]{6}`).FindString(body)}
	return nil
}

// proxy is the one address every request comes from, as behind a host's proxy: whose request
// it is, the configured header says.
const proxy = "203.0.113.9"

// browser is one browser on one door's host: its cookies and its internet address.
type browser struct {
	m       *members
	origin  string
	ip      string
	cookies map[string]string
}

// browser is one on the app's host, and console one on the console's.
func (m *members) browser(ip string) *browser {
	return &browser{m: m, origin: m.cfg.App.Origin, ip: ip, cookies: map[string]string{}}
}

func (m *members) console() *browser {
	return &browser{m: m, origin: m.cfg.Console.Origin, ip: "192.0.2.200", cookies: map[string]string{}}
}

func (b *browser) do(pattern, body string, change ...func(*http.Request)) *httptest.ResponseRecorder {
	method, path, _ := strings.Cut(pattern, " ")
	r := httptest.NewRequest(method, b.origin+path, strings.NewReader(body))
	r.Header.Set("X-Real-IP", b.ip)
	r.RemoteAddr = proxy + ":4000"
	if method == http.MethodPost {
		r.Header.Set("Origin", b.origin)
		r.Header.Set("Content-Type", "application/json")
	}
	for name, v := range b.cookies {
		r.AddCookie(&http.Cookie{Name: name, Value: v})
	}
	for _, c := range change {
		c(r)
	}
	w := httptest.NewRecorder()
	b.m.h.ServeHTTP(w, r)
	for _, c := range w.Result().Cookies() {
		if c.MaxAge < 0 {
			delete(b.cookies, c.Name)
		} else {
			b.cookies[c.Name] = c.Value
		}
	}
	return w
}

func (b *browser) want(pattern, body string, status int, answer string) {
	b.m.t.Helper()
	if w := b.do(pattern, body); w.Code != status || strings.TrimSpace(w.Body.String()) != answer {
		b.m.t.Fatalf("%s: %d %s, want %d %s", pattern, w.Code, w.Body.String(), status, answer)
	}
}

const requested, signedIn = `{"status":"requested"}`, `{"status":"signed_in"}`

func errorIs(code string) string { return `{"error":"` + code + `"}` }
func asking(email string) string { return `{"email":"` + email + `"}` }
func typing(code string) string  { return `{"code":"` + code + `"}` }

// stateIs is the state's answer. In these tests what opens sign-in opens sign-up with it.
func stateIs(open, in bool) string {
	return fmt.Sprintf(`{"open":%[1]v,"provider":"","sign_up":%[1]v,"signed_in":%[2]v}`, open, in)
}
func (b *browser) ask(email string) {
	b.m.t.Helper()
	b.want(memberhttp.CodePath, asking(email), 202, requested)
}

// subject is whom the browser's token names.
func (b *browser) subject() string {
	b.m.t.Helper()
	parts := strings.Split(b.cookies[memberhttp.MemberCookie], ".")
	if len(parts) != 3 {
		b.m.t.Fatalf("the browser holds no token")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	var claims struct{ Sub string }
	if err != nil || json.Unmarshal(raw, &claims) != nil {
		b.m.t.Fatalf("the token does not read: %v", err)
	}
	return claims.Sub
}

// counts is how many rows each table of the test's schema holds.
func (m *members) counts() map[string]int {
	m.t.Helper()
	rows, err := m.super.QueryContext(m.t.Context(), `SELECT table_name FROM information_schema.tables WHERE table_schema = current_schema()`)
	if err != nil {
		m.t.Fatal(err)
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			m.t.Fatal(err)
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil || len(names) < 20 {
		m.t.Fatalf("%d tables, %v", len(names), err)
	}
	counts := map[string]int{}
	for _, name := range names {
		var n int
		if err := m.super.QueryRowContext(m.t.Context(), `SELECT count(*) FROM "`+name+`"`).Scan(&n); err != nil {
			m.t.Fatal(err)
		}
		counts[name] = n
	}
	return counts
}

func TestAMemberSignsIn(t *testing.T) {
	m := openMembers(t, slog.New(slog.DiscardHandler))
	b := m.browser("192.0.2.1")
	before := m.counts()

	// Nothing is served, or what is served does not name the relay's terms: closed.
	b.want(memberhttp.StatePath, "", 200, stateIs(false, false))
	b.want(memberhttp.CodePath, asking("alice@example.test"), 503, errorIs("sign_in_closed"))
	unfinished := withTheRelay
	unfinished.ProcessorTerms = []core.ProcessorTerms{withTheRelay.ProcessorTerms[0]}
	unfinished.ProcessorTerms[0].DPA = ""
	m.served.Set(unfinished)
	b.want(memberhttp.CodePath, asking("alice@example.test"), 503, errorIs("sign_in_closed"))
	b.want(memberhttp.VerifyPath, typing("123456"), 503, errorIs("sign_in_closed"))

	m.served.Set(withTheRelay)
	b.want(memberhttp.StatePath, "", 200, stateIs(true, false))
	b.ask(" Alice@Example.Test ")
	mail := <-m.posts
	if mail.to != "alice@example.test" {
		t.Errorf("the code went to %q", mail.to)
	}
	b.want(memberhttp.VerifyPath, typing(mail.code), 200, signedIn)
	b.want(memberhttp.StatePath, "", 200, stateIs(true, true))

	var id, login, pseudonym string
	if err := m.super.QueryRowContext(t.Context(), `SELECT member_id, login_identifier, pseudonym FROM member`).Scan(&id, &login, &pseudonym); err != nil {
		t.Fatal(err)
	}
	if id != b.subject() || login != "alice@example.test" || pseudonym == "" || pseudonym == id {
		t.Errorf("the row is %q, %q, %q for the token's %q", id, login, pseudonym, b.subject())
	}
	// The sign-in wrote the member and the key, and no log's row nor anything else.
	want := before
	want["member"]++
	want["sealed_key"]++
	if got := m.counts(); !reflect.DeepEqual(got, want) {
		t.Errorf("the tables hold %v, want %v", got, want)
	}

	b.want(memberhttp.SignOutPath, `{}`, 204, "")
	b.want(memberhttp.StatePath, "", 200, stateIs(true, false))

	// The same address is the same member, and makes no row.
	b.ask("alice@example.test")
	b.want(memberhttp.VerifyPath, typing((<-m.posts).code), 200, signedIn)
	if b.subject() != id {
		t.Errorf("the second sign-in names %q, and the first %q", b.subject(), id)
	}

	// The record is withdrawn between the code and the sign-in: that stops it, and leaves
	// whoever is signed in as they are.
	late := m.browser("192.0.2.2")
	late.ask("bob@example.test")
	code := (<-m.posts).code
	m.served.Set(app.Snapshot{})
	late.want(memberhttp.VerifyPath, typing(code), 503, errorIs("sign_in_closed"))
	b.want(memberhttp.StatePath, "", 200, stateIs(false, true))
	m.served.Set(withTheRelay)

	// Two browsers sign in at once with an address nobody has: one row, and one member.
	two := []*browser{m.browser("192.0.2.3"), m.browser("192.0.2.4")}
	codes := make([]string, 2)
	for i := range two {
		two[i].ask("carol@example.test")
		codes[i] = (<-m.posts).code
	}
	var together sync.WaitGroup
	answers := make([]*httptest.ResponseRecorder, 2)
	for i := range two {
		together.Go(func() { answers[i] = two[i].do(memberhttp.VerifyPath, typing(codes[i])) })
	}
	together.Wait()
	for i, w := range answers {
		if w.Code != 200 {
			t.Fatalf("browser %d: %d %s", i, w.Code, w.Body.String())
		}
	}
	if two[0].subject() != two[1].subject() {
		t.Errorf("one address is two members: %q and %q", two[0].subject(), two[1].subject())
	}
	want["member"]++
	if got := m.counts(); !reflect.DeepEqual(got, want) {
		t.Errorf("after all of it the tables hold %v, want %v", got, want)
	}

	// The member's row is gone: the next request signs the browser out.
	if _, err := m.super.ExecContext(t.Context(), `DELETE FROM member WHERE member_id = $1`, id); err != nil {
		t.Fatal(err)
	}
	b.want(memberhttp.StatePath, "", 200, stateIs(true, false))
	if len(b.cookies) != 0 {
		t.Errorf("a signed-out browser still holds %v", b.cookies)
	}
}

// TestEachHostServesItsOwnRoutes: the app's page and the theme's sheet answer on the app's
// host, and neither host answers the other's routes.
func TestEachHostServesItsOwnRoutes(t *testing.T) {
	m := openMembers(t, slog.New(slog.DiscardHandler))
	get := func(host, path string) int {
		w := httptest.NewRecorder()
		m.h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "https://"+host+path, nil))
		return w.Code
	}
	for _, c := range []struct {
		host, path string
		want       int
	}{
		{appHost, "/", 200}, {appHost, "/v1/theme.css", 200}, {appHost, "/v1/member/state", 200}, {appHost, "/healthz", 200},
		{appHost, "/v1/console/state", 404}, {consoleHost, "/v1/member/state", 404}, {consoleHost, "/", 200},
		{"elsewhere.example.test", "/", 404}, {"elsewhere.example.test", "/v1/member/state", 404},
	} {
		if got := get(c.host, c.path); got != c.want {
			t.Errorf("%s on %s: %d, want %d", c.path, c.host, got, c.want)
		}
	}
}

// TestARunningInstanceMountsTheApp runs the whole instance with an app configured: it is
// mounted, and closed, since nothing is served.
func TestARunningInstanceMountsTheApp(t *testing.T) {
	_, base, prefix, superURL, schema := migrated(t)
	s := secret.Secrets{Current: newSecret(t)}
	runMigrator(t, superURL, schema, prefix, s)
	cfg := testConfig(base, s)
	cfg.Console = config.ConsoleConfig{Origin: consoleOrigin, Host: consoleHost, RPID: consoleHost, OperatorEmail: "operator@example.test",
		Mail: config.MailConfig{Host: relayHost, Port: 587, TLS: "starttls", From: "mentor@example.test"}}
	cfg.App = config.AppConfig{Origin: appOrigin, Host: appHost, RPID: appHost}
	c := start(t, cfg, prefix, rand.Int63())
	state := func() string {
		r, err := http.NewRequest(http.MethodGet, c.base+"/v1/member/state", nil)
		if err != nil {
			t.Fatal(err)
		}
		r.Host = appHost
		res, err := http.DefaultClient.Do(r)
		if err != nil {
			return ""
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return strings.TrimSpace(string(b))
	}
	waitFor(t, "the app answered", func() bool { return state() == stateIs(false, false) })
	c.stop(t)
	if !strings.Contains(c.out.String(), `msg="member app mounted"`) {
		t.Errorf("no line says that the app is mounted:\n%s", c.out.String())
	}

	c = start(t, testConfig(base, s), prefix, rand.Int63())
	eventually(t, c.base+"/readyz", http.StatusOK)
	c.stop(t)
	if !strings.Contains(c.out.String(), `msg="member app not configured"`) {
		t.Errorf("no line says that there is no app:\n%s", c.out.String())
	}
}

// TestLogScanTheMemberApp takes addresses, codes, challenges, tokens and internet addresses
// through a sign-in and through every refusal, and reads what the instance wrote.
func TestLogScanTheMemberApp(t *testing.T) {
	var out safeBuffer
	m := openMembers(t, newLogger(&out, slog.LevelDebug))
	secrets := []string{proxy}
	n := 0
	fresh := func() (*browser, string) { // a browser and an address of its own
		n++
		email := strings.ToLower(planted["email"]) + "-" + strconv.Itoa(n) + "@example.test"
		b := m.browser("198.51.100." + strconv.Itoa(n))
		secrets = append(secrets, email, b.ip)
		return b, email
	}
	keep := func(b *browser) {
		for _, v := range b.cookies {
			secrets = append(append(secrets, v), strings.Split(v, ".")...)
		}
	}
	coded := func(b *browser, email string) string {
		t.Helper()
		b.ask(email)
		mail := <-m.posts
		secrets = append(secrets, mail.code)
		keep(b)
		return mail.code
	}
	wrong := func(code string) string {
		if code == "000000" {
			return "000001"
		}
		return "000000"
	}

	b, email := fresh()
	b.want(memberhttp.CodePath, asking(email), 503, errorIs("sign_in_closed"))
	m.set(func() { m.ready = errors.New(planted["secret"]) })
	b.want(memberhttp.CodePath, asking(email), 503, errorIs("not_ready"))
	m.set(func() { m.ready = nil })
	m.served.Set(withTheRelay)

	b.want(memberhttp.CodePath, asking(email+","+email), 400, errorIs("bad_address"))
	code := coded(b, email)
	b.want(memberhttp.VerifyPath, typing(planted["code"]), 400, errorIs("bad_request"))
	for range 4 {
		b.want(memberhttp.VerifyPath, typing(wrong(code)), 400, errorIs("code_wrong"))
	}
	b.want(memberhttp.VerifyPath, typing(wrong(code)), 400, errorIs("code_spent"))
	b.want(memberhttp.VerifyPath, typing(code), 400, errorIs("code_gone"))

	b, email = fresh()
	code = coded(b, email)
	b.want(memberhttp.VerifyPath, typing(code), 200, signedIn)
	keep(b)
	b.want(memberhttp.StatePath, "", 200, stateIs(true, true))
	b.do("GET /"+email+"?q="+code, "") // in a request line
	b.do("GET /assets/"+email+"?q="+b.cookies[memberhttp.MemberCookie], "")

	// What the guard refuses, and a body that does not read, each holding the live token, and
	// the token with a byte more.
	token := b.cookies[memberhttp.MemberCookie]
	for _, c := range []struct {
		code   string
		change func(*http.Request)
	}{
		{"wrong_audience", func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+token) }},
		{"wrong_audience", func(r *http.Request) { r.Header.Set("X-Member-ID", email) }},
		{"bad_origin", func(r *http.Request) { r.Header.Set("Origin", "https://"+code+".example.test") }},
		{"not_json", func(r *http.Request) { r.Header.Set("Content-Type", email) }},
		{"bad_request", func(r *http.Request) { r.Body = io.NopCloser(strings.NewReader(`{"code":"` + code)) }},
	} {
		if w := b.do(memberhttp.VerifyPath, typing(code), c.change); strings.TrimSpace(w.Body.String()) != errorIs(c.code) {
			t.Errorf("%d %s, want %s", w.Code, w.Body.String(), c.code)
		}
	}
	if got := strings.Count(out.String(), "reason=bad_request"); got != 2 {
		t.Errorf("%d lines say bad_request, want 2: a code that is none, and a body that does not read", got)
	}

	// A passkey is added and used, and refused in every way. What each ceremony held is
	// kept: its name, its challenge, the passkey's identifier and key, and the member's own.
	begin := func(b *browser, pattern string) (string, json.RawMessage) {
		t.Helper()
		ceremony, options := b.begin(pattern)
		var o struct {
			PublicKey struct {
				Challenge string
				User      struct{ ID string }
			}
		}
		if err := json.Unmarshal(options, &o); err != nil || o.PublicKey.Challenge == "" {
			t.Fatalf("the options do not read: %s", options)
		}
		secrets = append(secrets, ceremony, o.PublicKey.Challenge, o.PublicKey.User.ID)
		return ceremony, options
	}
	secrets = append(secrets, b.subject())
	pass := passkeytest.New(t, appHost, appOrigin)
	for _, raw := range [][]byte{pass.ID, pass.PublicKey(t)} {
		secrets = append(secrets, base64.RawURLEncoding.EncodeToString(raw), base64.StdEncoding.EncodeToString(raw), hex.EncodeToString(raw))
	}
	// held is a credential whose every part is kept.
	held := func(credential []byte) []byte {
		t.Helper()
		var c struct{ Response map[string]string }
		if err := json.Unmarshal(credential, &c); err != nil || len(c.Response) < 2 {
			t.Fatalf("the credential does not read: %s", credential)
		}
		for _, part := range c.Response {
			secrets = append(secrets, part)
		}
		return credential
	}
	ceremony, options := begin(b, memberhttp.PasskeyBeginPath)
	b.want(memberhttp.PasskeyFinishPath, `{"ceremony":"`+ceremony, 400, errorIs("bad_request"))
	b.want(memberhttp.PasskeyFinishPath, finishing(ceremony, held(pass.Create(t, options))), 200, added)
	ceremony, options = begin(b, memberhttp.PasskeyBeginPath)
	b.want(memberhttp.PasskeyFinishPath, finishing(ceremony, held(pass.Create(t, options))), 400, errorIs("passkey_failed"))
	ceremony, options = begin(b, memberhttp.PasskeySignInBeginPath)
	b.want(memberhttp.PasskeySignInFinishPath, finishing(ceremony, held(pass.Get(t, options))), 200, signedIn)
	keep(b)
	elsewhere := *pass
	elsewhere.Origin = "https://" + email[:strings.Index(email, "@")] + ".example.test"
	ceremony, options = begin(b, memberhttp.PasskeySignInBeginPath)
	b.want(memberhttp.PasskeySignInFinishPath, finishing(ceremony, held(elsewhere.Get(t, options))), 401, errorIs("passkey_refused"))

	b.want(memberhttp.SignOutPath, `{}`, 204, "")
	b.cookies[memberhttp.MemberCookie] = token + "A"
	b.want(memberhttp.StatePath, "", 200, stateIs(true, false))

	// An address past its share, a relay that quotes the address, and a sender that panics
	// with it.
	b, email = fresh()
	for range 5 {
		coded(b, email)
	}
	b.ask(email)
	waitFor(t, "the address's share was used up", func() bool { return strings.Contains(out.String(), "reason=address_limit") })
	m.set(func() {
		m.relay = func(_ context.Context, to, body string) error {
			return errors.New("550 no such user " + to + " " + body)
		}
	})
	b, email = fresh()
	b.ask(email)
	waitFor(t, "the relay refused", func() bool { return strings.Contains(out.String(), "reason=relay_failed") })
	m.set(func() { m.relay = func(_ context.Context, to, _ string) error { panic(to) } })
	b, email = fresh()
	b.ask(email)
	waitFor(t, "the sender panicked", func() bool { return strings.Contains(out.String(), "reason=panic") })

	// One internet address past its share of attempts, and a relay that hangs until there is
	// no place left.
	b, _ = fresh()
	for range 100 {
		b.do(memberhttp.VerifyPath, typing("123456"))
	}
	b.want(memberhttp.VerifyPath, typing("123456"), 429, errorIs("too_many_requests"))
	m.set(func() { m.relay = func(ctx context.Context, _, _ string) error { <-ctx.Done(); return ctx.Err() } })
	for {
		b, email = fresh()
		if w := b.do(memberhttp.CodePath, asking(email)); w.Code != http.StatusAccepted {
			if w.Code != 503 || strings.TrimSpace(w.Body.String()) != errorIs("busy") {
				t.Fatalf("with every place taken: %d %s", w.Code, w.Body.String())
			}
			break
		}
		keep(b)
	}

	// The database is gone.
	m2 := openMembers(t, newLogger(&out, slog.LevelDebug))
	m2.served.Set(withTheRelay)
	b, email = fresh()
	b.m = m2
	b.ask(email)
	mail := <-m2.posts
	secrets = append(secrets, mail.code)
	keep(b)
	m2.pools.Close()
	b.want(memberhttp.VerifyPath, typing(mail.code), 503, errorIs("unavailable"))

	text := strings.ToLower(out.String())
	for _, line := range []string{`msg="sign-in code sent"`, `msg="member signed in"`, `msg="sign-in key created"`, `msg="member app mounted"`,
		`msg="member passkey added"`, `msg="member passkey not added" reason=bad_request`, `msg="member passkey not added" reason=passkey_failed`,
		`route="post /v1/sign-in/passkey/begin" status=200`, `route="post /v1/sign-in/passkey/finish" status=200`,
		`route="post /v1/member/passkey/begin" status=200`, `route="post /v1/member/passkey/finish" status=200`, "reason=passkey_refused",
		`route="post /v1/sign-in/verify" status=200`,
		"reason=sign_in_closed", "reason=not_ready", "reason=bad_address", "reason=bad_request", "reason=code_wrong", "reason=code_spent",
		"reason=code_gone", "reason=too_many_requests", "reason=busy", "reason=unavailable"} {
		if !strings.Contains(text, line) {
			t.Errorf("control: no line holds %s", line)
		}
	}
	if strings.Contains(text, "message withheld") {
		t.Error("a message of the member app is not among the logger's")
	}
	found := leaked(out.String())
	for _, v := range secrets {
		// A code's six digits could stand in a time of day's fraction; as a word they do not.
		if v != "" && regexp.MustCompile(`(^|[^0-9a-z.])`+regexp.QuoteMeta(strings.ToLower(v))+`($|[^0-9a-z])`).MatchString(text) {
			found = append(found, v)
		}
	}
	if len(found) > 0 {
		t.Errorf("the member app's log holds %q:\n%s", found, out.String())
	}
}

// address is a string that names a host to call.
var address = regexp.MustCompile(`[a-z][a-z0-9+.-]*://[^/\s]`)

// callers are the names by which a package's code calls another machine, by import path.
var callers = map[string]*regexp.Regexp{
	"net/http":   regexp.MustCompile(`^(Client|Transport|RoundTripper|DefaultClient|DefaultTransport|Get|Head|Post|PostForm|NewRequest|NewRequestWithContext)$`),
	"net":        regexp.MustCompile(`^(Dial|Lookup|Resolver|DefaultResolver)`),
	"crypto/tls": regexp.MustCompile(`^(Dial|Client$)`),
}

// callsOut returns every use in a source of what could reach a supplier: a client, a
// request or a dial, a string that holds an address with a host, and a supplier's domain.
func callsOut(t *testing.T, name, src string, domains []string) []string {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), name, src, 0)
	if err != nil {
		t.Fatal(err)
	}
	var found []string
	names := map[string]*regexp.Regexp{}
	for _, imp := range f.Imports {
		path, _ := strconv.Unquote(imp.Path.Value)
		banned := callers[path]
		if banned == nil {
			continue
		}
		local := path[strings.LastIndex(path, "/")+1:]
		if imp.Name != nil {
			local = imp.Name.Name
		}
		if local == "." {
			found = append(found, "import . "+path)
		}
		names[local] = banned
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			if pkg, ok := n.X.(*ast.Ident); ok && names[pkg.Name] != nil && names[pkg.Name].MatchString(n.Sel.Name) {
				found = append(found, pkg.Name+"."+n.Sel.Name)
			}
		case *ast.BasicLit:
			text, err := strconv.Unquote(n.Value)
			if n.Kind != token.STRING || err != nil {
				return true
			}
			if address.MatchString(strings.ToLower(text)) {
				found = append(found, text)
			}
			for _, d := range domains {
				if strings.Contains(strings.ToLower(text), d) {
					found = append(found, text)
				}
			}
		}
		return true
	})
	return found
}

// TestNoSupplierOnTheMemberPath reads the source a member's sign-in runs through: it makes
// no call of its own and names no address and no supplier's domain (AC 5).
func TestNoSupplierOnTheMemberPath(t *testing.T) {
	const head = "package x\nimport (\"net/http\"; \"net\"; tlsx \"crypto/tls\")\n"
	for _, c := range []struct {
		src  string
		want int
	}{
		{head + `func f() { _, _ = http.Get("x") }`, 1},
		{head + `var c http.Client`, 1},
		{head + `var c = &http.Transport{}`, 1},
		{head + `func f() { _, _ = http.NewRequestWithContext(nil, "GET", "x", nil) }`, 1},
		{head + `func f() { _, _ = net.Dial("tcp", "x") }`, 1},
		{head + `func f() { _, _ = net.LookupHost("x") }`, 1},
		{head + `func f() { _, _ = tlsx.Dial("tcp", "x", nil) }`, 1},
		{"package x\nimport . \"net/http\"", 1},
		{"package x\nimport other \"net/http\"\nvar c other.Client", 1},
		{"package x\nvar s = \"HTTPS://licence.example/check\"", 1},
		{"package x\nvar s = `see licence.supplier.example for it`", 1},
		{head + "// https://licence.supplier.example\nvar h http.Handler\nvar s, _, _ = strings.Cut(o, \"://\")", 0},
	} {
		if got := callsOut(t, "plant.go", c.src, []string{"supplier.example"}); len(got) != c.want {
			t.Errorf("in %q the scan found %q, want %d", c.src, got, c.want)
		}
	}
	read := 0
	for _, dir := range []string{"identity", "identity/member", "identity/passkey", "identity/provider", "identity/federation", "storage/member", "transport/member", "transport/surface"} {
		files, err := filepath.Glob(filepath.Join("..", "..", dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		before := read
		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			src, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			read++
			for _, use := range callsOut(t, file, string(src), config.SupplierDomains()) {
				// The operator's own provider is called by the one client under identity.
				if dir == "identity/federation" && (use == "net.Dialer" || use == "http.Client" || use == "http.Transport" || use == "http.RoundTripper") {
					continue
				}
				t.Errorf("%s: %s", file, use)
			}
		}
		if read == before {
			t.Errorf("no source was read under %s", dir)
		}
	}
}
