package provider

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	gooidc "github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"mentor.example/server/identity/member"
	"mentor.example/server/identity/member/membertest"
	storemember "mentor.example/server/storage/member"
)

// libraryLog is what the library writes to Go's default logger, which the instance discards.
var libraryLog bytes.Buffer

func TestMain(m *testing.M) {
	slog.SetDefault(slog.New(slog.NewTextHandler(&libraryLog, nil)))
	os.Exit(m.Run())
}

const (
	verifier  = "a-verifier-of-forty-three-characters-or-more-1"
	back      = "https://members.example.com/return"
	theSecret = "the-platforms-own-secret"
	theMember = storemember.MemberID("aaaaaaaaaaaaaaaaaaaaaaaaaa")
	theEmail  = "member@mail.example"
)

func challengeOf(v string) string {
	sum := sha256.Sum256([]byte(v))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func platformOf(letter string, uris ...string) Platform {
	sum := sha256.Sum256([]byte(theSecret + letter))
	return Platform{ClientID: strings.Repeat(letter, 26), Name: "Oakfield " + letter, SecretSHA256: hex.EncodeToString(sum[:]), RedirectURIs: uris}
}

// subjectOf stands in for core.PairwiseSubject: identity does not import core.
func subjectOf(client string, id storemember.MemberID) string {
	return challengeOf(client + "/" + string(id))
}

// people is the member rows, by hand.
type people struct {
	mu   sync.Mutex
	rows map[storemember.MemberID]string
	err  error
}

func (p *people) Exists(_ context.Context, id storemember.MemberID) (bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	_, ok := p.rows[id]
	return ok, p.err
}

func (p *people) LoginIdentifierOf(_ context.Context, id storemember.MemberID) (storemember.LoginIdentifier, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return storemember.LoginIdentifier(p.rows[id]), p.err
}

// bench is a provider on a server of its own, with its platforms, records and clock by hand.
type bench struct {
	*Service
	t         *testing.T
	srv       *httptest.Server
	people    *people
	platforms []Platform
	closed    map[string]bool
	ready     error
	ahead     time.Duration // how far the clock is past the machine's
	log       bytes.Buffer
	ip        string
}

func (b *bench) now() time.Time { return time.Now().Add(b.ahead) }

func newBench(t *testing.T) *bench {
	t.Helper()
	b := &bench{t: t, ip: "192.0.2.1", closed: map[string]bool{}, people: &people{rows: map[storemember.MemberID]string{theMember: theEmail}},
		platforms: []Platform{platformOf("a", back), platformOf("b", "https://other.example.org/cb")}}
	mux := http.NewServeMux()
	b.srv = httptest.NewServer(mux)
	t.Cleanup(b.srv.Close)
	log := slog.New(slog.NewTextHandler(&b.log, nil))
	keys := member.NewKeys(membertest.New(), keyKind(), log, b.now)
	var err error
	b.Service, err = New(b.people, keys, Settings{
		Origin: b.srv.URL, Ready: func() error { return b.ready },
		Platforms: func() []Platform {
			out := slices.Clone(b.platforms)
			for i := range out {
				out[i].Open = !b.closed[out[i].ClientID]
			}
			return out
		},
		Subject: subjectOf,
		Log:     log, Now: b.now,
	})
	if err != nil {
		t.Fatal(err)
	}
	send := func(w http.ResponseWriter, a Answer) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(a.Status)
		_, _ = w.Write(a.Body)
	}
	mux.HandleFunc("GET "+DiscoveryPath, func(w http.ResponseWriter, _ *http.Request) { send(w, Answer{Status: 200, Body: b.Discovery()}) })
	mux.HandleFunc("GET "+KeysPath, func(w http.ResponseWriter, r *http.Request) {
		a, err := b.KeySet(r)
		if err != nil {
			t.Error(err)
		}
		send(w, a)
	})
	mux.HandleFunc("POST "+TokenPath, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		form, _ := url.ParseQuery(string(body))
		send(w, b.Token(r, form))
	})
	mux.HandleFunc("GET "+UserinfoPath, func(w http.ResponseWriter, r *http.Request) { send(w, b.Userinfo(r)) })
	return b
}

// asking is a good request from platform a, with some of its parameters changed. A nil value
// takes one out.
func asking(change url.Values) url.Values {
	q := url.Values{
		"client_id": {strings.Repeat("a", 26)}, "redirect_uri": {back}, "response_type": {"code"}, "scope": {"openid email"},
		"state": {"the-state"}, "nonce": {"the-nonce"}, "code_challenge": {challengeOf(verifier)}, "code_challenge_method": {"S256"},
	}
	for k, v := range change {
		if q[k] = v; v == nil {
			delete(q, k)
		}
	}
	return q
}

func (b *bench) authorize(rawQuery string) (Begun, error) {
	b.t.Helper()
	return b.Authorize(httptest.NewRequest("GET", AuthorizePath+"?"+rawQuery, nil), b.ip)
}

func (b *bench) begin(change url.Values) (browser, request string) {
	b.t.Helper()
	got, err := b.authorize(asking(change).Encode())
	if err != nil || got.Location != ContinuePath || got.Browser == "" {
		b.t.Fatalf("a good request: %+v, %v", got, err)
	}
	w, err := b.Waiting(context.Background(), got.Browser, nil)
	if err != nil {
		b.t.Fatal(err)
	}
	return got.Browser, w.Asked
}

func (b *bench) signedIn() member.Session {
	return member.Session{Member: theMember, SignedInAt: b.now().Truncate(time.Second)}
}

// codeOf is the code in the address a platform gets the member back at.
func codeOf(t *testing.T, location string) string {
	t.Helper()
	u, err := url.Parse(location)
	if err != nil || u.Query().Get("code") == "" {
		t.Fatalf("there is no code in %q, %v", location, err)
	}
	if got := u.Query().Get("state"); got != "the-state" {
		t.Errorf("the state came back as %q", got)
	}
	return u.Query().Get("code")
}

func (b *bench) code(change url.Values, share bool) string {
	b.t.Helper()
	browser, request := b.begin(change)
	location, err := b.Continue(context.Background(), browser, request, b.signedIn(), share)
	if err != nil {
		b.t.Fatal(err)
	}
	return codeOf(b.t, location)
}

func exchanging(code string, change url.Values) url.Values {
	f := url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {back}, "code_verifier": {verifier}}
	for k, v := range change {
		if f[k] = v; v == nil {
			delete(f, k)
		}
	}
	return f
}

// token posts a form as platform a's server, with its secret in the header unless the form
// has one.
func (b *bench) token(f url.Values) (int, map[string]any) {
	b.t.Helper()
	r, err := http.NewRequest("POST", b.srv.URL+TokenPath, strings.NewReader(f.Encode()))
	if err != nil {
		b.t.Fatal(err)
	}
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if !f.Has("client_id") {
		r.SetBasicAuth(strings.Repeat("a", 26), theSecret+"a")
	}
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		b.t.Error(err)
		return 0, nil
	}
	defer res.Body.Close()
	out := map[string]any{}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		b.t.Error(err)
	}
	return res.StatusCode, out
}

func (b *bench) tokens(change url.Values, share bool) map[string]any {
	b.t.Helper()
	status, got := b.token(exchanging(b.code(change, share), nil))
	if status != 200 {
		b.t.Fatalf("a good exchange: %d %v", status, got)
	}
	return got
}

func (b *bench) userinfo(token string) (int, map[string]any) {
	b.t.Helper()
	r, _ := http.NewRequest("GET", b.srv.URL+UserinfoPath, nil)
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		b.t.Fatal(err)
	}
	defer res.Body.Close()
	out := map[string]any{}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		b.t.Fatal(err)
	}
	return res.StatusCode, out
}

func (b *bench) logged(line string) {
	b.t.Helper()
	if !strings.Contains(b.log.String(), line) {
		b.t.Errorf("the log has no %q:\n%s", line, b.log.String())
	}
	b.log.Reset()
}

// nullToken is a token whose claims are the word null: the library reads it as a signed one.
var nullToken = strings.Join([]string{base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"RS256"}`)), base64.RawURLEncoding.EncodeToString([]byte("null")), "c2ln"}, ".")

func TestThePlatformsRequestIsHeld(t *testing.T) {
	b := newBench(t)
	nowhere := func(name, raw, reason string) {
		t.Helper()
		if got, err := b.authorize(raw); err != nil || got != (Begun{Location: ContinuePath}) {
			t.Errorf("%s: %+v, %v; want the app's page and no request", name, got, err)
		}
		b.logged(`msg="platform sign-in refused" reason=` + reason)
	}
	with := func(change url.Values) string { return asking(change).Encode() }
	nowhere("no client", with(url.Values{"client_id": nil}), "unknown_platform")
	nowhere("two clients", with(url.Values{"client_id": {strings.Repeat("a", 26), strings.Repeat("a", 26)}}), "unknown_platform")
	nowhere("another client", with(url.Values{"client_id": {strings.Repeat("c", 26)}}), "unknown_platform")
	long := with(url.Values{"x": {""}})
	long = strings.Replace(long, "x=", "x="+strings.Repeat("x", 4096-len(long)), 1)
	if got, err := b.authorize(long); err != nil || got.Browser == "" {
		t.Errorf("a query of 4 KiB: %+v, %v", got, err)
	}
	nowhere("a query of a byte over 4 KiB", long+"x", "unknown_platform")
	nowhere("a query that does not read", with(nil)+"&%zz", "unknown_platform")
	nowhere("no address", with(url.Values{"redirect_uri": nil}), "redirect_uri")
	nowhere("two addresses, the good one last", with(url.Values{"redirect_uri": {"https://evil.example/", back}}), "redirect_uri")
	nowhere("the good one twice", with(url.Values{"redirect_uri": {back, back}}), "redirect_uri")
	for _, uri := range []string{back + "/", back + "?a=1", "https://MEMBERS.example.com/return", "https://members.example.com/Return", back + "#x",
		"https://members.example.com", "http://members.example.com/return", "https://members.example.com:443/return", " " + back, "https://other.example.org/cb"} {
		nowhere(uri, with(url.Values{"redirect_uri": {uri}}), "redirect_uri")
	}

	for name, c := range map[string]struct {
		change      url.Values
		err, reason string
	}{
		"no challenge":      {url.Values{"code_challenge": nil, "code_challenge_method": nil}, "invalid_request", "no_pkce"},
		"no method":         {url.Values{"code_challenge_method": nil}, "invalid_request", "no_pkce"},
		"the plain method":  {url.Values{"code_challenge": {verifier[:43]}, "code_challenge_method": {"plain"}}, "invalid_request", "no_pkce"},
		"42 characters":     {url.Values{"code_challenge": {challengeOf(verifier)[1:]}}, "invalid_request", "no_pkce"},
		"another alphabet":  {url.Values{"code_challenge": {"+" + challengeOf(verifier)[1:]}}, "invalid_request", "no_pkce"},
		"form_post":         {url.Values{"response_mode": {"form_post"}}, "invalid_request", "bad_request"},
		"no openid":         {url.Values{"scope": {"email"}}, "invalid_scope", "bad_request"},
		"no scope":          {url.Values{"scope": nil}, "invalid_request", "bad_request"},
		"another type":      {url.Values{"response_type": {"token"}}, "unsupported_response_type", "bad_request"},
		"two types":         {url.Values{"response_type": {"code id_token"}}, "unsupported_response_type", "bad_request"},
		"a request address": {url.Values{"request_uri": {"https://x.example/r"}}, "request_uri_not_supported", "bad_request"},
		"an age in words":   {url.Values{"max_age": {"abc"}}, "invalid_request", "bad_request"},
		"an age below none": {url.Values{"max_age": {"-1"}}, "invalid_request", "bad_request"},
		"two scopes":        {url.Values{"scope": {"openid", "openid"}}, "invalid_request", "bad_request"},
		"no type":           {url.Values{"response_type": nil}, "invalid_request", "bad_request"},
		"a request object":  {url.Values{"request": {"abc"}}, "request_not_supported", "bad_request"},
		"prompt=none":       {url.Values{"prompt": {"none"}}, "login_required", "prompt_none"},
		"none and another":  {url.Values{"prompt": {"none login"}}, "invalid_request", "bad_request"},
	} {
		got, err := b.authorize(asking(c.change).Encode())
		u, bad := url.Parse(got.Location)
		if err != nil || bad != nil || got.Browser != "" || !strings.HasPrefix(got.Location, back+"?") || u.Query().Get("error") != c.err || u.Query().Get("state") != "the-state" {
			t.Errorf("%s: %+v, %v; want %s at the platform", name, got, err, c.err)
		}
		b.logged(`msg="platform sign-in refused" reason=` + c.reason)
	}
	// The one mode whose answer goes in the fragment: the platform chose it.
	if got, err := b.authorize(asking(url.Values{"response_mode": {"fragment"}}).Encode()); err != nil || got.Browser != "" || !strings.HasPrefix(got.Location, back+"#error=invalid_request") {
		t.Errorf("fragment: %+v, %v", got, err)
	}

	b.closed[strings.Repeat("a", 26)] = true
	b.log.Reset()
	got, err := b.authorize(asking(nil).Encode())
	if err != nil || got.Browser != "" || !strings.Contains(got.Location, "error=temporarily_unavailable") {
		t.Errorf("without a record: %+v, %v", got, err)
	}
	b.logged("reason=no_record")
	delete(b.closed, strings.Repeat("a", 26))

	// What has no meaning here is ignored, and so is another spelling of what has: the library
	// would take either, by chance, and a hint with no claims would bring it down.
	b.begin(url.Values{"id_token_hint": {nullToken}, "ui_locales": {"en"}, "Code_Challenge_Method": {"plain"}, "Redirect_Uri": {"https://evil.example/"}})
	b.begin(nil)
	b.begin(url.Values{"response_mode": {"query"}, "prompt": {"consent"}, "scope": {"openid profile offline_access"}})

	b.ready = errors.New("no")
	if _, err := b.authorize(asking(nil).Encode()); !errors.Is(err, ErrNotReady) {
		t.Errorf("not ready: %v", err)
	}
	b.ready, b.ip = nil, "192.0.2.9"
	for range 100 {
		b.begin(nil)
	}
	if _, err := b.authorize(asking(nil).Encode()); !errors.Is(err, ErrTooMany) {
		t.Errorf("the 101st in an hour: %v", err)
	}
	b.ahead += time.Hour - 2*time.Second
	if _, err := b.authorize(asking(nil).Encode()); !errors.Is(err, ErrTooMany) {
		t.Errorf("another just before the hour: %v", err)
	}
	b.ip = "192.0.2.1"
	b.begin(nil)
}

func TestTheMemberAnswersTheirOwnRequest(t *testing.T) {
	b := newBench(t)
	ctx := context.Background()
	who := b.signedIn()
	browser, request := b.begin(nil)
	if got, err := b.Waiting(ctx, browser, nil); err != nil || got != (Waiting{Asked: request, Platform: "Oakfield a", Open: true, Email: true}) {
		t.Errorf("signed out: %+v, %v", got, err)
	}
	if got, err := b.Waiting(ctx, browser, &who); err != nil || got != (Waiting{Asked: request, Platform: "Oakfield a", Open: true, Email: true, HasEmail: true}) {
		t.Errorf("signed in: %+v, %v", got, err)
	}
	gone := func(name, browser, request string) {
		t.Helper()
		if loc, err := b.Continue(ctx, browser, request, who, false); !errors.Is(err, ErrGone) || loc != "" {
			t.Errorf("%s, a yes: %q, %v", name, loc, err)
		}
		if loc, err := b.Cancel(browser, request); !errors.Is(err, ErrGone) || loc != "" {
			t.Errorf("%s, a no: %q, %v", name, loc, err)
		}
	}
	otherBrowser, otherRequest := b.begin(url.Values{"client_id": {strings.Repeat("b", 26)}, "redirect_uri": {"https://other.example.org/cb"}})
	gone("another's request", browser, otherRequest)
	gone("another's browser", otherBrowser, request)
	gone("no browser", "", request)
	gone("no request", browser, "")

	b.closed[strings.Repeat("a", 26)] = true
	if _, err := b.Continue(ctx, browser, request, who, false); !errors.Is(err, ErrClosed) {
		t.Errorf("its record withdrawn: %v", err)
	}
	if got, err := b.Waiting(ctx, browser, &who); err != nil || got.Open {
		t.Errorf("its record withdrawn, the question: %+v, %v", got, err)
	}
	delete(b.closed, strings.Repeat("a", 26))
	b.ready = errors.New("no")
	if _, err := b.Continue(ctx, browser, request, who, false); !errors.Is(err, ErrNotReady) {
		t.Errorf("not ready: %v", err)
	}
	b.ready, b.people.err = nil, errors.New("down")
	if _, err := b.Continue(ctx, browser, request, who, true); !errors.Is(err, ErrUnavailable) {
		t.Errorf("the store down: %v", err)
	}
	b.people.err = nil

	location, err := b.Continue(ctx, browser, request, who, true)
	if err != nil || !strings.HasPrefix(location, back+"?") {
		t.Fatalf("yes: %q, %v", location, err)
	}
	gone("a second press", browser, request)

	browser, request = b.begin(nil)
	location, err = b.Cancel(browser, request)
	if u, _ := url.Parse(location); err != nil || !strings.HasPrefix(location, back+"?") || u.Query().Get("error") != "access_denied" || u.Query().Get("state") != "the-state" || u.Query().Has("code") {
		t.Errorf("no: %q, %v", location, err)
	}
	gone("after a no", browser, request)

	// The address: asked for and there, or not.
	browser, request = b.begin(url.Values{"scope": {"openid"}})
	if _, err := b.Continue(ctx, browser, request, who, true); !errors.Is(err, ErrNoAddress) {
		t.Errorf("an address the platform did not ask for: %v", err)
	}
	b.people.rows[theMember] = ""
	browser, request = b.begin(nil)
	if got, err := b.Waiting(ctx, browser, &who); err != nil || got.HasEmail {
		t.Errorf("a member with no address: %+v, %v", got, err)
	}
	if _, err := b.Continue(ctx, browser, request, who, true); !errors.Is(err, ErrNoAddress) {
		t.Errorf("an address that is not there: %v", err)
	}
	b.people.rows[theMember] = theEmail

	// The address, or the platform, leaves what is served.
	browser, request = b.begin(nil)
	b.platforms[0].RedirectURIs = []string{back + "2"}
	gone("its address withdrawn", browser, request)
	b.platforms[0].RedirectURIs = []string{back}
	gone("its address back again", browser, request)
	browser, request = b.begin(nil)
	b.platforms = b.platforms[1:]
	gone("the platform gone", browser, request)
}

func TestAPlatformCanAskForANewerSignIn(t *testing.T) {
	b := newBench(t)
	ctx := context.Background()
	for name, c := range map[string]struct {
		change url.Values
		age    time.Duration
		again  bool
		asks   bool
	}{
		"nothing asked":               {nil, 29 * 24 * time.Hour, false, false},
		"prompt=login":                {url.Values{"prompt": {"login"}}, 2 * time.Second, true, true},
		"max_age sent empty":          {url.Values{"max_age": {""}, "request": {""}, "request_uri": {""}}, time.Hour, false, false},
		"max_age=0":                   {url.Values{"max_age": {"0"}}, 2 * time.Second, true, true},
		"older than max_age":          {url.Values{"max_age": {"60"}}, 62 * time.Second, true, true},
		"younger than max_age":        {url.Values{"max_age": {"60"}}, 50 * time.Second, false, true},
		"an age no token can reach":   {url.Values{"max_age": {"2592000"}}, 29 * 24 * time.Hour, false, false},
		"an age past any clock's end": {url.Values{"max_age": {"18446744073709551615"}}, time.Hour, false, false},
	} {
		browser, request := b.begin(c.change)
		old := b.signedIn()
		old.SignedInAt = old.SignedInAt.Add(-c.age)
		if got := b.AsksNewSignIn(browser); got != c.asks {
			t.Errorf("%s: another provider is told so: %v", name, got)
		}
		w, err := b.Waiting(ctx, browser, &old)
		if err != nil || w.Again != c.again {
			t.Errorf("%s: %+v, %v", name, w, err)
		}
		_, err = b.Continue(ctx, browser, request, old, false)
		if !c.again {
			if err != nil {
				t.Errorf("%s: %v", name, err)
			}
			continue
		}
		if !errors.Is(err, ErrSignInAgain) {
			t.Errorf("%s: %v, want ErrSignInAgain", name, err)
		}
		// Once signed in anew the same request goes on, however long the member then takes.
		fresh := b.signedIn()
		b.ahead += 5 * time.Minute
		if _, err := b.Continue(ctx, browser, request, fresh, false); err != nil {
			t.Errorf("%s, signed in again: %v", name, err)
		}
	}
}

func TestACodeWorksOnce(t *testing.T) {
	b := newBench(t)
	code := b.code(nil, false)
	if status, got := b.token(exchanging(code, nil)); status != 200 || got["token_type"] != "Bearer" || got["expires_in"].(float64) < 290 || got["refresh_token"] != nil {
		t.Fatalf("a good exchange: %d %v", status, got)
	}
	b.logged(`msg="platform sign-in completed"`)
	if status, got := b.token(exchanging(code, nil)); status != 400 || got["error"] != "invalid_grant" {
		t.Errorf("used again: %d %v", status, got)
	}
	b.logged(`msg="platform sign-in refused" reason=invalid_grant`)

	code = b.code(url.Values{"scope": {"openid offline_access"}}, false)
	var wg sync.WaitGroup
	statuses := make(chan int, 40)
	for range 40 {
		wg.Go(func() { status, _ := b.token(exchanging(code, nil)); statuses <- status })
	}
	wg.Wait()
	close(statuses)
	good := 0
	for status := range statuses {
		if status == 200 {
			good++
		}
	}
	if good != 1 {
		t.Errorf("forty at once: %d got tokens, want one", good)
	}

	inForm := func(letter, secret string) url.Values {
		return url.Values{"client_id": {strings.Repeat(letter, 26)}, "client_secret": {secret}}
	}
	if status, got := b.token(exchanging(b.code(nil, false), inForm("a", theSecret+"a"))); status != 200 {
		t.Errorf("the secret in the form: %d %v", status, got)
	}
	for name, c := range map[string]struct {
		change url.Values
		status int
		err    string
	}{
		"no verifier":               {url.Values{"code_verifier": nil}, 400, "invalid_request"},
		"another verifier":          {url.Values{"code_verifier": {verifier + "x"}}, 400, "invalid_grant"},
		"another address":           {url.Values{"redirect_uri": {back + "/"}}, 400, "invalid_grant"},
		"no address":                {url.Values{"redirect_uri": nil}, 400, "invalid_grant"},
		"another platform":          {inForm("b", theSecret+"b"), 400, "invalid_grant"},
		"another platform's secret": {inForm("a", theSecret+"b"), 401, "invalid_client"},
		"no secret":                 {inForm("a", ""), 401, "invalid_client"},
		"a platform not served":     {inForm("c", theSecret+"c"), 401, "invalid_client"},
	} {
		code := b.code(nil, false)
		if status, got := b.token(exchanging(code, c.change)); status != c.status || got["error"] != c.err || got["id_token"] != nil {
			t.Errorf("%s: %d %v, want %d %s", name, status, got, c.status, c.err)
		}
		if status, got := b.token(exchanging(code, nil)); status != 400 || got["error"] != "invalid_grant" {
			t.Errorf("%s, then as it should be: %d %v, want the code spent", name, status, got)
		}
	}

	// Refused before the library, which would answer each.
	for name, change := range map[string]url.Values{
		"a refresh":            {"grant_type": {"refresh_token"}, "refresh_token": {"x"}},
		"client credentials":   {"grant_type": {"client_credentials"}},
		"an exchange":          {"grant_type": {"urn:ietf:params:oauth:grant-type:token-exchange"}},
		"a device":             {"grant_type": {"urn:ietf:params:oauth:grant-type:device_code"}},
		"a signed assertion":   {"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"}},
		"no grant type":        {"grant_type": nil},
		"the grant type twice": {"grant_type": {"authorization_code", "authorization_code"}},
	} {
		want := "unsupported_grant_type"
		if v := change["grant_type"]; len(v) != 1 {
			want = "invalid_request"
		}
		code := b.code(nil, false)
		f := exchanging(code, change)
		before := libraryLog.Len()
		if status, got := b.token(f); status != 400 || got["error"] != want {
			t.Errorf("%s: %d %v, want %s", name, status, got, want)
		}
		if libraryLog.Len() != before {
			t.Errorf("%s reached the library", name)
		}
		if status, _ := b.token(exchanging(code, nil)); status != 200 {
			t.Errorf("%s spent a code", name)
		}
	}

	// What changes in the minute between the member's yes and the platform's question.
	for name, change := range map[string]func() func(){
		"the member's row gone": func() func() {
			delete(b.people.rows, theMember)
			return func() { b.people.rows[theMember] = theEmail }
		},
		"the record withdrawn": func() func() {
			b.closed[strings.Repeat("a", 26)] = true
			return func() { delete(b.closed, strings.Repeat("a", 26)) }
		},
		"the platform gone": func() func() {
			was := b.platforms
			b.platforms = nil
			return func() { b.platforms = was }
		},
		"the store down": func() func() { b.people.err = errors.New("down"); return func() { b.people.err = nil } },
		"its address withdrawn": func() func() {
			b.platforms[0].RedirectURIs = []string{back + "2"}
			return func() { b.platforms[0].RedirectURIs = []string{back} }
		},
	} {
		code := b.code(nil, false)
		undo := change()
		if status, got := b.token(exchanging(code, nil)); status != 400 || got["error"] != "invalid_grant" {
			t.Errorf("%s: %d %v", name, status, got)
		}
		undo()
	}

	// A code in the address is not read.
	r, _ := http.NewRequest("POST", b.srv.URL+TokenPath+"?"+exchanging(b.code(nil, false), inForm("a", theSecret+"a")).Encode(), nil)
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 400 {
		t.Errorf("an exchange in the address: %d", res.StatusCode)
	}
}

// TestTheAddressIsLeftAsRegistered holds that a platform gets the member back at the address
// it registered, byte for byte, with the answer after it: the library would sort a query in
// it, spell it anew and drop what it could not read.
func TestTheAddressIsLeftAsRegistered(t *testing.T) {
	b := newBench(t)
	ctx := context.Background()
	for _, c := range []struct{ registered, join string }{
		{"https://members.example.com/return?b=2&a=1&flag&to=/a/b&x=a;b&state=theirs&code=theirs&error=theirs", "&"},
		{"https://members.example.com/return?", ""},
		{back, "?"},
	} {
		b.platforms[0].RedirectURIs = []string{c.registered}
		at := url.Values{"redirect_uri": {c.registered}}
		ask := func(more url.Values) url.Values {
			for k, v := range at {
				more[k] = v
			}
			return more
		}
		browser, request := b.begin(ask(url.Values{}))
		location, err := b.Continue(ctx, browser, request, b.signedIn(), false)
		code, rest, _ := strings.Cut(strings.TrimPrefix(location, c.registered+c.join+"code="), "&")
		if err != nil || !strings.HasPrefix(location, c.registered+c.join+"code=") || code == "" || rest != "state=the-state" {
			t.Errorf("%s, yes: %q, %v", c.registered, location, err)
		}
		if status, got := b.token(exchanging(code, at)); status != 200 {
			t.Errorf("%s, its code: %d %v", c.registered, status, got)
		}
		browser, request = b.begin(ask(url.Values{}))
		if location, err := b.Cancel(browser, request); err != nil || location != c.registered+c.join+"error=access_denied&error_description=the+member+said+no&state=the-state" {
			t.Errorf("%s, no: %q, %v", c.registered, location, err)
		}
		for name, c2 := range map[string]struct {
			change url.Values
			want   string
		}{
			"refused before the library": {url.Values{"response_type": {"token"}}, "error=unsupported_response_type&error_description=response_type+must+be+code&state=the-state"},
			"refused in the store":       {url.Values{"code_challenge": nil}, "error=invalid_request&error_description=PKCE+with+S256+is+required&state=the-state"},
			"with no state":              {url.Values{"code_challenge": nil, "state": nil}, "error=invalid_request&error_description=PKCE+with+S256+is+required"},
		} {
			if got, err := b.authorize(asking(ask(c2.change)).Encode()); err != nil || got.Location != c.registered+c.join+c2.want || got.Browser != "" {
				t.Errorf("%s, %s: %+v, %v", c.registered, name, got, err)
			}
		}
		want := c.registered + "#error=invalid_request&error_description=response_mode+must+be+query&state=the-state"
		if got, err := b.authorize(asking(ask(url.Values{"response_mode": {"fragment"}})).Encode()); err != nil || got.Location != want {
			t.Errorf("%s, in the fragment: %+v, %v", c.registered, got, err)
		}
	}
}

// TestNothingIsAnsweredWhileNotReady holds that an instance that is not ready tells a platform's
// server nothing, makes no key, and leaves a code where it is.
func TestNothingIsAnsweredWhileNotReady(t *testing.T) {
	b := newBench(t)
	code := b.code(nil, false)
	access := b.tokens(nil, false)["access_token"].(string)
	b.ready = errors.New("no")
	if status, got := b.token(exchanging(code, nil)); status != 503 || got["error"] != "temporarily_unavailable" {
		t.Errorf("an exchange: %d %v", status, got)
	}
	if status, got := b.userinfo(access); status != 503 || got["error"] != "temporarily_unavailable" {
		t.Errorf("userinfo: %d %v", status, got)
	}
	fresh := newBench(t)
	fresh.ready = errors.New("no")
	if _, err := fresh.KeySet(httptest.NewRequest("GET", KeysPath, nil)); !errors.Is(err, ErrNotReady) {
		t.Errorf("the keys: %v", err)
	}
	fresh.ready = nil
	if live, err := fresh.Keys.Live(context.Background(), false); err != nil || len(live) != 0 {
		t.Errorf("a key was made while not ready: %d, %v", len(live), err)
	}
	b.ready = nil
	if status, got := b.token(exchanging(code, nil)); status != 200 {
		t.Errorf("the same code once ready: %d %v", status, got)
	}
	if status, got := b.userinfo(access); status != 200 {
		t.Errorf("userinfo once ready: %d %v", status, got)
	}
}

// TestATokenWithNoClaimsIsRefused holds that what brings the library down is an answer here.
func TestATokenWithNoClaimsIsRefused(t *testing.T) {
	b := newBench(t)
	for name, change := range map[string]url.Values{
		"an assertion":                {"client_assertion": {nullToken}, "client_assertion_type": {"urn:ietf:params:oauth:client-assertion-type:jwt-bearer"}},
		"an assertion with no client": {"client_id": nil, "client_secret": nil, "client_assertion": {nullToken}, "client_assertion_type": {"urn:ietf:params:oauth:client-assertion-type:jwt-bearer"}},
	} {
		if status, got := b.token(exchanging(b.code(nil, false), change)); status/100 != 4 || got["error"] == nil {
			t.Errorf("%s: %d %v", name, status, got)
		}
	}
	b.log.Reset()
	if !b.answered(func() {}) || b.log.Len() != 0 {
		t.Errorf("a handler that ended: the log has %s", b.log.String())
	}
	if b.answered(func() { panic("PLANTED") }) {
		t.Error("answered does not tell a handler that came down from one that ended")
	}
	if strings.Contains(b.log.String(), "PLANTED") {
		t.Errorf("the log holds what brought the handler down:\n%s", b.log.String())
	}
	b.logged(`level=WARN msg="platform sign-in refused" reason=library_fault`)
}

func TestEachThingExpires(t *testing.T) {
	b := newBench(t)
	ctx := context.Background()
	const breath = 2 * time.Second
	browser, request := b.begin(nil)
	who := b.signedIn()
	b.ahead += 10*time.Minute - breath
	if _, err := b.Waiting(ctx, browser, nil); err != nil {
		t.Errorf("a request just before ten minutes: %v", err)
	}
	b.ahead += breath
	if _, err := b.Waiting(ctx, browser, nil); !errors.Is(err, ErrGone) {
		t.Errorf("a request at ten minutes: %v", err)
	}
	if _, err := b.Continue(ctx, browser, request, who, false); !errors.Is(err, ErrGone) {
		t.Errorf("a yes at ten minutes: %v", err)
	}

	code := b.code(nil, false)
	b.ahead += time.Minute - breath
	if status, _ := b.token(exchanging(code, nil)); status != 200 {
		t.Errorf("a code just before a minute: %d", status)
	}
	code = b.code(nil, false)
	b.ahead += time.Minute
	if status, got := b.token(exchanging(code, nil)); status != 400 || got["error"] != "invalid_grant" {
		t.Errorf("a code at a minute: %d %v", status, got)
	}

	token := b.tokens(nil, false)["access_token"].(string)
	b.ahead += 5*time.Minute - breath
	if status, _ := b.userinfo(token); status != 200 {
		t.Errorf("an access token just before five minutes: %d", status)
	}
	b.ahead += breath
	if status, _ := b.userinfo(token); status != 401 {
		t.Errorf("an access token at five minutes: %d", status)
	}
}

func TestUserinfo(t *testing.T) {
	b := newBench(t)
	subject := subjectOf(strings.Repeat("a", 26), theMember)
	shared, kept := b.tokens(nil, true), b.tokens(nil, false)
	if status, got := b.userinfo(shared["access_token"].(string)); status != 200 || !reflect.DeepEqual(got, map[string]any{"sub": subject, "email": theEmail, "email_verified": true}) {
		t.Errorf("shared: %d %v", status, got)
	}
	if status, got := b.userinfo(kept["access_token"].(string)); status != 200 || !reflect.DeepEqual(got, map[string]any{"sub": subject}) {
		t.Errorf("not shared: %d %v", status, got)
	}
	for name, token := range map[string]string{"an ID token": shared["id_token"].(string), "an unknown one": "abc", "none": "", "one with no claims": nullToken} {
		if status, got := b.userinfo(token); status != 401 || got["sub"] != nil || got["error"] != "invalid_token" {
			t.Errorf("%s: %d %v", name, status, got)
		}
	}
	// One in the address is not read.
	res, err := http.Get(b.srv.URL + UserinfoPath + "?access_token=" + url.QueryEscape(shared["access_token"].(string)))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 401 {
		t.Errorf("a token in the address: %d", res.StatusCode)
	}
	b.closed[strings.Repeat("a", 26)] = true
	if status, _ := b.userinfo(shared["access_token"].(string)); status != 401 {
		t.Errorf("the record withdrawn: %d", status)
	}
	delete(b.closed, strings.Repeat("a", 26))
	delete(b.people.rows, theMember)
	if status, got := b.userinfo(shared["access_token"].(string)); status != 401 || got["sub"] != nil {
		t.Errorf("a member who is gone: %d %v", status, got)
	}
}

func TestTheIDToken(t *testing.T) {
	b := newBench(t)
	ctx := context.Background()
	theirs, err := gooidc.NewProvider(ctx, b.srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := strings.Repeat("a", 26)
	read := func(tokens map[string]any, client string) map[string]any {
		t.Helper()
		id, err := theirs.Verifier(&gooidc.Config{ClientID: client}).Verify(ctx, tokens["id_token"].(string))
		if err != nil {
			t.Fatal(err)
		}
		if err := id.VerifyAccessToken(tokens["access_token"].(string)); err != nil {
			t.Error(err)
		}
		var claims map[string]any
		if err := id.Claims(&claims); err != nil {
			t.Fatal(err)
		}
		return claims
	}
	before := time.Now().Unix()
	claims := read(b.tokens(nil, true), client)
	want := map[string]any{
		"iss": b.srv.URL, "sub": subjectOf(client, theMember), "aud": []any{client}, "nonce": "the-nonce",
		"email": theEmail, "email_verified": true, "azp": client, "client_id": client,
	}
	for k, v := range want {
		if !reflect.DeepEqual(claims[k], v) {
			t.Errorf("%s is %v, want %v", k, claims[k], v)
		}
	}
	if iat, exp := int64(claims["iat"].(float64)), int64(claims["exp"].(float64)); iat < before || exp-iat != 300 {
		t.Errorf("iat %d and exp %d, five minutes apart from %d on", iat, exp, before)
	}
	if at := int64(claims["auth_time"].(float64)); at < before-2 || at > time.Now().Unix() {
		t.Errorf("auth_time is %d, want the sign-in's", at)
	}
	names := []string{"at_hash", "aud", "auth_time", "azp", "c_hash", "client_id", "email", "email_verified", "exp", "iat", "iss", "nonce", "sub"}
	if got := slices.Sorted(maps.Keys(claims)); !slices.Equal(got, names) {
		t.Errorf("the claims are %v, want %v and no other", got, names)
	}
	if got := read(b.tokens(nil, false), client); got["email"] != nil || got["email_verified"] != nil {
		t.Errorf("not shared, and the token has %v", got["email"])
	}

	raw := b.tokens(nil, false)["id_token"].(string)
	head, _ := base64.RawURLEncoding.DecodeString(strings.Split(raw, ".")[0])
	var header map[string]string
	live, err := b.Keys.Live(ctx, false)
	if err != nil || len(live) != 1 || json.Unmarshal(head, &header) != nil || header["alg"] != "RS256" || header["kid"] != live[0].ID || live[0].Key.private.N.BitLen() != 2048 {
		t.Errorf("the header is %s, with %d live keys, %v", head, len(live), err)
	}

	// The same member at a second platform is somebody else there.
	other := strings.Repeat("b", 26)
	code := b.code(url.Values{"client_id": {other}, "redirect_uri": {"https://other.example.org/cb"}}, false)
	status, tokens := b.token(exchanging(code, url.Values{"client_id": {other}, "client_secret": {theSecret + "b"}, "redirect_uri": {"https://other.example.org/cb"}}))
	if status != 200 {
		t.Fatalf("the second platform: %d %v", status, tokens)
	}
	if got := read(tokens, other)["sub"]; got != subjectOf(other, theMember) || got == want["sub"] {
		t.Errorf("the subject at the second platform is %v", got)
	}
}

func (b *bench) keySet() []map[string]any {
	b.t.Helper()
	res, err := http.Get(b.srv.URL + KeysPath)
	if err != nil {
		b.t.Fatal(err)
	}
	defer res.Body.Close()
	var out struct {
		Keys []map[string]any `json:"keys"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil || out.Keys == nil {
		b.t.Fatalf("the keys: %v, a list %v", err, out.Keys != nil)
	}
	return out.Keys
}

func TestTheKeysOverlap(t *testing.T) {
	b := newBench(t)
	ctx := context.Background()
	served := b.platforms
	b.platforms = nil
	if got := b.keySet(); len(got) != 0 {
		t.Errorf("with no platform there are %d keys", len(got))
	}
	b.platforms = served
	first := b.keySet()
	if len(first) != 1 || !strings.Contains(b.log.String(), `msg="identity key created"`) {
		t.Fatalf("a platform is served: %d keys", len(first))
	}
	if got := slices.Sorted(maps.Keys(first[0])); !slices.Equal(got, []string{"alg", "e", "kid", "kty", "n", "use"}) {
		t.Errorf("a key is shown as %v", got)
	}
	kid := func(token any) string {
		head, _ := base64.RawURLEncoding.DecodeString(strings.Split(token.(string), ".")[0])
		var h map[string]string
		_ = json.Unmarshal(head, &h)
		return h["kid"]
	}
	theirs, err := gooidc.NewProvider(ctx, b.srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	check := theirs.Verifier(&gooidc.Config{ClientID: strings.Repeat("a", 26)})
	old := b.tokens(nil, false)["id_token"].(string)
	if _, err := check.Verify(ctx, old); err != nil {
		t.Fatal(err)
	}
	if err := b.Keys.Rotate(ctx); err != nil {
		t.Fatal(err)
	}
	both := b.keySet()
	fresh := b.tokens(nil, false)["id_token"].(string)
	if len(both) != 2 || kid(fresh) == kid(old) || kid(fresh) != both[0]["kid"] || kid(old) != both[1]["kid"] {
		t.Errorf("after a rotation %d keys, and %s signs after %s", len(both), kid(fresh), kid(old))
	}
	if _, err := check.Verify(ctx, fresh); err != nil {
		t.Errorf("a platform that read the keys before does not take the new one: %v", err)
	}
	if err := b.Keys.Rotate(ctx); !errors.Is(err, member.ErrRotationInHand) {
		t.Errorf("a rotation in the overlap: %v", err)
	}
	b.ahead += 24*time.Hour - time.Minute
	if got := b.keySet(); len(got) != 2 {
		t.Errorf("a minute before the day is out: %d keys", len(got))
	}
	b.ahead += time.Minute
	if got := b.keySet(); len(got) != 1 || got[0]["kid"] != kid(fresh) {
		t.Errorf("after the day: %v", got)
	}
	if err := b.Keys.Rotate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := b.Keys.Retire(ctx); err != nil {
		t.Fatal(err)
	}
	if got := b.keySet(); len(got) != 1 || got[0]["kid"] == kid(fresh) {
		t.Errorf("stopped now, and the keys are %v", got)
	}
}

func TestTheDiscoveryDocument(t *testing.T) {
	b := newBench(t)
	s, err := New(b.people, b.Keys, Settings{Origin: "https://app.example.com", Platforms: b.settings.Platforms})
	if err != nil {
		t.Fatal(err)
	}
	const want = `{
  "issuer": "https://app.example.com",
  "authorization_endpoint": "https://app.example.com/oidc/authorize",
  "token_endpoint": "https://app.example.com/oidc/token",
  "userinfo_endpoint": "https://app.example.com/oidc/userinfo",
  "jwks_uri": "https://app.example.com/oidc/keys",
  "scopes_supported": [
    "openid",
    "email"
  ],
  "response_types_supported": [
    "code"
  ],
  "response_modes_supported": [
    "query"
  ],
  "grant_types_supported": [
    "authorization_code"
  ],
  "subject_types_supported": [
    "pairwise"
  ],
  "id_token_signing_alg_values_supported": [
    "RS256"
  ],
  "token_endpoint_auth_methods_supported": [
    "client_secret_basic",
    "client_secret_post"
  ],
  "code_challenge_methods_supported": [
    "S256"
  ],
  "claims_supported": [
    "iss",
    "sub",
    "aud",
    "exp",
    "iat",
    "auth_time",
    "nonce",
    "at_hash",
    "email",
    "email_verified"
  ],
  "request_parameter_supported": false,
  "request_uri_parameter_supported": false
}
`
	if got := string(s.Discovery()); got != want {
		t.Errorf("the document is\n%s", got)
	}
	theirs, err := gooidc.NewProvider(context.Background(), b.srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if got := theirs.Endpoint(); got.AuthURL != b.srv.URL+AuthorizePath || got.TokenURL != b.srv.URL+TokenPath || theirs.UserInfoEndpoint() != b.srv.URL+UserinfoPath {
		t.Errorf("go-oidc reads %+v", got)
	}
	// And go-oidc's own companion finishes a sign-in with it.
	conf := oauth2.Config{ClientID: strings.Repeat("a", 26), ClientSecret: theSecret + "a", Endpoint: theirs.Endpoint(), RedirectURL: back}
	tokens, err := conf.Exchange(context.Background(), b.code(nil, true), oauth2.VerifierOption(verifier))
	if err != nil {
		t.Fatal(err)
	}
	info, err := theirs.UserInfo(context.Background(), oauth2.StaticTokenSource(tokens))
	if err != nil || info.Email != theEmail || !info.EmailVerified {
		t.Errorf("the user's information: %+v, %v", info, err)
	}
}

func TestThereIsRoomForSoMany(t *testing.T) {
	b := newBench(t)
	for i := range 10_000 {
		b.ip = string(rune('a'+i%26)) + string(rune('a'+i/26%26)) + string(rune('a'+i/676))
		if got, err := b.authorize(asking(nil).Encode()); err != nil || got.Browser == "" {
			t.Fatal(i, got, err)
		}
	}
	b.ip, b.log = "192.0.2.1", bytes.Buffer{}
	if got, err := b.authorize(asking(nil).Encode()); err != nil || got.Browser != "" || !strings.Contains(got.Location, "error=temporarily_unavailable") {
		t.Errorf("one more than there is room for: %+v, %v", got, err)
	}
	b.logged("reason=busy")
	b.ahead += 10 * time.Minute
	b.begin(nil)
}

func TestAKeyOfAnotherKindIsNotRead(t *testing.T) {
	kind := keyKind()
	private, err := kind.New()
	if err != nil {
		t.Fatal(err)
	}
	if k, ok := kind.Read("k", private); !ok || k.id != "k" || k.private.Validate() != nil {
		t.Error("a key that was made does not read")
	}
	if _, ok := kind.Read("k", []byte("no key")); ok {
		t.Error("no key reads")
	}
	// A key of another length, and one of another kind, as PKCS #8 holds them.
	short, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Fatal(err)
	}
	_, curve, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	for name, key := range map[string]any{"an RSA key of 1,024 bits": short, "an Ed25519 key": curve} {
		held, err := x509.MarshalPKCS8PrivateKey(key)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := kind.Read("k", held); ok {
			t.Errorf("%s reads as a key that signs ID tokens", name)
		}
	}
}
