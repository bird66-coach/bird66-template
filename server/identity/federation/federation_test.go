package federation

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	jose "github.com/go-jose/go-jose/v4"
)

const returnURL = "http://app.localhost/sign-in/return"

// theirs is a provider by hand, which answers rightly until a test changes it. Every host the
// client calls is led to it, and it notes each call it gets.
type theirs struct {
	t   *testing.T
	srv *httptest.Server
	key *rsa.PrivateKey

	mu       sync.Mutex
	document map[string]any
	claims   map[string]any // laid over the good ones; a nil value takes one out
	sign     func(claims []byte) string
	answers  map[string]http.HandlerFunc // by path, in place of the good answer
	calls    []string                    // host and path
	forms    []url.Values
	secrets  []string // the Authorization header of each exchange
	asked    url.Values
}

const issuer = "http://login.example.com/realm"

func newTheirs(t *testing.T) *theirs {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	p := &theirs{t: t, key: key, claims: map[string]any{}, answers: map[string]http.HandlerFunc{}, document: map[string]any{
		"issuer": issuer, "authorization_endpoint": "http://login.example.com/authorize", "token_endpoint": "http://tokens.example.net/token",
		"jwks_uri": "http://keys.example.net/keys", "id_token_signing_alg_values_supported": []string{"RS256", "HS256", "none"},
	}}
	p.sign = p.signer(key, jose.RS256)
	p.srv = httptest.NewServer(http.HandlerFunc(p.serve))
	t.Cleanup(p.srv.Close)
	return p
}

func (p *theirs) signer(key any, alg jose.SignatureAlgorithm) func([]byte) string {
	s, err := jose.NewSigner(jose.SigningKey{Algorithm: alg, Key: jose.JSONWebKey{Key: key, KeyID: "k1"}}, nil)
	if err != nil {
		p.t.Fatal(err)
	}
	return func(claims []byte) string {
		signed, err := s.Sign(claims)
		if err != nil {
			p.t.Fatal(err)
		}
		out, _ := signed.CompactSerialize()
		return out
	}
}

func (p *theirs) serve(w http.ResponseWriter, r *http.Request) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.calls = append(p.calls, r.Host+r.URL.Path)
	if answer := p.answers[r.URL.Path]; answer != nil {
		answer(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	switch r.URL.Path {
	case "/realm/.well-known/openid-configuration":
		_ = json.NewEncoder(w).Encode(p.document)
	case "/keys":
		_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &p.key.PublicKey, KeyID: "k1", Algorithm: "RS256", Use: "sig"}}})
	case "/token":
		_ = r.ParseForm()
		p.forms, p.secrets = append(p.forms, r.PostForm), append(p.secrets, r.Header.Get("Authorization"))
		sum := sha256.Sum256([]byte(r.PostForm.Get("code_verifier")))
		if r.PostForm.Get("code") != "good" || base64.RawURLEncoding.EncodeToString(sum[:]) != p.asked.Get("code_challenge") {
			w.WriteHeader(400)
			_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
			return
		}
		claims := map[string]any{
			"iss": issuer, "aud": "mentor", "sub": "person-1", "nonce": p.asked.Get("nonce"), "iat": time.Now().Unix(),
			"exp": time.Now().Add(time.Hour).Unix(), "email": "Member@mail.example", "email_verified": true,
		}
		maps.Copy(claims, p.claims)
		maps.DeleteFunc(claims, func(_ string, v any) bool { return v == nil })
		body, _ := json.Marshal(claims)
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "their-access-token", "token_type": "Bearer", "id_token": p.sign(body)})
	default:
		w.WriteHeader(404)
	}
}

func (p *theirs) called() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := p.calls
	p.calls = nil
	return out
}

type bench struct {
	*Service
	t        *testing.T
	theirs   *theirs
	provider *Provider
	outbound func() []string
	ready    error
	reads    int
	mu       sync.Mutex
	ahead    time.Duration
	log      bytes.Buffer
}

func newBench(t *testing.T, secret string) *bench {
	t.Helper()
	b := &bench{t: t, theirs: newTheirs(t), provider: &Provider{Issuer: issuer, ClientID: "mentor", Open: true}}
	b.outbound = func() []string { return append([]string{"login.example.com"}, b.Hosts()...) }
	b.Service = New(Settings{
		ReturnURL: returnURL, ClientSecret: secret, Ready: func() error { return b.ready },
		Provider: func() (Provider, bool) {
			if b.provider == nil {
				return Provider{}, false
			}
			return *b.provider, true
		},
		// The composition root's rule is core's own; what is held here is that it is asked.
		Address: func(uri string) bool {
			u, err := url.Parse(uri)
			if err != nil || u.Scheme != "http" {
				return false
			}
			_, numbers := netip.ParseAddr(u.Hostname())
			return numbers != nil && u.Hostname() != "" && !strings.HasSuffix(u.Hostname(), "supplier.example")
		},
		Outbound: func() []string { return b.outbound() },
		Read:     func() { b.reads++ },
		Log:      slog.New(slog.NewTextHandler(&b.log, nil)),
		Now:      func() time.Time { b.mu.Lock(); defer b.mu.Unlock(); return time.Now().Add(b.ahead) },
	})
	// Every name leads to the provider by hand. Nothing else of the client is changed.
	b.client.Transport.(*held).under.(*http.Transport).DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, b.theirs.srv.Listener.Addr().String())
	}
	return b
}

func (b *bench) pass(d time.Duration) { b.mu.Lock(); b.ahead += d; b.mu.Unlock() }

// begin starts a sign-in and lets the provider see the address it is sent to.
func (b *bench) begin() (browser, state string) {
	b.t.Helper()
	location, browser, err := b.Begin(context.Background(), "192.0.2.1", false)
	if err != nil {
		b.t.Fatal(err)
	}
	u, err := url.Parse(location)
	if err != nil {
		b.t.Fatal(err)
	}
	b.theirs.mu.Lock()
	b.theirs.asked = u.Query()
	b.theirs.mu.Unlock()
	return browser, u.Query().Get("state")
}

func (b *bench) finish() (Person, error) {
	b.t.Helper()
	browser, state := b.begin()
	return b.Finish(context.Background(), browser, "good", state)
}

func TestTheProviderIsHeld(t *testing.T) {
	b := newBench(t, "")
	ctx := context.Background()
	want := Person{Issuer: issuer, Subject: "person-1", Email: "Member@mail.example"}
	if got, err := b.finish(); err != nil || got != want {
		t.Fatalf("a good sign-in: %+v, %v", got, err)
	}
	asked := b.theirs.asked
	for k, v := range map[string]string{
		"client_id": "mentor", "redirect_uri": returnURL, "response_type": "code", "scope": "openid email", "code_challenge_method": "S256", "prompt": "",
	} {
		if asked.Get(k) != v {
			t.Errorf("the provider was asked with %s %q, want %q", k, asked.Get(k), v)
		}
	}
	if len(asked.Get("state")) != 26 || len(asked.Get("nonce")) != 26 || asked.Get("state") == asked.Get("nonce") || len(asked.Get("code_challenge")) != 43 {
		t.Errorf("the state, the nonce and the challenge: %v", asked)
	}
	if form := b.theirs.forms[0]; form.Get("client_id") != "mentor" || form.Has("client_secret") || b.theirs.secrets[0] != "" || form.Get("redirect_uri") != returnURL {
		t.Errorf("with no secret the exchange was %v", form)
	}
	if location, _, err := b.Begin(ctx, "192.0.2.1", true); err != nil || !strings.Contains(location, "prompt=login") {
		t.Errorf("a new sign-in asked for: %q, %v", location, err)
	}

	refused := func(name string, browser, code, state string) {
		t.Helper()
		if who, err := b.Finish(ctx, browser, code, state); !errors.Is(err, ErrRefused) || who != (Person{}) {
			t.Errorf("%s: %+v, %v; want ErrRefused", name, who, err)
		}
	}
	browser, state := b.begin()
	refused("another state", browser, "good", state[1:]+"a")
	if who, err := b.Finish(ctx, browser, "good", state); err != nil || who != want {
		t.Errorf("its own state, after a return with another: %+v, %v", who, err)
	}
	refused("the attempt again", browser, "good", state)
	// Two begun in one browser: the cookie names the later, and the earlier one's return
	// does not end it.
	_, earlier := b.begin()
	browser, state = b.begin()
	refused("the earlier tab's return", browser, "good", earlier)
	if who, err := b.Finish(ctx, browser, "good", state); err != nil || who != want {
		t.Errorf("the later tab's return, after the earlier one's: %+v, %v", who, err)
	}
	browser, state = b.begin()
	refused("no state", browser, "good", "")
	browser, state = b.begin()
	refused("no code", browser, "", state)
	browser, state = b.begin()
	refused("a wrong code", browser, "bad", state)
	refused("no attempt", "", "good", state)
	first, _ := b.begin()
	_, second := b.begin()
	refused("another browser's state", first, "good", second)
	browser, state = b.begin()
	b.theirs.asked.Set("code_challenge", "another")
	refused("another verifier", browser, "good", state)
	browser, state = b.begin()
	b.pass(10 * time.Minute)
	refused("after ten minutes", browser, "good", state)

	for name, claims := range map[string]map[string]any{
		"another nonce":              {"nonce": "x"},
		"no nonce":                   {"nonce": nil},
		"another issuer":             {"iss": "http://login.example.com"},
		"another audience":           {"aud": "somebody"},
		"another party":              {"aud": []string{"mentor", "somebody"}, "azp": "somebody"},
		"two audiences and no party": {"aud": []string{"mentor", "somebody"}},
		"another access token":       {"at_hash": "AAAAAAAAAAAAAAAAAAAAAA"},
		"expired":                    {"exp": time.Now().Add(-time.Hour).Unix()},
		"no expiry":                  {"exp": nil},
		"no subject":                 {"sub": nil},
		"an empty subject":           {"sub": ""},
		"256 bytes":                  {"sub": strings.Repeat("s", 256)},
		"a subject with a zero":      {"sub": "a\x00b"},
		"a subject that is a number": {"sub": 7},
	} {
		b.theirs.claims = claims
		if who, err := b.finish(); !errors.Is(err, ErrRefused) || who != (Person{}) {
			t.Errorf("%s: %+v, %v; want ErrRefused", name, who, err)
		}
	}
	for name, c := range map[string]struct {
		claims map[string]any
		want   Person
	}{
		"255 bytes":              {map[string]any{"sub": strings.Repeat("s", 255)}, Person{issuer, strings.Repeat("s", 255), want.Email}},
		"an address not vouched": {map[string]any{"email_verified": false}, Person{issuer, "person-1", ""}},
		"nothing said of it":     {map[string]any{"email_verified": nil}, Person{issuer, "person-1", ""}},
		"the word":               {map[string]any{"email_verified": "true"}, want},
		"another word":           {map[string]any{"email_verified": "yes"}, Person{issuer, "person-1", ""}},
		"itself as the party":    {map[string]any{"azp": "mentor"}, want},
		"itself among two":       {map[string]any{"aud": []string{"mentor", "somebody"}, "azp": "mentor"}, want},
	} {
		b.theirs.claims = c.claims
		if got, err := b.finish(); err != nil || got != c.want {
			t.Errorf("%s: %+v, %v", name, got, err)
		}
	}
	b.theirs.claims = map[string]any{}

	other, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	good := b.theirs.sign
	for name, sign := range map[string]func([]byte) string{
		"another key": b.theirs.signer(other, jose.RS256),
		"HS256":       b.theirs.signer([]byte(strings.Repeat("k", 32)), jose.HS256),
		"none": func(claims []byte) string {
			enc := base64.RawURLEncoding.EncodeToString
			return enc([]byte(`{"alg":"none"}`)) + "." + enc(claims) + "."
		},
		"no token": func([]byte) string { return "" },
	} {
		b.theirs.sign = sign
		if who, err := b.finish(); !errors.Is(err, ErrRefused) || who != (Person{}) {
			t.Errorf("signed with %s: %+v, %v; want ErrRefused", name, who, err)
		}
	}
	b.theirs.sign = good

	// An answer that says nothing of the person is no answer.
	for name, c := range map[string]struct {
		path   string
		answer http.HandlerFunc
	}{
		"the keys cut short": {"/keys", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Length", "500")
			_, _ = w.Write([]byte(`{"keys":[`))
		}},
		"too much to do": {"/token", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(429) }},
	} {
		one := newBench(t, "")
		one.theirs.answers[c.path] = c.answer
		if _, err := one.finish(); !errors.Is(err, ErrUnavailable) {
			t.Errorf("%s: %v, want ErrUnavailable", name, err)
		}
	}

	// What the operator, or the instance, changes meanwhile.
	for name, c := range map[string]struct {
		change func()
		err    error
	}{
		"its record withdrawn": {func() { b.provider.Open = false }, ErrClosed},
		"another issuer":       {func() { b.provider.Issuer = "http://other.example.com" }, ErrClosed},
		"another client":       {func() { b.provider.ClientID = "other" }, ErrClosed},
		"no provider":          {func() { b.provider = nil }, ErrClosed},
		"not ready":            {func() { b.ready = errors.New("no") }, ErrNotReady},
	} {
		browser, state := b.begin()
		c.change()
		if _, err := b.Finish(ctx, browser, "good", state); !errors.Is(err, c.err) {
			t.Errorf("%s, at the return: %v, want %v", name, err, c.err)
		}
		want := c.err
		if name == "another issuer" || name == "another client" {
			want = nil // a new sign-in goes to the one served now
		}
		if name != "another issuer" {
			if _, _, err := b.Begin(ctx, "192.0.2.1", false); !errors.Is(err, want) {
				t.Errorf("%s, at the start: %v, want %v", name, err, want)
			}
		}
		b.provider, b.ready = &Provider{Issuer: issuer, ClientID: "mentor", Open: true}, nil
	}

	for i := range 100 {
		if _, _, err := b.Begin(ctx, "192.0.2.7", false); err != nil {
			t.Fatal(i, err)
		}
	}
	if _, _, err := b.Begin(ctx, "192.0.2.7", false); !errors.Is(err, ErrTooMany) {
		t.Errorf("the 101st in an hour: %v", err)
	}
	b.pass(time.Hour - time.Second)
	if _, _, err := b.Begin(ctx, "192.0.2.7", false); !errors.Is(err, ErrTooMany) {
		t.Errorf("another just before the hour: %v", err)
	}
	// Every attempt until now is over, and makes room.
	for i := range 10_000 {
		if _, _, err := b.Begin(ctx, fmt.Sprint("ip", i/50), false); err != nil {
			t.Fatalf("attempt %d: %v", i, err)
		}
	}
	if _, _, err := b.Begin(ctx, "192.0.2.8", false); !errors.Is(err, ErrBusy) {
		t.Errorf("one more than there is room for: %v", err)
	}
	for _, secret := range []string{"their-access-token", "person-1", "mail.example", "invalid_grant", state} {
		if strings.Contains(b.log.String(), secret) {
			t.Errorf("the log holds %q", secret)
		}
	}
}

func TestTheSecretIsSentOneWay(t *testing.T) {
	for name, c := range map[string]struct {
		methods any
		header  bool
	}{
		"nothing said": {nil, true}, "both": {[]string{"client_secret_post", "client_secret_basic"}, true}, "in the form": {[]string{"client_secret_post"}, false},
	} {
		b := newBench(t, "the-secret")
		if c.methods != nil {
			b.theirs.document["token_endpoint_auth_methods_supported"] = c.methods
		}
		if _, err := b.finish(); err != nil {
			t.Fatal(name, err)
		}
		browser, state := b.begin()
		if _, err := b.Finish(context.Background(), browser, "bad", state); !errors.Is(err, ErrRefused) {
			t.Errorf("%s, a wrong code: %v", name, err)
		}
		if n := len(b.theirs.forms); n != 2 {
			t.Errorf("%s: two exchanges made %d calls: a code is shown once", name, n)
		}
		if inHeader, inForm := b.theirs.secrets[0] != "", b.theirs.forms[0].Get("client_secret") == "the-secret"; inHeader != c.header || inForm == c.header {
			t.Errorf("%s: in the header %v, in the form %v", name, inHeader, inForm)
		}
	}
}

func TestItCallsOnlyItsHosts(t *testing.T) {
	ctx := context.Background()
	t.Setenv("HTTP_PROXY", "http://proxy.example.com:3128")
	t.Setenv("http_proxy", "http://proxy.example.com:3128")
	b := newBench(t, "")
	if b.client.Transport.(*held).under.(*http.Transport).Proxy != nil {
		t.Error("the client asks the environment for a proxy")
	}
	if _, err := b.finish(); err != nil {
		t.Fatal(err)
	}
	if got, want := b.theirs.called(), []string{"login.example.com/realm/.well-known/openid-configuration", "tokens.example.net/token", "keys.example.net/keys"}; !slices.Equal(got, want) {
		t.Errorf("a sign-in called %v, want %v", got, want)
	}
	if got := b.Hosts(); !slices.Equal(got, []string{"keys.example.net", "tokens.example.net"}) {
		t.Errorf("its document adds %v", got)
	}
	if b.reads != 1 {
		t.Errorf("the list was told %d times that the document was read", b.reads)
	}
	for _, uri := range []string{"http://third.example.com/", "http://supplier.example/", "https://login.example.com/", "http://user@login.example.com/", "http://127.0.0.1/", "http://login.example.com.third.example/"} {
		if _, err := b.client.Get(uri); !errors.Is(err, errHeld) {
			t.Errorf("%s: %v, want it not called", uri, err)
		}
	}
	// A host the list does not hold is not called, the issuer's own and the document's alike.
	b.outbound = func() []string { return []string{"login.example.com"} }
	if _, err := b.finish(); !errors.Is(err, ErrUnavailable) {
		t.Errorf("the token host off the list: %v", err)
	}
	b.outbound = func() []string { return nil }
	if _, err := b.client.Get(issuer); !errors.Is(err, errHeld) {
		t.Errorf("the issuer's host off the list: %v", err)
	}
	b.theirs.called()
	if _, err := newBenchOver(b).finishRaw(); !errors.Is(err, ErrUnavailable) || len(b.theirs.called()) != 0 {
		t.Errorf("a first sign-in with the issuer's host off the list: %v", err)
	}

	// What the document may not say, and what an answer may not be.
	for name, change := range map[string]func(p *theirs){
		"another issuer":            func(p *theirs) { p.document["issuer"] = issuer + "/" },
		"a supplier's token host":   func(p *theirs) { p.document["token_endpoint"] = "http://id.supplier.example/token" },
		"a supplier's page":         func(p *theirs) { p.document["authorization_endpoint"] = "http://id.supplier.example/a" },
		"keys at an address":        func(p *theirs) { p.document["jwks_uri"] = "http://192.0.2.7/keys" },
		"a token address elsewhere": func(p *theirs) { p.document["token_endpoint"] = "ftp://tokens.example.net/token" },
		"no keys":                   func(p *theirs) { delete(p.document, "jwks_uri") },
		"a redirect to itself": func(p *theirs) {
			p.answers["/realm/.well-known/openid-configuration"] = func(w http.ResponseWriter, r *http.Request) {
				if r.URL.RawQuery == "" {
					http.Redirect(w, r, "?again", http.StatusFound)
					return
				}
				_ = json.NewEncoder(w).Encode(p.document)
			}
		},
		"over 1 MiB": func(p *theirs) { p.document["more"] = strings.Repeat("x", 1<<20) },
	} {
		b := newBench(t, "")
		change(b.theirs)
		if _, _, err := b.Begin(ctx, "192.0.2.1", false); !errors.Is(err, ErrUnavailable) {
			t.Errorf("%s: %v, want ErrUnavailable", name, err)
		}
		if got := b.theirs.called(); len(got) != 1 {
			t.Errorf("%s: it called %v, want the document once", name, got)
		}
		if !strings.Contains(b.log.String(), "provider not answering") || b.reads != 0 {
			t.Errorf("%s: read %d times, and the log is %q", name, b.reads, b.log.String())
		}
	}
	// Exactly 1 MiB is read.
	b = newBench(t, "")
	b.theirs.document["more"] = ""
	short, _ := json.Marshal(b.theirs.document)
	b.theirs.document["more"] = strings.Repeat("x", 1<<20-len(short)-1) // the encoder ends with a newline
	if _, err := b.finish(); err != nil {
		t.Errorf("1 MiB: %v", err)
	}

	// The other two answers.
	for name, c := range map[string]struct {
		path   string
		answer http.HandlerFunc
		want   error
	}{
		"the token host is down": {"/token", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(502) }, ErrUnavailable},
		"the token host sends on": {"/token", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "http://login.example.com/token", 307)
		}, ErrUnavailable},
		"the token host says no": {"/token", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(401) }, ErrRefused},
		"the keys are not there": {"/keys", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(404) }, ErrUnavailable},
		"the keys are sent on": {"/keys", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "http://login.example.com/keys", 302)
		}, ErrUnavailable},
		"the keys are over 1 MiB": {"/keys", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(bytes.Repeat([]byte(" "), 1<<20+1)) }, ErrUnavailable},
		"the connection is cut":   {"/token", func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }, ErrUnavailable},
	} {
		b := newBench(t, "")
		b.theirs.answers[c.path] = c.answer
		if _, err := b.finish(); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", name, err, c.want)
		}
		for _, call := range b.theirs.called() {
			if call == "login.example.com/token" || call == "login.example.com/keys" {
				t.Errorf("%s: a redirect was followed to %s", name, call)
			}
		}
	}
}

// newBenchOver is a new service over another's provider, which has read nothing yet.
func newBenchOver(b *bench) *bench {
	over := &bench{Service: New(b.settings), t: b.t, theirs: b.theirs}
	over.client.Transport.(*held).under = b.client.Transport.(*held).under
	return over
}

func (b *bench) finishRaw() (string, error) {
	_, _, err := b.Begin(context.Background(), "192.0.2.1", false)
	return "", err
}

func TestTheDocumentIsReadAgain(t *testing.T) {
	ctx := context.Background()
	b := newBench(t, "")
	reads := func(name string, want int) {
		t.Helper()
		if got := b.theirs.called(); len(got) != want {
			t.Errorf("%s: the provider got %v, want %d calls", name, got, want)
		}
	}
	if got := b.Status(); got.Asked || got.Answered || got.Hosts != nil {
		t.Errorf("before anything: %+v", got)
	}
	b.Look(ctx)
	reads("the first look", 1)
	if got := b.Status(); !got.Asked || !got.Answered || len(got.Hosts) != 2 {
		t.Errorf("after it: %+v", got)
	}
	b.Look(ctx)
	b.begin()
	b.pass(24*time.Hour - time.Second)
	b.Look(ctx)
	b.begin()
	reads("within the day", 0)
	b.pass(time.Second)
	b.Look(ctx)
	reads("after the day", 1)

	// It stops answering: what was read is used, and it is asked at most once a minute.
	down := func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(503) }
	const at = "/realm/.well-known/openid-configuration"
	b.theirs.answers[at] = down
	b.pass(24 * time.Hour)
	b.begin()
	b.begin()
	b.Look(ctx)
	reads("a day later and down", 1)
	if got := b.Status(); !got.Asked || got.Answered {
		t.Errorf("down: %+v", got)
	}

	b = newBench(t, "")
	b.theirs.answers[at] = down
	b.Look(ctx)
	b.pass(time.Minute - time.Second)
	if _, _, err := b.Begin(ctx, "192.0.2.1", false); !errors.Is(err, ErrUnavailable) {
		t.Errorf("down from the start: %v", err)
	}
	reads("within the minute", 1)
	b.Look(ctx)
	reads("a look within the minute", 0)
	b.pass(time.Second)
	b.Look(ctx)
	reads("a look after a minute, with nobody there", 1)
	if got := b.Status(); !got.Asked || got.Answered {
		t.Errorf("still down: %+v", got)
	}
	delete(b.theirs.answers, at)
	b.pass(time.Minute)
	b.Look(ctx)
	reads("a look a minute later, and it answers", 1)
	if got := b.Status(); !got.Asked || !got.Answered {
		t.Errorf("up again, with nobody there: %+v", got)
	}
	b.begin()
	reads("a press after that", 0)

	// Another issuer is asked at once, whatever the last one said.
	b.provider.Issuer = "http://login.example.com/other"
	b.Look(ctx)
	reads("another issuer", 1)
	if got := b.Hosts(); got != nil {
		t.Errorf("another issuer has the hosts %v of the last one", got)
	}
	// The one before is served again within the day: what was read of it still stands.
	b.provider.Issuer = issuer
	b.Look(ctx)
	reads("the first issuer again", 0)
	if got := b.Status(); !got.Asked || !got.Answered || len(got.Hosts) != 2 {
		t.Errorf("the first issuer again: %+v", got)
	}
	// A provider whose record is not complete is not called.
	closed := newBench(t, "")
	closed.provider.Open = false
	closed.Look(ctx)
	if got := closed.theirs.called(); len(got) != 0 || closed.Status().Asked {
		t.Errorf("no complete record: the provider got %v, and the state is %+v", got, closed.Status())
	}
	if closed.mayCall(&url.URL{Scheme: "http", Host: "login.example.com", Path: "/realm"}) {
		t.Error("no complete record: a call may be made")
	}
	closed.provider.Open = true
	closed.Look(ctx)
	if got := closed.theirs.called(); len(got) != 1 {
		t.Errorf("its record complete: the provider got %v", got)
	}
	b.provider = nil
	b.Look(ctx)
	reads("no provider", 0)
	if got := b.Status(); got.Asked {
		t.Errorf("no provider: %+v", got)
	}

	// A visitor who goes away does not end the read for the others.
	b = newBench(t, "")
	gone, cancel := context.WithCancel(ctx)
	cancel()
	if _, _, err := b.Begin(gone, "192.0.2.1", false); err != nil {
		t.Errorf("a visitor who went away: %v", err)
	}

	// One that hangs is given up.
	if b.client.Timeout != 10*time.Second {
		t.Errorf("a call may take %v", b.client.Timeout)
	}
	b = newBench(t, "")
	hang := make(chan struct{})
	b.theirs.answers[at] = func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-hang:
		case <-r.Context().Done():
		}
	}
	b.client.Timeout = 100 * time.Millisecond
	began := time.Now()
	_, _, err := b.Begin(ctx, "192.0.2.1", false)
	close(hang)
	if !errors.Is(err, ErrUnavailable) || time.Since(began) > 5*time.Second {
		t.Errorf("a provider that hangs: %v after %v", err, time.Since(began))
	}
}
